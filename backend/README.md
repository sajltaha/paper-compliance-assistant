# Backend

The Go document-intake package in `internal/document` implements basic PDF/DOCX validation:

- PDF extension and `%PDF-` header;
- DOCX ZIP entries `[Content_Types].xml` and `word/document.xml`;
- configurable file-size limit (20 MiB by default);
- basename-only filename validation;
- normalized metadata and SHA-256 fingerprint.

Run tests from this directory with Go 1.23+:

```bash
go test ./...
```

## Go-to-AI integration PoC (PCA-27)

`internal/aiadapter` sends the agreed v1 `POST /evaluate` request to an HTTP adapter. Tests use an in-process HTTP server (`httptest`) and the shared synthetic [contract fixtures](../docs/contract_fixtures.json); no Python process, account, real manuscript, provider key or external call is needed. The client accepts only local/mock modes, enforces a finite timeout and a provisional 4 MiB JSON request/response cap, refuses redirects, preserves typed errors only when their HTTP status, code and retryable flag match the v1 error table, and performs a single attempt. Invalid or inconsistent error envelopes are rejected as ErrInvalidResult. Conditional transient flags (429 rate limit, 502 provider failure, 503 service/storage failure) may be true or false; 504 timeouts require true. The future Go run coordinator owns at most one bounded retry for a transient failure; this PoC never retries. It checks required/unknown/duplicate JSON fields, run and criterion coverage/order, applicability, evidence IDs, normalized quotes and page numbers before returning a completed result.

```bash
go test -v ./internal/aiadapter
go test ./...
```

This is a proof of the evaluation transport and validation boundary, not the completed application. Mock semantic findings are scripted; quote matching is not proof of semantic correctness. `/extract`, `/normalize`, production consent, public HTTP handlers, persistence and provider integration remain later tasks.

Planned persistence: Go-managed SQLite in a persistent local directory. No database server or database driver is implemented yet. Go is the only public API and coordinates the internal Python/FastAPI service over HTTP; Go validates and persists returned results.

The checks do not establish full document validity or extract text. The production HTTP API, persistence, extraction, upload/archive hardening and live AI integration remain planned. See the [API contract](../docs/API_CONTRACT.md) and [architecture](../docs/07_architecture.md).
