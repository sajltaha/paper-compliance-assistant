# AI and document processing

The selected design is one internal Python/FastAPI service, contained in this monorepo. No parser, HTTP endpoint or evaluator is implemented yet.

| Module | Responsibility |
| --- | --- |
| Document processing | PDF/DOCX extraction with ordered blocks and source anchors |
| Criteria normalization | Source-grounded draft criteria for user confirmation |
| Evaluation | Supported deterministic rules and LLM semantic checks with evidence |

The Go backend is the sole public API and persistence owner. It sends documents, criterion sources and confirmed analysis inputs to the internal service over HTTP. The AI service returns structured responses; it does not read or write SQLite. External provider requests require user consent.

Docling is a parser candidate, subject to pilot comparison. The LLM model and library details remain open.

See the [architecture](../docs/07_architecture.md), [API contract](../docs/API_CONTRACT.md) and [findings schema](../docs/ai_contract.schema.json).
