# 7 Architecture and diagrams

The context, use-case and component diagrams describe the same local single-user system. The author operates a Vue client; the Go application coordinates storage, document parsing, rule checks and external LLM requests. Document extraction, criterion normalization and hybrid evaluation are modules of one internal Python/FastAPI service. The parser and judge remain replaceable adapters. The external AI provider is outside the local trust boundary. No separate admin system or multi-user authentication is assumed for the first local MVP.

![Figure 1 System context and external processing boundary](../diagrams/01_context.svg)

![Figure 2 User scenarios in the compliance checking system](../diagrams/02_use_cases.svg)

![Figure 3 Proposed components and interfaces](../diagrams/03_components.svg)

## Processing flow and data model

The Go backend validates an upload, computes its content hash and stores the file under a generated path. It sends the file to the Python service for extraction, stores structured blocks and exposes extraction warnings. The service prepares draft criteria from the requirement source. The user confirms normalized criteria. A versioned analysis run then executes supported rules and semantic checks, validates results and evidence, persists the outcome and returns it for inspection. A provider failure yields an explicit failed run. Rechecking a revision creates a separate run.

| Entity | Key data | Relationship |
| --- | --- | --- |
| Document | ID, hash, media type, file path, parser version, extraction status | Has many blocks and analysis runs. |
| Block | Document ID, block ID, section, text, nullable page, anchor | Referenced by result evidence. |
| CriteriaSet and Criterion | Version, original source, confirmed wording, type, threshold, priority | A run references one immutable confirmed version. |
| AnalysisRun | Document ID, criterion-set version, prompt/schema/model IDs, settings, status, timestamps | Has one finding per criterion and measured token/latency metadata. |
| Finding | Criterion ID, status, engine, explanation, source anchors, recommendation | Belongs to one run; valid source references are checked. |

Proposed REST resources are POST /api/documents, POST /api/criteria-sets, POST /api/analyses, GET /api/analyses/{id}, GET /api/analyses and DELETE /api/documents/{id}. Runs may expose queued, processing, completed and failed states; the first implementation can use a local worker without a separate distributed queue. Schema examples and data-model notes are included as editable repository files.

## Internal AI service boundary

The AI service receives requests only from Go and has no direct access to SQLite. Python packages and implementation details remain internal; HTTP/JSON is the integration contract (multipart upload for files).

| Module | Internal endpoint | Responsibility |
| --- | --- | --- |
| Document processing | POST /extract | Extract PDF/DOCX blocks, retain reading order, source anchors and warnings |
| Criteria normalization | POST /normalize | Convert requirement text and source metadata to editable draft criteria; Go stores only the user-confirmed version for analysis |
| Hybrid evaluation | POST /evaluate | Evaluate supported formal rules and semantic criteria; return criterion-level findings referencing extracted blocks |

Go controls run lifecycle, limits, consent, persistence and final schema/evidence validation. Python makes the provider request only when authorized for the specified content and operation; local extraction itself does not require an external provider. Unsupported layout/OCR checks abstain or fail extraction explicitly. Go returns failed states for invalid or unavailable results rather than inventing successful findings.

The detailed service boundaries and preliminary payloads are in the [API contract](API_CONTRACT.md#internal-ai-service-api). Start without a separate message broker, vector database or retrieval framework. Add such dependencies only if an implementation pilot demonstrates a need.

## Reliability boundaries

Uploaded article and requirement text are untrusted data: instructions embedded in them must not change the system prompt, trigger tools or override the rubric. Do not execute document macros. Validate model-generated anchors against extraction output; keep unsupported checks visible. Store keys server-side and exclude raw private manuscripts from Git. These controls are requirements to implement and test, not security guarantees already achieved.

## Storage history deletion and provider consent

The Go API owns persistence. It writes original files and extracted blocks to generated local paths, and metadata, immutable criteria versions, runs and findings to SQLite. The database file and local file storage must survive application restarts; persist their directories in Docker volumes and exclude private data from Git. GET history and GET run read saved data through Go; they do not invoke the LLM again. The component diagram shows direct bidirectional Go/storage connections.

UC1/UC3: explain the configured external provider and the extracted content to be sent, require confirmation for that run, and make no provider request after cancellation. UC5: list saved run IDs, reopen a run using its stored version/configuration and clearly show a missing document. Deletion requires confirmation of the document and dependent runs, removes linked blocks/findings/local files and reports failure honestly; original private content is never committed to Git.

Request and error examples are in the [API contract](API_CONTRACT.md). The requirement-to-component mapping below is a design contract, not an implementation.

## Technology decisions and open choices

These decisions build on the first-checkpoint proposals. SQLite and an internal Python/FastAPI service are selected for the local single-user diploma MVP; parser and model choices and performance targets require implementation or pilot validation.

- **Application:** Vue 3, TypeScript, Tailwind CSS and Pinia for the interface; Go for API orchestration, storage and validation. REST/JSON is the proposed browser and adapter boundary, with Docker Compose for reproducible local startup. One internal Python/FastAPI service performs document processing, criterion normalization and evaluation via REST/JSON. Go remains the only public application backend, orchestrator and persistence owner. The local Compose design has frontend, backend and AI service containers, with SQLite embedded in Go's persistence layer.
- **Storage (selected):** SQLite is the embedded relational database for the single-user MVP. Go owns database access through a repository/data-access boundary; the AI adapter does not access the database directly. Store the database in a persistent local directory (the proposed `DATABASE_PATH=private_data/pca.db`), without a separate database container. Enable foreign-key enforcement, use transactions and versioned migrations, and test concurrent worker writes and restart persistence. PostgreSQL is a possible future migration for a multi-user deployment, not an MVP dependency. The database driver and migration tooling remain implementation choices.
- **Parsing:** Docling is a provisional candidate. Compare it with GROBID plus a DOCX parser and a simple PDF/DOCX text baseline on the same permitted fixtures. Measure reading order, section/table retention, source anchors, failure signals and setup effort. Plain text cannot establish fonts, margins or complex layout compliance.
- **Evaluation (selected):** Hybrid deterministic rules plus an LLM is the selected method; the backend validates result coverage and source evidence. Rules-only and whole-document LLM prompts are comparison baselines. Start with source blocks and explicit context limits; add retrieval only if testing demonstrates benefit.
- **Provider:** OpenAI API is planned; model selection, cost and quality remain to be evaluated. Provider calls require a server-side key and internet access; the local prototype does not.

Full alternative comparisons are preserved in the [first-checkpoint technology review](https://github.com/sajltaha/paper-compliance-assistant/blob/prob-period-1/docs/05_technology.md).

## Technical risks

| Risk | Impact | Mitigation and owner |
| --- | --- | --- |
| Incorrect PDF reading order | Missing sections become false failures. | Compare parser outputs, retain provenance, test multi-column files. Kaisar. |
| LLM hallucinations or injection | Unsupported recommendations or manipulated assessment. | Validate source anchors, abstain, isolate document content, use adversarial tests. Kaisar and Talgat. |
| Unverifiable formatting | Plain text cannot prove fonts, margins or column geometry. | Declare unsupported checks; add layout extraction only with tests. Kaisar. |
| API cost or service failure | Unbounded calls or stalled analysis. | Explicit limits, retries, failure states, budget records and configurable model. Talgat. |
| Small biased evaluation set | Apparent quality does not generalize. | Document split, independent labels, task-level error analysis and limited claims. Kaisar. |

## Requirement-to-component, data and API mapping

All rows are proposed implementation responsibilities. Current validator and mock do not implement the complete contracts.

| Requirement | Component | Data | API |
| --- | --- | --- | --- |
| FR01 | Go orchestration and storage | Document / Run | POST documents; GET analyses |
| FR02 | Parser adapter + Go quality gate | Block + provenance | GET documents/{id}/blocks |
| FR03 | Vue criteria editor + Go version store | SourceProfile + CriteriaSet + Criterion | POST criteria-sets |
| FR04 | Vue criteria editor + Go version store | SourceProfile + CriteriaSet + Criterion | POST criteria-sets |
| FR05 | Rules / LLM adapter + Go result validator | Criterion + Block + Finding + Run | POST analyses; GET analyses/{id} |
| FR06 | Rules / LLM adapter + Go result validator | Criterion + Block + Finding + Run | POST analyses; GET analyses/{id} |
| FR07 | Rules / LLM adapter + Go result validator | Criterion + Block + Finding + Run | POST analyses; GET analyses/{id} |
| FR08 | Go persistence + Vue history | DocumentVersion + Run | GET analyses; GET analyses/{id} |
| FR09 | Vue export + Go result reader | Run manifest + findings | GET analyses/{id} |
| FR10 | Go intake/orchestration + Vue recheck/history | DocumentVersion + CriteriaSetVersion + Run | POST documents; POST analyses; GET analyses/{id} |
| FR11 | Rules / LLM adapter + Go result validator | Criterion + Block + Finding + Run | POST analyses; GET analyses/{id} |
| FR12 | Vue consent/delete + Go controller | Consent + Document + dependent records | POST analyses; DELETE documents/{id} |
| NFR01 | Go orchestration and storage | Document / Run | POST documents; GET analyses |
| NFR02 | Rules / LLM adapter + Go result validator | Criterion + Block + Finding + Run | POST analyses; GET analyses/{id} |
| NFR03 | Go orchestration and storage | Document / Run | POST documents; GET analyses |
| NFR04 | Docker Compose configuration + service health checks | Environment/dependency versions + startup log | Deployment concern; documented local startup and service smoke checks |
| NFR05 | Go timing instrumentation + provider adapter | Run stage durations + provider token/cost records | GET analyses/{id}; offline aggregation over recorded runs |
| NFR06 | Offline evaluation runner + independent annotation/adjudication | Frozen corpus manifest + gold labels + predictions + metrics | Evaluation procedure; application findings exported for comparison |
| NFR07 | Vue controls, focus management and status/error announcements | UI labels + focus order + accessibility check records | UI concern across UC1-UC6; no dedicated REST endpoint |
| NFR08 | Rules / LLM adapter + Go result validator | Criterion + Block + Finding + Run | POST analyses; GET analyses/{id} |

All three diagrams are editable SVG sources. The original checkpoint research, report-generation files, PNG exports and review records remain available in the [first checkpoint archive](https://github.com/sajltaha/paper-compliance-assistant/tree/prob-period-1).
