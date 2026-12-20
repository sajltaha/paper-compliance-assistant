# 7 Architecture and diagrams

The context, use-case, component, deployment, sequence and ER diagrams describe the same local single-user Capstone MVP (PCA-25 design baseline, pending team review). The author operates a Vue client; the Go application coordinates storage, validation and the internal AI service. Document extraction, criterion normalization and hybrid evaluation are modules of one internal Python/FastAPI service. The parser and judge remain replaceable adapters. The external AI provider is outside the local trust boundary. No separate admin system or multi-user authentication is assumed for the first local MVP.

![Figure 1 System context and external processing boundary](../diagrams/01_context.svg)

![Figure 2 User scenarios in the compliance checking system](../diagrams/02_use_cases.svg)

![Figure 3 Components and interfaces](../diagrams/03_components.svg)

![Figure 4 Local Docker Compose deployment](../diagrams/04_deployment.svg)

![Figure 5 Analysis sequence and consent boundary](../diagrams/05_sequence.svg)

![Figure 6 Logical ER model](../diagrams/06_er.svg)

## Processing flow and data model

The Go backend validates an upload, computes its content hash and stores the file under a generated path. It sends the file to the Python service for extraction, stores structured blocks and exposes extraction warnings. The service prepares draft criteria from the requirement source. The user confirms normalized criteria. A versioned analysis run then executes supported rules and semantic checks, validates results and evidence, persists the outcome and returns it for inspection. A provider failure yields an explicit failed run. Rechecking a revision creates a separate run.

Document rows identify immutable manuscript or requirement-source files; revisions link to the previous document, while pasted requirement sources have their own source identity. Blocks are keyed by document ID + block ID. Each criteria set has immutable versions containing confirmed criteria and the retained requirement source. A run references exactly one document and one confirmed set/version. A finding is unique per run and criterion; evidence references blocks of that run's document. Rule-source references resolve through the criterion version. The consent and attempt records belong to the operation/run. Run state, configuration, parser and timing metadata are recorded independently of the findings-only schema.

The public API uses documents/blocks, criterion drafts, confirmed criteria sets, analyses/history and deletion resources. Go owns a local bounded worker and persists queued, processing, completed and failed states. No distributed message broker is needed. The [API contract](API_CONTRACT.md) defines fields, failures, consent and retry policy; [synthetic fixtures](contract_fixtures.json) support PCA-27.

## Internal AI service boundary

The AI service receives requests only from Go and has no direct access to SQLite. Python packages and implementation details remain internal; HTTP/JSON is the integration contract (multipart upload for files).

| Module | Internal endpoint | Responsibility |
| --- | --- | --- |
| Document processing | POST /extract | Extract PDF/DOCX blocks, retain reading order, source anchors and warnings |
| Criteria normalization | POST /normalize | Convert requirement text and source metadata to editable draft criteria; Go stores only the user-confirmed version for analysis |
| Hybrid evaluation | POST /evaluate | Evaluate supported formal rules and semantic criteria; return criterion-level findings referencing extracted blocks |

Go controls run lifecycle, limits, consent, persistence and final schema/evidence validation. Python makes the provider request only when authorized for the specified content and operation; local extraction itself does not require an external provider. Unsupported layout/OCR checks abstain or fail extraction explicitly. Go returns failed states for invalid or unavailable results rather than inventing successful findings.

The interfaces and v1 payloads are defined in the [API contract](API_CONTRACT.md#internal-ai-service-api). The extraction ([PCA-24](https://github.com/sajltaha/paper-compliance-assistant/pull/11)) and hybrid ([PCA-26](https://github.com/sajltaha/paper-compliance-assistant/pull/12)) PoCs are experiments, not HTTP implementations; their block IDs and findings schema remain compatible, while the PoC quality/consent envelopes need adapting. Start without a separate message broker, vector database or retrieval framework. Add such dependencies only if an implementation pilot demonstrates a need.

## Reliability boundaries

Uploaded article and requirement text are untrusted data: instructions embedded in them must not change the system prompt, trigger tools or override the rubric. Do not execute document macros. Validate model-generated anchors against extraction output; keep unsupported checks visible. Store keys server-side and exclude raw private manuscripts from Git. These controls are requirements to implement and test, not security guarantees already achieved.

## Storage history deletion and provider consent

The Go API owns persistence. It writes original files to generated local paths and stores extracted blocks, metadata, immutable criteria versions, runs and findings in SQLite. Large extracted content may be stored locally behind Go only if the persistence contract remains unchanged. The database file and local file storage must survive application restarts; persist their directories in Docker volumes and exclude private data from Git. GET history and GET run read saved data through Go; they do not invoke the LLM again. The component diagram shows direct bidirectional Go/storage connections.

UC2/UC3: before external normalization or evaluation, Go presents the specific input, provider and model; a server-issued grant binds that operation and input snapshot. Cancellation or changed inputs prevent provider access. Local extraction and deterministic checks require no provider call. UC5: list saved run IDs, reopen a run using its stored version/configuration and clearly show a missing document. Deletion requires confirmation of the document and dependent runs, removes linked blocks/findings/local files and reports failure honestly; original private content is never committed to Git.

Request and error examples are in the [API contract](API_CONTRACT.md). The requirement-to-component mapping below is a design contract, not an implementation.

## Technology decisions and open choices

These decisions build on the first-checkpoint proposals. SQLite and an internal Python/FastAPI service are selected for the local single-user diploma MVP; parser and model choices and performance targets require implementation or pilot validation.

- **Application:** Vue 3, TypeScript, Tailwind CSS and Pinia for the interface; Go for API orchestration, storage and validation. REST/JSON is the proposed browser and adapter boundary, with Docker Compose for reproducible local startup. One internal Python/FastAPI service performs document processing, criterion normalization and evaluation via REST/JSON. Go remains the only public application backend, orchestrator and persistence owner. The local Compose design has frontend, backend and AI service containers, with SQLite embedded in Go's persistence layer. The browser uses a loopback-only frontend port with same-origin /api proxying to Go; Go and Python ports are not published, and only Python needs provider credentials.
- **Storage (selected):** SQLite is the embedded relational database for the single-user MVP. Go owns database access through a repository/data-access boundary; the AI adapter does not access the database directly. Store the database in a persistent local directory (the proposed `DATABASE_PATH=private_data/pca.db`), without a separate database container. Enable foreign-key enforcement, use transactions and versioned migrations, and test concurrent worker writes and restart persistence. PostgreSQL is a possible future migration for a multi-user deployment, not an MVP dependency. The database driver and migration tooling remain implementation choices.
- **Parsing:** Docling is a provisional candidate. Compare it with GROBID plus a DOCX parser and a simple PDF/DOCX text baseline on the same permitted fixtures. Measure reading order, section/table retention, source anchors, failure signals and setup effort. Plain text cannot establish fonts, margins or complex layout compliance.
- **Evaluation (selected):** Hybrid deterministic rules plus an LLM is the selected method; the backend validates result coverage and source evidence. Rules-only and whole-document LLM prompts are comparison baselines. Start with source blocks and explicit context limits; add retrieval only if testing demonstrates benefit.
- **Provider:** OpenAI API is planned; model selection, cost and quality remain to be evaluated. Provider calls require a server-side key and internet access; the local prototype does not.

Full alternative comparisons are preserved in the [first-checkpoint technology review](https://github.com/sajltaha/paper-compliance-assistant/blob/prob-period-1/docs/05_technology.md).

## Architecture decision records

These records document previously selected team architecture choices and their trade-offs. The specific v1 protocol and deployment details remain reviewable through PCA-25.

| ADR | Context and alternatives | Decision and justification | Consequences / validation |
| --- | --- | --- | --- |
| ADR-01 — SQLite | Single local user, saved analyses. Alternatives: PostgreSQL server or JSON files only. | SQLite embedded in Go; relational keys/transactions support consistent versioned history without operating a database server. JSON files alone complicate relationships and updates; PostgreSQL adds administration not required for one user. | Go owns migrations, foreign keys, transactions and durable volume; test restart, deletion and worker writes (PCA-45/47). Revisit PostgreSQL if multi-user concurrency is required. |
| ADR-02 — Go/Python service boundary | Go application and Python document/AI ecosystem. Alternatives: all-Go parsing/models, Python subprocess for each invocation, or external public AI microservice. | One private FastAPI process behind the Go REST API; avoid rewriting Python parser libraries, isolate adapter changes, and enable separate development against versioned HTTP fixtures. Go is the only browser API and data owner. | Introduces serialization, service failure and deadline handling. No Python SQLite mount; contract and typed errors tested in PCA-27/37/47. No independent public AI deployment. |
| ADR-03 — Local monorepo and Compose | Two students, one application. Alternatives: separate repos/services with separate release coordination. | Keep frontend, backend and AI modules in one repository; Compose runs three containers with one public local Go API and persistent volumes. Shared contract, tests and diagrams evolve together. | Separate folders and feature branches prevent unnecessary conflicts; frontend assets are served through local frontend proxy; only localhost is exposed. Compose and proxy configuration remain planned (PCA-31/32/47). |
| ADR-04 — Hybrid evaluation | Formal and semantic criteria, explainability concerns. Alternatives: deterministic rules only or unrestricted whole-document LLM. | Use bounded formal rules where extraction supports them; use authorised LLM only for semantic items, then validate findings and evidence in Go. Abstain for unclear/unsupported evidence. | More interfaces and validation work than a single prompt; compare B0/B1/B2 in PCA-48/50. Parser/model selection and accuracy remain unverified. |

## Standards applicability

The standards guide the work but do not establish compliance or certification; the project uses public scope descriptions, not a full clause-by-clause audit.

| Reference | Application to this design | Evidence / limitation |
| --- | --- | --- |
| [ISO/IEC/IEEE 29148:2018](https://www.iso.org/standard/72089.html) | Requirements engineering: identifiable, verifiable requirements and traceability. | SRS, requirements.csv, test_plan.csv and current backlog from PCA-23; no formal process audit. |
| [ISO/IEC/IEEE 42010:2022](https://www.iso.org/standard/74393.html) | Architecture description for relevant stakeholder concerns and related views. | Context/use-case, component, deployment, sequence and ER diagrams with decision rationale; no claim of conforming to every requirement of the standard. |
| [ISO/IEC 25010:2023](https://www.iso.org/standard/78176.html) | Product quality considerations: functional suitability, performance, reliability, security and usability-related interaction. | NFR01–NFR08 and planned T13–T20; actual quality metrics require implementation and evaluation. |


### Kazakhstan applicability (post-PA2 review)

The [Law of the Republic of Kazakhstan on Standardization, Article 26](https://old.adilet.zan.kz/rus/docs/Z1800000183) generally treats standards as voluntary unless required by legislation. These national references supplement the international engineering guidance above; no formal adoption, certification or clause-by-clause conformity is claimed. Public catalogue descriptions were checked; full national standard texts were not audited.

| National reference | Practical application | Existing implementation gate/evidence |
| --- | --- | --- |
| [ST RK ISO/IEC/IEEE 42010-2016](https://new-shop.ksm.kz/catalog/?PAGEN_1=195&page=161&view=table) (architecture description; listed as active in KazStandard) | Document architecture views, interfaces and decisions. Keep the international 2022 reference as well; editions are not interchangeable. | PCA-25: six diagrams, ADRs and API contract; update as implementation evolves. |
| [ST RK 34.015-2002](https://new-shop.ksm.kz/catalog/document/898/) (technical assignment for automated systems) | Cross-check the scope, purpose, requirements, implementation and acceptance evidence when assembling the diploma technical assignment; the existing SRS is not asserted to be a formally compliant technical assignment. | PCA-23/29/49: SRS, traceability, plan, final technical documentation. |
| [ST RK ISO/IEC 23894-2025](https://new-shop.ksm.kz/catalog/document/76782/) (AI risk management; effective 1 January 2026) | Identify and review hallucination, unsupported evidence, privacy, prompt injection, model errors and cost risks throughout the lifecycle. | PCA-29/42/46/48: risk register, risk controls, benchmark and residual risks. |
| [ST RK 4011-2025](https://new-shop.ksm.kz/catalog/document/76779/) (secure software development; effective 1 January 2026) | Secure file processing, secret management, dependency/update review, vulnerability remediation and security regression tests. | PCA-33/39/43/46/47: bounded input, private files, server credentials, consent, security/integration tests. |

No verified national adoption of the exact ISO/IEC/IEEE 29148:2018 or ISO/IEC 25010:2023 editions was identified in this public review. Do not mislabel Russian national GOST R documents as Kazakhstan standards.

### Legal and privacy design considerations

- [Kazakhstan Law on Artificial Intelligence No. 230-VIII (17 November 2025)](https://old.adilet.zan.kz/rus/docs/Z2500000230), particularly Articles 15, 18 and 21: retain risk and technical documentation, ensure reliable operation, provide clear user information and terms before use, and identify AI-assisted findings. Preserve rule/mock/LLM provenance in structured results and display it in the UI. The MVP is advisory and never decides publication acceptance. Verify the applicable risk category and current implementing rules before any external/public deployment; do not claim legal compliance or formal classification. The legal definition of synthetic outputs is narrower than all AI-generated text; explicit provenance is a precaution, not a claim that all recommendations require statutory synthetic-content marking.
- [Kazakhstan Law on Personal Data and Their Protection No. 94-V, Articles 7, 12 and 16](https://old.adilet.zan.kz/rus/docs/Z1300000094): local data storage in Kazakhstan where applicable, lawful processing grounds and assessment of cross-border transfers. For external normalization/evaluation, minimize and de-identify inputs where feasible (names, email addresses, affiliations and other identifying or confidential content), use rights-cleared data, show the exact payload/provider/operation and obtain the existing scoped consent. The uploader's consent alone does not necessarily establish a lawful basis for every third party's data. Block restricted, confidential or otherwise unauthorized content from external processing; retain local/mock options. Verify provider processing/retention, authorization and cross-border conditions before live real-data tests. No personal source text or secrets in Git/diagnostic logs.
- These are implementation and release acceptance safeguards, not an assertion that the current offline PoCs implement them. Map the checks to FR12/T12, NFR03/T15 and PCA-39/42/43/46/47; revise the requirements/test specification during implementation if necessary. No change to monorepo, SQLite, internal FastAPI or hybrid evaluation decisions.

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
| FR03 | Vue criteria editor + Go version store + Python normalization | SourceProfile + CriteriaSet + Criterion | POST criteria-drafts; POST criteria-sets |
| FR04 | Vue criteria editor + Go version store + Python normalization | SourceProfile + CriteriaSet + Criterion | POST criteria-sets |
| FR05 | Rules / LLM adapter + Go result validator | Criterion + Block + Finding + Run | POST analyses; GET analyses/{id} |
| FR06 | Rules / LLM adapter + Go result validator | Criterion + Block + Finding + Run | POST analyses; GET analyses/{id} |
| FR07 | Rules / LLM adapter + Go result validator | Criterion + Block + Finding + Run | POST analyses; GET analyses/{id} |
| FR08 | Go persistence + Vue history | DocumentVersion + Run | GET analyses; GET analyses/{id} |
| FR09 | Vue export + Go result reader | Run manifest + findings | GET analyses/{id} |
| FR10 | Go intake/orchestration + Vue recheck/history | DocumentVersion + CriteriaSetVersion + Run | POST documents; POST analyses; GET analyses/{id} |
| FR11 | Rules / LLM adapter + Go result validator | Criterion + Block + Finding + Run | POST analyses; GET analyses/{id} |
| FR12 | Vue consent/delete + Go controller | Consent + Document + dependent records | POST criteria-drafts; POST analyses; DELETE documents/{id} |
| NFR01 | Go orchestration and storage | Document / Run | POST documents; GET analyses |
| NFR02 | Rules / LLM adapter + Go result validator | Criterion + Block + Finding + Run | POST analyses; GET analyses/{id} |
| NFR03 | Go orchestration and storage | Document / Run | POST documents; GET analyses |
| NFR04 | Docker Compose configuration + service health checks | Environment/dependency versions + startup log | Deployment concern; documented local startup and service smoke checks |
| NFR05 | Go timing instrumentation + provider adapter | Run stage durations + provider token/cost records | GET analyses/{id}; offline aggregation over recorded runs |
| NFR06 | Offline evaluation runner + independent annotation/adjudication | Frozen corpus manifest + gold labels + predictions + metrics | Evaluation procedure; application findings exported for comparison |
| NFR07 | Vue controls, focus management and status/error announcements | UI labels + focus order + accessibility check records | UI concern across UC1-UC6; no dedicated REST endpoint |
| NFR08 | Rules / LLM adapter + Go result validator | Criterion + Block + Finding + Run | POST analyses; GET analyses/{id} |

All six diagrams are editable SVG sources. The original checkpoint research, report-generation files, PNG exports and review records remain available in the [first checkpoint archive](https://github.com/sajltaha/paper-compliance-assistant/tree/prob-period-1).
