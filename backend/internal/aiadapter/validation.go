package aiadapter

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func nonblank(s string) bool {
	return strings.TrimSpace(s) != ""
}

func normalize(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func isNull(raw json.RawMessage) bool {
	return len(raw) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}

func validHash(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil && s == strings.ToLower(s)
}

func invalidRequest(reason string) error {
	return fmt.Errorf("%w: %s", ErrInvalidRequest, reason)
}

func invalidResult(reason string) error {
	return fmt.Errorf("%w: %s", ErrInvalidResult, reason)
}

func validateRequest(input EvaluateRequest) error {
	if !nonblank(input.RunID) || !nonblank(input.DocumentID) || !nonblank(input.CriteriaSetID) ||
		!validHash(input.DocumentHash) || input.Version < 1 || !input.Confirmed ||
		input.ExtractionStatus != "completed" || len(input.Blocks) == 0 || len(input.Criteria) == 0 {
		return invalidRequest("completed extraction and a confirmed criterion version are required")
	}
	if (input.ProviderMode != "local" && input.ProviderMode != "mock") ||
		input.Provider != nil || input.Model != nil || input.InputHash != nil || input.Consent != nil {
		return invalidRequest("only offline local/mock mode is supported by this PoC")
	}

	blocks := make(map[string]bool, len(input.Blocks))
	for _, block := range input.Blocks {
		if !nonblank(block.BlockID) || !nonblank(block.Section) || !nonblank(block.Text) ||
			!nonblank(block.Anchor) || blocks[block.BlockID] || (block.Page != nil && *block.Page < 1) {
			return invalidRequest("invalid or duplicate source block")
		}
		blocks[block.BlockID] = true
	}

	criteria := make(map[string]bool, len(input.Criteria))
	for _, criterion := range input.Criteria {
		if !nonblank(criterion.ID) || !nonblank(criterion.Wording) || criteria[criterion.ID] ||
			!nonblank(criterion.SourceRef.BlockID) || !nonblank(criterion.SourceRef.Quote) {
			return invalidRequest("invalid or duplicate criterion")
		}
		criteria[criterion.ID] = true
		if criterion.Applicability != "applicable" && criterion.Applicability != "excluded" {
			return invalidRequest("criterion applicability must be confirmed")
		}
		switch criterion.Modality {
		case "mandatory", "recommended", "optional":
		case "unknown":
			if criterion.Applicability != "excluded" {
				return invalidRequest("unknown modality requires exclusion")
			}
		default:
			return invalidRequest("invalid criterion modality")
		}
		if criterion.Priority != "Must" && criterion.Priority != "Should" {
			return invalidRequest("invalid criterion priority")
		}
		switch criterion.Kind {
		case "abstract_max_words":
			if criterion.MaxWords == nil || *criterion.MaxWords < 1 {
				return invalidRequest("abstract limit must be positive")
			}
		case "semantic", "unsupported_rule":
			if criterion.MaxWords != nil {
				return invalidRequest("unexpected word limit")
			}
		default:
			return invalidRequest("unsupported criterion kind")
		}
	}
	return nil
}

// exactObject checks required and allowed keys, including fields that must be
// explicitly present even when their values can be null. It rejects duplicate
// keys instead of silently accepting the last occurrence.
func exactObject(raw json.RawMessage, keys ...string) (map[string]json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	token, err := decoder.Token()
	if err != nil || token != json.Delim('{') {
		return nil, invalidResult("expected a JSON object")
	}
	allowed := make(map[string]bool, len(keys))
	for _, key := range keys {
		allowed[key] = true
	}
	fields := make(map[string]json.RawMessage, len(keys))
	for decoder.More() {
		token, err := decoder.Token()
		name, ok := token.(string)
		if err != nil || !ok || !allowed[name] || fields[name] != nil {
			return nil, invalidResult("unexpected or duplicate JSON field")
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, invalidResult("malformed JSON field")
		}
		fields[name] = value
	}
	token, err = decoder.Token()
	if err != nil || token != json.Delim('}') || len(fields) != len(keys) {
		return nil, invalidResult("missing required JSON field")
	}
	if decoder.More() {
		return nil, invalidResult("trailing JSON data")
	}
	return fields, nil
}

func array(raw json.RawMessage) ([]json.RawMessage, error) {
	var values []json.RawMessage
	if isNull(raw) || json.Unmarshal(raw, &values) != nil {
		return nil, invalidResult("expected a JSON array")
	}
	return values, nil
}

// checkShape mirrors the existing findings schema's required field and
// additionalProperties rules; typed decoding below enforces value types.
func checkShape(data []byte) error {
	envelope, err := exactObject(data, "status", "result", "metadata")
	if err != nil {
		return err
	}
	result, err := exactObject(envelope["result"], "run_id", "findings")
	if err != nil {
		return err
	}
	if _, err := exactObject(envelope["metadata"], "provider_mode", "provider", "model",
		"prompt_version", "schema_version", "input_tokens", "output_tokens", "elapsed_ms"); err != nil {
		return err
	}
	findings, err := array(result["findings"])
	if err != nil {
		return err
	}
	for _, raw := range findings {
		finding, err := exactObject(raw, "criterion_id", "status", "engine", "explanation", "evidence", "recommendation")
		if err != nil {
			return err
		}
		evidence, err := array(finding["evidence"])
		if err != nil {
			return err
		}
		for _, item := range evidence {
			if _, err := exactObject(item, "block_id", "quote", "page"); err != nil {
				return err
			}
		}
	}
	return nil
}

func samePage(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// validateResult adds relational checks that JSON Schema alone cannot express.
// A quote match proves lexical grounding, not semantic correctness.
func validateResult(input EvaluateRequest, output EvaluateResponse) error {
	if output.Status != "completed" || output.Result.RunID != input.RunID ||
		len(output.Result.Findings) != len(input.Criteria) {
		return invalidResult("run status, identifier or criterion coverage mismatch")
	}
	metadata := output.Metadata
	if metadata.ProviderMode != input.ProviderMode || metadata.SchemaVersion != "v1" ||
		metadata.Provider != nil || metadata.Model != nil || metadata.InputTokens != nil || metadata.OutputTokens != nil ||
		(metadata.ElapsedMS != nil && *metadata.ElapsedMS < 0) {
		return invalidResult("invalid operational metadata for offline evaluation")
	}

	blocks := make(map[string]Block, len(input.Blocks))
	for _, block := range input.Blocks {
		blocks[block.BlockID] = block
	}
	for i, finding := range output.Result.Findings {
		criterion := input.Criteria[i]
		engine := "rule"
		if criterion.Kind == "semantic" {
			engine = "llm"
		}
		if finding.CriterionID != criterion.ID || finding.Engine != engine || !nonblank(finding.Explanation) {
			return invalidResult("criterion order, engine or explanation mismatch")
		}
		if (finding.Status == "not_applicable") != (criterion.Applicability == "excluded") {
			return invalidResult("criterion applicability mismatch")
		}
		switch finding.Status {
		case "pass", "fail":
			if len(finding.Evidence) == 0 {
				return invalidResult("decisive finding requires evidence")
			}
			if criterion.Kind == "unsupported_rule" ||
				(criterion.Kind == "abstract_max_words" && !input.Quality.AbstractComplete) ||
				(criterion.Kind == "semantic" && input.ProviderMode == "local") {
				return invalidResult("unsupported or unverified criterion cannot be decisive")
			}
		case "insufficient_evidence", "not_applicable":
		default:
			return invalidResult("unknown finding status")
		}
		for _, evidence := range finding.Evidence {
			block, ok := blocks[evidence.BlockID]
			quote := normalize(evidence.Quote)
			if !ok || quote == "" || !strings.Contains(normalize(block.Text), quote) ||
				!samePage(block.Page, evidence.Page) {
				return invalidResult("unverifiable evidence anchor, quote or page")
			}
		}
	}
	return nil
}

// validServiceError enforces the v1 error table. Conditional retryability
// is reported by the service only for transient failures; the client cannot
// determine their cause from HTTP alone. This validates the flag, not retry execution.
func validServiceError(status int, code string, retryable bool) bool {
	switch code {
	case "INVALID_REQUEST":
		return status == http.StatusBadRequest && !retryable
	case "CONSENT_INVALID":
		return status == http.StatusForbidden && !retryable
	case "NOT_FOUND":
		return status == http.StatusNotFound && !retryable
	case "CONSENT_REQUIRED", "CRITERIA_NOT_CONFIRMED", "RESOURCE_IN_USE":
		return status == http.StatusConflict && !retryable
	case "FILE_TOO_LARGE", "INPUT_LIMIT_EXCEEDED":
		return status == http.StatusRequestEntityTooLarge && !retryable
	case "UNSUPPORTED_FORMAT":
		return status == http.StatusUnsupportedMediaType && !retryable
	case "INVALID_DOCUMENT", "EXTRACTION_FAILED":
		return status == http.StatusUnprocessableEntity && !retryable
	case "PROVIDER_RATE_LIMIT":
		return status == http.StatusTooManyRequests
	case "PROVIDER_REFUSED", "INVALID_RESULT":
		return status == http.StatusBadGateway && !retryable
	case "PROVIDER_FAILURE":
		return status == http.StatusBadGateway
	case "AI_SERVICE_UNAVAILABLE", "STORAGE_FAILURE":
		return status == http.StatusServiceUnavailable
	case "PROVIDER_TIMEOUT", "SERVICE_TIMEOUT":
		return status == http.StatusGatewayTimeout && retryable
	default:
		return false
	}
}
