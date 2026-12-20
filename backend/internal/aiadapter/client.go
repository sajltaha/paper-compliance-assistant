// Package aiadapter is a small, offline integration PoC for PCA-27.
// It exercises the v1 /evaluate contract; it is not the production Go API.
package aiadapter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxJSONBytes = 4 * 1024 * 1024

var (
	ErrInvalidRequest = errors.New("invalid evaluation request")
	ErrInvalidResult  = errors.New("invalid AI response")
	ErrTransport      = errors.New("AI service transport failure")
)

type Block struct {
	BlockID string `json:"block_id"`
	Section string `json:"section"`
	Text    string `json:"text"`
	Page    *int   `json:"page"`
	Anchor  string `json:"anchor"`
}

type Quality struct {
	AbstractComplete bool `json:"abstract_complete"`
}

type SourceRef struct {
	BlockID string `json:"block_id"`
	Quote   string `json:"quote"`
}

type Criterion struct {
	ID            string    `json:"id"`
	Wording       string    `json:"wording"`
	Kind          string    `json:"kind"`
	MaxWords      *int      `json:"max_words"`
	Modality      string    `json:"modality"`
	Applicability string    `json:"applicability"`
	Priority      string    `json:"priority"`
	SourceRef     SourceRef `json:"source_ref"`
}

type ConsentGrant struct {
	ConsentID string `json:"consent_id"`
	Operation string `json:"operation"`
	Provider  string `json:"provider"`
	Model     string `json:"model"`
	InputHash string `json:"input_hash"`
}

type EvaluateRequest struct {
	RunID            string        `json:"run_id"`
	DocumentID       string        `json:"document_id"`
	DocumentHash     string        `json:"document_hash"`
	ExtractionStatus string        `json:"extraction_status"`
	Quality          Quality       `json:"quality"`
	Blocks           []Block       `json:"blocks"`
	CriteriaSetID    string        `json:"criteria_set_id"`
	Version          int           `json:"version"`
	Confirmed        bool          `json:"confirmed"`
	Criteria         []Criterion   `json:"criteria"`
	ProviderMode     string        `json:"provider_mode"`
	Provider         *string       `json:"provider"`
	Model            *string       `json:"model"`
	InputHash        *string       `json:"input_hash"`
	Consent          *ConsentGrant `json:"consent"`
}

type Evidence struct {
	BlockID string `json:"block_id"`
	Quote   string `json:"quote"`
	Page    *int   `json:"page"`
}

type Finding struct {
	CriterionID    string     `json:"criterion_id"`
	Engine         string     `json:"engine"`
	Status         string     `json:"status"`
	Explanation    string     `json:"explanation"`
	Evidence       []Evidence `json:"evidence"`
	Recommendation *string    `json:"recommendation"`
}

type Result struct {
	RunID    string    `json:"run_id"`
	Findings []Finding `json:"findings"`
}

type Metadata struct {
	ProviderMode  string  `json:"provider_mode"`
	Provider      *string `json:"provider"`
	Model         *string `json:"model"`
	PromptVersion *string `json:"prompt_version"`
	SchemaVersion string  `json:"schema_version"`
	InputTokens   *int64  `json:"input_tokens"`
	OutputTokens  *int64  `json:"output_tokens"`
	ElapsedMS     *int64  `json:"elapsed_ms"`
}

type EvaluateResponse struct {
	Status   string   `json:"status"`
	Result   Result   `json:"result"`
	Metadata Metadata `json:"metadata"`
}

type remoteError struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Retryable bool   `json:"retryable"`
}

type errorEnvelope struct {
	Error remoteError `json:"error"`
}

// ServiceError preserves typed upstream failure information without logging
// arbitrary provider messages or private document text.
type ServiceError struct {
	HTTPStatus int
	Code       string
	Retryable  bool
}

func (e *ServiceError) Error() string {
	return fmt.Sprintf("AI service returned HTTP %d (%s)", e.HTTPStatus, e.Code)
}

type Client struct {
	endpoint string
	http     *http.Client
}

// NewClient takes a trusted, locally configured service origin. Redirects are
// disabled to avoid forwarding manuscript content to a different endpoint.
func NewClient(baseURL string, timeout time.Duration) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u == nil || u.Hostname() == "" ||
		(u.Scheme != "http" && u.Scheme != "https") || u.User != nil ||
		(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || timeout <= 0 {
		return nil, fmt.Errorf("%w: invalid service origin or timeout", ErrInvalidRequest)
	}
	return &Client{
		endpoint: strings.TrimRight(u.String(), "/") + "/evaluate",
		http: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

// Evaluate performs one HTTP attempt. This PoC accepts only local/mock mode;
// production consent validation and real provider calls are separate work.
func (c *Client) Evaluate(ctx context.Context, input EvaluateRequest) (EvaluateResponse, error) {
	if err := validateRequest(input); err != nil {
		return EvaluateResponse{}, err
	}
	body, err := json.Marshal(input)
	if err != nil || len(body) > maxJSONBytes {
		return EvaluateResponse{}, fmt.Errorf("%w: request exceeds PoC JSON limit or cannot be encoded", ErrInvalidRequest)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return EvaluateResponse{}, fmt.Errorf("%w: could not construct request", ErrInvalidRequest)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return EvaluateResponse{}, fmt.Errorf("%w: %w", ErrTransport, err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxJSONBytes+1))
	if err != nil {
		return EvaluateResponse{}, fmt.Errorf("%w: %w", ErrTransport, err)
	}
	if len(data) > maxJSONBytes {
		return EvaluateResponse{}, fmt.Errorf("%w: response exceeds PoC JSON limit", ErrInvalidResult)
	}
	if resp.StatusCode != http.StatusOK {
		return EvaluateResponse{}, decodeServiceError(resp.StatusCode, data)
	}

	var output EvaluateResponse
	if err := checkShape(data); err != nil {
		return EvaluateResponse{}, err
	}
	if err := decodeStrict(data, &output); err != nil {
		return EvaluateResponse{}, fmt.Errorf("%w: malformed evaluation JSON", ErrInvalidResult)
	}
	if err := validateResult(input, output); err != nil {
		return EvaluateResponse{}, err
	}
	return output, nil
}

func decodeStrict(data []byte, dst any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return errors.New("trailing JSON data")
	}
	return nil
}

func decodeServiceError(status int, data []byte) error {
	if status < 400 || status >= 600 {
		return fmt.Errorf("%w: unexpected HTTP status %d", ErrInvalidResult, status)
	}
	top, err := exactObject(data, "error")
	if err != nil {
		return err
	}
	fields, err := exactObject(top["error"], "code", "message", "retryable")
	if err != nil || isNull(fields["retryable"]) {
		return fmt.Errorf("%w: malformed error envelope", ErrInvalidResult)
	}
	var envelope errorEnvelope
	if err := decodeStrict(data, &envelope); err != nil || !nonblank(envelope.Error.Message) {
		return fmt.Errorf("%w: malformed error envelope", ErrInvalidResult)
	}
	if !validServiceError(status, envelope.Error.Code, envelope.Error.Retryable) {
		return fmt.Errorf("%w: inconsistent error code, HTTP status or retryability", ErrInvalidResult)
	}
	return &ServiceError{
		HTTPStatus: status,
		Code:       envelope.Error.Code,
		Retryable:  envelope.Error.Retryable,
	}
}
