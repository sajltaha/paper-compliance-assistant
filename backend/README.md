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

Planned persistence: Go-managed SQLite in a persistent local directory. No database server or database driver is implemented yet. Go is the only public API and coordinates the internal Python/FastAPI service over HTTP; Go validates and persists returned results.

The checks do not establish full document validity or extract text. The HTTP API, persistence, extraction, upload/archive hardening and AI integration remain planned. See the [API contract](../docs/API_CONTRACT.md) and [architecture](../docs/07_architecture.md).
