package aiadapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type fixtureCase struct {
	Request          json.RawMessage            `json:"request"`
	Response         json.RawMessage            `json:"response"`
	RequestOverrides map[string]json.RawMessage `json:"request_overrides"`
	ExpectedHTTP     int                        `json:"expected_http"`
}

func readFixtures(t *testing.T) map[string]json.RawMessage {
	t.Helper()
	data, err := os.ReadFile("../../../docs/contract_fixtures.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases map[string]json.RawMessage
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	return cases
}

func readCase(t *testing.T, cases map[string]json.RawMessage, name string) fixtureCase {
	t.Helper()
	var item fixtureCase
	if err := json.Unmarshal(cases[name], &item); err != nil {
		t.Fatal(err)
	}
	return item
}

func inputFromFixture(t *testing.T, cases map[string]json.RawMessage, name string) (EvaluateRequest, json.RawMessage) {
	t.Helper()
	base := readCase(t, cases, "evaluate")
	item := readCase(t, cases, name)
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(base.Request, &fields); err != nil {
		t.Fatal(err)
	}
	for key, value := range item.RequestOverrides {
		fields[key] = value
	}
	request, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	var input EvaluateRequest
	if err := decodeStrict(request, &input); err != nil {
		t.Fatal(err)
	}
	return input, request
}

func makeClient(t *testing.T, handler http.HandlerFunc, timeout time.Duration) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := NewClient(server.URL, timeout)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func respond(status int, body []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}
}

func TestEvaluateContractFixtures(t *testing.T) {
	cases := readFixtures(t)
	for _, name := range []string{"evaluate", "mock_evaluate"} {
		t.Run(name, func(t *testing.T) {
			input, request := inputFromFixture(t, cases, name)
			item := readCase(t, cases, name)
			var expected any
			if err := json.Unmarshal(request, &expected); err != nil {
				t.Fatal(err)
			}
			var calls atomic.Int32
			client := makeClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != http.MethodPost || r.URL.Path != "/evaluate" ||
					r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Accept") != "application/json" {
					t.Error("unexpected request method, route or headers")
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				var got any
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil || !reflect.DeepEqual(got, expected) {
					t.Error("request does not match the shared fixture")
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				respond(item.ExpectedHTTP, item.Response)(w, r)
			}, time.Second)
			output, err := client.Evaluate(context.Background(), input)
			if err != nil {
				t.Fatal(err)
			}
			if calls.Load() != 1 || output.Status != "completed" || output.Result.RunID != input.RunID ||
				len(output.Result.Findings) != 2 || output.Metadata.ProviderMode != input.ProviderMode {
				t.Fatal("expected exactly one request and a completed, validated result")
			}
			if output.Result.Findings[0].Status != "fail" {
				t.Error("formal finding not retained")
			}
			want := "insufficient_evidence"
			if name == "mock_evaluate" {
				want = "pass"
			}
			if output.Result.Findings[1].Status != want {
				t.Errorf("semantic status = %q, want %q", output.Result.Findings[1].Status, want)
			}
		})
	}
}

func changeResponse(t *testing.T, original []byte, change func(map[string]any, []any, map[string]any)) []byte {
	t.Helper()
	var envelope map[string]any
	if err := json.Unmarshal(original, &envelope); err != nil {
		t.Fatal(err)
	}
	result := envelope["result"].(map[string]any)
	findings := result["findings"].([]any)
	change(envelope, findings, findings[0].(map[string]any))
	modified, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	return modified
}

func firstEvidence(finding map[string]any) map[string]any {
	return finding["evidence"].([]any)[0].(map[string]any)
}

func TestRejectMalformedAndUnverifiableFindings(t *testing.T) {
	cases := readFixtures(t)
	input, _ := inputFromFixture(t, cases, "evaluate")
	response := readCase(t, cases, "evaluate").Response
	bad := map[string][]byte{
		"invalid JSON":    []byte("{broken"),
		"trailing JSON":   []byte(string(response) + "{}"),
		"duplicate field": []byte(strings.Replace(string(response), "\"status\": \"completed\"", "\"status\": \"failed\", \"status\": \"completed\"", 1)),
	}
	changes := map[string]func(map[string]any, []any, map[string]any){
		"missing required page": func(_ map[string]any, _ []any, finding map[string]any) {
			delete(firstEvidence(finding), "page")
		},
		"missing recommendation": func(_ map[string]any, _ []any, finding map[string]any) {
			delete(finding, "recommendation")
		},
		"unknown field": func(_ map[string]any, _ []any, finding map[string]any) {
			finding["confidence"] = 0.8
		},
		"invalid type": func(_ map[string]any, _ []any, finding map[string]any) {
			firstEvidence(finding)["page"] = "1"
		},
		"wrong page": func(_ map[string]any, _ []any, finding map[string]any) {
			firstEvidence(finding)["page"] = 2
		},
		"fabricated quote": func(_ map[string]any, _ []any, finding map[string]any) {
			firstEvidence(finding)["quote"] = "This never occurs in the source."
		},
		"empty evidence": func(_ map[string]any, _ []any, finding map[string]any) {
			finding["evidence"] = []any{}
		},
		"null evidence": func(_ map[string]any, _ []any, finding map[string]any) {
			finding["evidence"] = nil
		},
		"wrong engine": func(_ map[string]any, _ []any, finding map[string]any) {
			finding["engine"] = "llm"
		},
		"invalid state": func(_ map[string]any, _ []any, finding map[string]any) {
			finding["status"] = "maybe"
		},
		"wrong applicability": func(_ map[string]any, _ []any, finding map[string]any) {
			finding["status"] = "not_applicable"
		},
		"wrong run id": func(envelope map[string]any, _ []any, _ map[string]any) {
			envelope["result"].(map[string]any)["run_id"] = "foreign-run"
		},
		"missing finding": func(envelope map[string]any, findings []any, _ map[string]any) {
			envelope["result"].(map[string]any)["findings"] = findings[:1]
		},
		"duplicate criterion": func(_ map[string]any, findings []any, finding map[string]any) {
			findings[1] = finding
		},
		"failed masquerading as success": func(envelope map[string]any, _ []any, _ map[string]any) {
			envelope["status"] = "failed"
		},
		"wrong provider mode": func(envelope map[string]any, _ []any, _ map[string]any) {
			envelope["metadata"].(map[string]any)["provider_mode"] = "external"
		},
		"local semantic pass": func(_ map[string]any, findings []any, finding map[string]any) {
			semantic := findings[1].(map[string]any)
			semantic["status"] = "pass"
			semantic["evidence"] = finding["evidence"]
		},
	}
	for name, change := range changes {
		bad[name] = changeResponse(t, response, change)
	}
	var invalid struct {
		Result json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(cases["invalid_evidence"], &invalid); err != nil {
		t.Fatal(err)
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(response, &envelope); err != nil {
		t.Fatal(err)
	}
	envelope["result"] = invalid.Result
	badAnchor, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	bad["shared invalid anchor"] = badAnchor

	for name, body := range bad {
		t.Run(name, func(t *testing.T) {
			client := makeClient(t, respond(http.StatusOK, body), time.Second)
			output, err := client.Evaluate(context.Background(), input)
			if !errors.Is(err, ErrInvalidResult) || output.Status != "" {
				t.Fatalf("expected no successful result and ErrInvalidResult, got %v", err)
			}
		})
	}
}

func TestUnconfirmedAndExternalRequestsDoNotReachAdapter(t *testing.T) {
	cases := readFixtures(t)
	var calls atomic.Int32
	client := makeClient(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusOK)
	}, time.Second)
	for _, change := range []func(*EvaluateRequest){
		func(input *EvaluateRequest) { input.Confirmed = false },
		func(input *EvaluateRequest) { input.ExtractionStatus = "failed" },
		func(input *EvaluateRequest) { input.ProviderMode = "external" },
		func(input *EvaluateRequest) { input.Criteria = append(input.Criteria, input.Criteria[0]) },
	} {
		input, _ := inputFromFixture(t, cases, "evaluate")
		change(&input)
		if _, err := client.Evaluate(context.Background(), input); !errors.Is(err, ErrInvalidRequest) {
			t.Fatalf("expected ErrInvalidRequest, got %v", err)
		}
	}
	if calls.Load() != 0 {
		t.Fatal("invalid input caused an HTTP request")
	}
}

func TestUnverifiedAbstractCannotBeDecisive(t *testing.T) {
	cases := readFixtures(t)
	input, _ := inputFromFixture(t, cases, "evaluate")
	input.Quality.AbstractComplete = false
	client := makeClient(t, respond(http.StatusOK, readCase(t, cases, "evaluate").Response), time.Second)
	if _, err := client.Evaluate(context.Background(), input); !errors.Is(err, ErrInvalidResult) {
		t.Fatalf("expected ErrInvalidResult, got %v", err)
	}
}

func TestTypedUpstreamFailureIsNotRetried(t *testing.T) {
	cases := readFixtures(t)
	input, _ := inputFromFixture(t, cases, "evaluate")
	failure := readCase(t, cases, "provider_timeout")
	var calls atomic.Int32
	client := makeClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		respond(failure.ExpectedHTTP, failure.Response)(w, r)
	}, time.Second)
	output, err := client.Evaluate(context.Background(), input)
	var failureError *ServiceError
	if output.Status != "" || !errors.As(err, &failureError) || failureError.Code != "PROVIDER_TIMEOUT" ||
		failureError.HTTPStatus != http.StatusGatewayTimeout || !failureError.Retryable {
		t.Fatalf("expected typed timeout error, got %v", err)
	}
	if calls.Load() != 1 {
		t.Fatal("the client must not perform automatic retries")
	}
}

func TestMalformedErrorEnvelope(t *testing.T) {
	cases := readFixtures(t)
	input, _ := inputFromFixture(t, cases, "evaluate")
	client := makeClient(t, respond(502, []byte("{\"error\":{\"code\":\"PROVIDER_FAILURE\",\"message\":\"failure\"}}")), time.Second)
	if _, err := client.Evaluate(context.Background(), input); !errors.Is(err, ErrInvalidResult) {
		t.Fatalf("expected ErrInvalidResult, got %v", err)
	}
}

func TestTransportDeadline(t *testing.T) {
	cases := readFixtures(t)
	input, _ := inputFromFixture(t, cases, "evaluate")
	client := makeClient(t, func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}, 15*time.Millisecond)
	if _, err := client.Evaluate(context.Background(), input); !errors.Is(err, ErrTransport) {
		t.Fatalf("expected ErrTransport, got %v", err)
	}
}

func TestResponseLimit(t *testing.T) {
	cases := readFixtures(t)
	input, _ := inputFromFixture(t, cases, "evaluate")
	client := makeClient(t, respond(http.StatusOK, []byte(strings.Repeat(" ", maxJSONBytes+1))), time.Second)
	if _, err := client.Evaluate(context.Background(), input); !errors.Is(err, ErrInvalidResult) {
		t.Fatalf("expected ErrInvalidResult, got %v", err)
	}
}

func TestRedirectIsNotFollowed(t *testing.T) {
	cases := readFixtures(t)
	input, _ := inputFromFixture(t, cases, "evaluate")
	var calls atomic.Int32
	client := makeClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		http.Redirect(w, r, "/other", http.StatusTemporaryRedirect)
	}, time.Second)
	if _, err := client.Evaluate(context.Background(), input); !errors.Is(err, ErrInvalidResult) {
		t.Fatalf("expected ErrInvalidResult, got %v", err)
	}
	if calls.Load() != 1 {
		t.Fatal("client followed an unexpected redirect")
	}
}

// Exercise every v1 code, both retryable values and a mismatched HTTP status.
// Check the public adapter behavior, not only the classification helper.
func TestServiceErrorContract(t *testing.T) {
	cases := readFixtures(t)
	input, _ := inputFromFixture(t, cases, "evaluate")
	policies := []struct {
		code       string
		status     int
		allowFalse bool
		allowTrue  bool
	}{
		{"INVALID_REQUEST", 400, true, false},
		{"CONSENT_INVALID", 403, true, false},
		{"NOT_FOUND", 404, true, false},
		{"CONSENT_REQUIRED", 409, true, false},
		{"CRITERIA_NOT_CONFIRMED", 409, true, false},
		{"RESOURCE_IN_USE", 409, true, false},
		{"FILE_TOO_LARGE", 413, true, false},
		{"INPUT_LIMIT_EXCEEDED", 413, true, false},
		{"UNSUPPORTED_FORMAT", 415, true, false},
		{"INVALID_DOCUMENT", 422, true, false},
		{"EXTRACTION_FAILED", 422, true, false},
		{"PROVIDER_RATE_LIMIT", 429, true, true},
		{"PROVIDER_REFUSED", 502, true, false},
		{"INVALID_RESULT", 502, true, false},
		{"PROVIDER_FAILURE", 502, true, true},
		{"AI_SERVICE_UNAVAILABLE", 503, true, true},
		{"STORAGE_FAILURE", 503, true, true},
		{"PROVIDER_TIMEOUT", 504, false, true},
		{"SERVICE_TIMEOUT", 504, false, true},
		{"UNKNOWN_CODE", 502, false, false},
	}
	for _, policy := range policies {
		wrongStatus := http.StatusBadRequest
		if policy.status == wrongStatus {
			wrongStatus = http.StatusBadGateway
		}
		for _, status := range []int{policy.status, wrongStatus} {
			for _, retryable := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/retryable=%t", policy.code, status, retryable), func(t *testing.T) {
					allowedFlag := policy.allowFalse
					if retryable {
						allowedFlag = policy.allowTrue
					}
					wantValid := status == policy.status && allowedFlag
					body, err := json.Marshal(errorEnvelope{Error: remoteError{
						Code: policy.code, Message: "synthetic upstream failure", Retryable: retryable,
					}})
					if err != nil {
						t.Fatal(err)
					}
					var calls atomic.Int32
					client := makeClient(t, func(w http.ResponseWriter, r *http.Request) {
						calls.Add(1)
						respond(status, body)(w, r)
					}, time.Second)
					output, err := client.Evaluate(context.Background(), input)
					var typed *ServiceError
					if wantValid {
						if !errors.As(err, &typed) || typed.Code != policy.code ||
							typed.HTTPStatus != status || typed.Retryable != retryable {
							t.Fatalf("expected matching typed error, got %v", err)
						}
					} else if !errors.Is(err, ErrInvalidResult) || errors.As(err, &typed) {
						t.Fatalf("expected rejected error envelope, got %v", err)
					}
					if output.Status != "" || calls.Load() != 1 {
						t.Fatal("failure must return no successful result and exactly one attempt")
					}
				})
			}
		}
	}
}
