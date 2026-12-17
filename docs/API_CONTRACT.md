# Proposed API contract
No endpoints are implemented yet. The prototype does not call these endpoints.

| Method | Resource | Input | Output |
|---|---|---|---|
| POST | /api/documents | multipart file | document_id, hash, extraction_status, warnings |
| GET | /api/documents/{id}/blocks | document ID | extracted text with stable anchors |
| POST | /api/criteria-sets | source and confirmed criteria | criteria_set_id, version |
| POST | /api/analyses | document_id, criteria_set_id, version | run_id, status |
| GET | /api/analyses/{id} | run ID | configuration, findings, failures and timing |
| GET | /api/analyses | optional pagination | saved run summaries |
| DELETE | /api/documents/{id} | document ID | deletion status and linked-data handling |

Error envelope: {"error":{"code":"UNSUPPORTED_FORMAT","message":"...","retryable":false}}.
Use documented client errors for invalid files and criteria, explicit provider failures, and no successful placeholder output.

The completed findings payload {run_id, findings} is defined in ai_contract.schema.json. The GET run lifecycle envelope also contains status, configuration, failures and timing; it is not that findings-only schema. A completed envelope contains this payload as result; queued/processing/failed envelopes have result=null. FR09 export is a separate versioned envelope with document hash, criteria version and recorded configuration plus result. The prototype export is explicitly synthetic and is not the production export contract. A schema validator is necessary but insufficient: check exactly one finding per confirmed criterion, block ownership, quote matches and no ungrounded page numbers. Provider-specific schema compatibility must be tested during implementation.


## Proposed request and lifecycle examples

All examples describe implementation targets. Upload intake cap is exactly 20 MiB (20,971,520 bytes); bound the streaming request before full allocation and bound archive expansion. Signature checks alone do not prove full format validity.

POST /api/documents returns 202 {"document_id":"d1","extraction_status":"queued"}. GET blocks returns 202 while pending; 200 includes {"document_id":"d1","blocks":[{"block_id":"b1","section":"abstract","text":"...","page":1,"anchor":"pdf:1"}],"warnings":[]}. DOCX page is null and anchor names a paragraph or table location. Unsupported OCR/layout is a declared warning or failure.

POST /api/criteria-sets accepts {"source":{"venue":"example","edition":"2026","paper_type":"long","stage":"initial","source_hash":"...","captured_at":"..."},"criteria":[{"id":"c1","wording":"...","modality":"mandatory","applicability":"applicable"}],"confirmed":true}; returns 201 with immutable id/version. Missing source fields are explicitly unknown, not guessed.

POST /api/analyses accepts {"document_id":"d1","criteria_set_id":"cs1","version":1,"provider_consent":{"confirmed":true,"provider":"configured-provider"}} and returns 202 {"run_id":"r1","status":"queued"}. A local worker moves queued → processing → completed or failed. GET /api/analyses/r1 returns 200 with the current state. A completed run contains stored configuration and validated findings; reopening never calls the provider again. Retrying a failed run creates a traceable new attempt, preserving the failure.

GET /api/analyses returns 200 {"items":[{"run_id":"r1","document_id":"d1","status":"completed"}],"next_cursor":null}. DELETE /api/documents/d1 requires UI confirmation; 204 means linked runs/findings/blocks/local files were removed, 404 means absent, and partial deletion failure is explicit and retryable. Do not claim provider-side deletion merely because local copies were removed.

| HTTP | Error code | Meaning |
| --- | --- | --- |
| 400 | INVALID_REQUEST | Invalid criterion metadata/version or missing confirmation |
| 413 | FILE_TOO_LARGE | More than 20,971,520 bytes |
| 415 | UNSUPPORTED_FORMAT | Type is not supported |
| 422 | INVALID_DOCUMENT / EXTRACTION_FAILED | Malformed/encrypted/unreadable supported input |
| 404 | NOT_FOUND | Document/run missing or deleted |
| 409 | CRITERIA_NOT_CONFIRMED | Analysis blocked until confirmation |
| 502 | PROVIDER_FAILURE / INVALID_RESULT | Refusal, invalid structured result or provider error |
| 504 | PROVIDER_TIMEOUT | Explicit retryable failure; no generated assessment |

Provider data is untrusted. Validate schema, one result per confirmed criterion, applicability, block ownership, normalized quotes and semantic evidence support. JSON schema alone cannot enforce these relational checks.


## Retry classification

The error envelope always reports retryable explicitly. Timeouts, rate limits and transient provider failures can allow bounded retry with backoff and a recorded new attempt. A provider refusal or permanent request/authentication error is not retried automatically with the same inputs; explain the failure and require an appropriate input/configuration change. Invalid model output permits only a bounded validation/retry policy, never a fabricated success. Failure records remain part of the run history.

## Internal AI service API

The selected service boundary uses one Python/FastAPI service on the internal application network, called by Go, not directly by the browser. The routes below are agreed integration points; exact request schemas, limits and fixtures must be finalized before implementation. No endpoints are implemented yet.

| Method | Internal resource | Request | Response |
| --- | --- | --- | --- |
| POST | /extract | Multipart PDF/DOCX and document identifier | Ordered blocks with stable anchors, parser version, extraction status and warnings |
| POST | /normalize | Requirement source text and metadata; provider consent when external processing is needed | Draft criteria retaining rule wording, source anchors, modality and applicability |
| POST | /evaluate | Run ID, document blocks, confirmed criterion-set version and criteria, configuration and provider consent | Findings-only payload conforming to [ai_contract.schema.json](ai_contract.schema.json), plus separately recorded run configuration and metrics |

For normalization, the browser needs a draft-generation flow through the Go API before confirming a criterion set. The public route and request details for that draft step remain to be agreed; POST /api/criteria-sets continues to store the confirmed version.

Go owns file limits, storage, consent and run lifecycle. Before any external model call (including normalization if it uses the provider), confirm the provider and specific content to be sent. The internal service must not fetch user-provided URLs or send unapproved content to an external provider.

Go validates the returned findings against the shared schema, confirmed criterion IDs, block ownership and matching quotes. The findings object is distinct from internal operational metadata. Return explicit errors and bounded timeouts; preserve failed attempts. Python does not persist application data in SQLite. The provider API key is server-side only.
