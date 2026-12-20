# 6 Requirements specification

## Capstone MVP scope

This is the requirements baseline for the Capstone MVP, not a record of completed features. It retains the 12 functional and 8 non-functional requirements from the first checkpoint. Must = required for the MVP; Should = deliver if capacity remains after all Must items. Numerical targets are planned, not measured achievements.

**In scope:** one local user, one English text-based PDF/DOCX manuscript per analysis, pasted or attached conference requirements, editable and confirmed criteria, hybrid rule/LLM checking, evidence-linked findings, explicit uncertainty, recommendations, saved history, recheck and deletion. The Vue client calls only the Go API; Go owns persistence (SQLite and local files), consent and final validation. Python/FastAPI is internal and handles extraction, normalization and hybrid evaluation. Explicit consent is required before any external OpenAI request; local operations do not require provider consent.

**Out of scope:** login, multiple users or roles, shared/cloud storage, automated publication decisions, plagiarism certification, OCR/scanned-document processing, universal visual/layout compliance and PDF report export. JSON export is optional (FR09); it is not required for the MVP demonstration.

The system assists revision decisions; it does not replace scientific peer review or certify conference acceptance.

## Functional and non-functional requirements

| ID | Priority | Requirement | Acceptance criterion | Test |
| --- | --- | --- | --- | --- |
| FR01 | Must | Upload a scientific paper in PDF or DOCX | A valid supported file at or below 20 MiB (20,971,520 bytes) creates a document ID; unsupported, malformed, encrypted (including PDFs with an empty opening password) or oversize files return an explicit error. | T01 |
| FR02 | Must | Extract document text and retain provenance | Extracted text blocks have stable block IDs, reading order, section labels where identifiable and PDF pages where available; DOCX uses paragraph/table anchors and no fabricated page numbers. Missing or unreliable extraction is reported. | T02 |
| FR03 | Must | Enter or attach conference requirements | A user can paste criteria or attach a text-based PDF/DOCX requirement source; original wording and source identifiers are retained. Source metadata records venue, edition, track/paper type, submission stage, rule source/version and capture date; unknown fields are explicitly unknown. | T03 |
| FR04 | Must | Confirm normalized criteria before analysis | A user can review and edit draft criterion wording, category, threshold, priority and applicability; analysis requires a confirmed version. Preserve mandatory/recommended/optional modality, source references and user-confirmed applicability. | T04 |
| FR05 | Must | Run a criterion-based analysis | Every applicable criterion returns pass, fail or insufficient_evidence; excluded criteria return not_applicable with a reason. No criterion silently disappears. | T05 |
| FR06 | Must | Show grounded findings and recommendations | Each finding identifies the criterion, its original requirement source and a clear explanation. When manuscript evidence is available, cite verified block IDs and matching quotes; recommendations are actionable where appropriate. Missing or unsupported evidence is explicit, never fabricated; anonymity warnings do not certify anonymity. | T06 |
| FR07 | Must | Keep formal and semantic checks distinct | Results identify engine=rule or engine=llm and state unsupported layout checks; plain text is never used to certify font size or margins. | T07 |
| FR08 | Must | Save and retrieve analysis history | After restart, a local single user can list and reopen saved runs, including document metadata, criterion versions, results and run configuration, from SQLite and local storage without a new provider request. | T08 |
| FR09 | Should | Export a structured result | If scheduled after all Must items, a completed analysis can be downloaded as JSON with document hash, criterion version and model/prompt configuration. PDF export is outside MVP. | T09 |
| FR10 | Must | Recheck a revised manuscript | A new manuscript creates a new document version and run; the earlier result remains identifiable. | T10 |
| FR11 | Must | Handle external AI failures | Timeout, refusal, invalid JSON and provider errors produce explicit failed states with a documented retryable flag. Transient failures allow bounded retry; invalid output follows a bounded validation/retry policy; refusals and permanent errors require an appropriate input/configuration change and are not retried automatically. No successful assessment is invented. | T11 |
| FR12 | Must | Explain processing and deletion controls | Before any external AI call (including criteria normalization), the UI identifies the configured provider, operation and specific content to be sent; explicit consent is required and cancellation sends nothing. The user can confirm deletion of stored files and linked results, with failures reported. | T12 |
| NFR01 | Must | Reproducible evaluation | Each run records document hash, confirmed criteria/version, parser/model ID and version where available, prompt/schema version, sampling settings and timestamp. Unavailable metadata is marked unknown, not invented. | T13 |
| NFR02 | Must | Validate structured data | All accepted results satisfy the shared JSON schema; each criterion occurs once; all cited block IDs exist and quoted text matches source text after documented whitespace normalization. | T14 |
| NFR03 | Must | Protect secrets and local files | API keys remain server-side in the environment; examples contain placeholders. Uploads use generated paths and bounded size/type validation; document text cannot trigger tools or override instructions. The browser calls Go only; the internal service has no direct SQLite access. | T15 |
| NFR04 | Must | Reproduce local setup | On a documented supported Docker environment, one Docker Compose command starts the implemented services after environment setup; smoke checks are documented. Target for implementation stage. | T16 |
| NFR05 | Should | Measure user-visible latency and cost | Report p50/p95 latency, provider tokens and estimated cost per run on specified hardware and corpus; proposed target p95 <= 120 s for <= 10 text-PDF pages and <= 10 criteria, to be revised after pilot. | T17 |
| NFR06 | Must | Assess correctness against human labels | Evaluate at least 20 held-out rights-cleared manuscripts with 8–12 criteria each, separate from 8 development manuscripts; freeze the split and labels before tuning. Report macro-F1 by criterion type, abstention coverage and supported-evidence rate. See the evaluation plan for baselines and measurement protocol. | T18 |
| NFR07 | Should | Make key flows accessible | Core controls support keyboard navigation, visible focus and labeled error/status messages on desktop and narrow screens. | T19 |
| NFR08 | Must | Expose unsupported capabilities honestly | UI and reports distinguish unavailable OCR/layout checks from checked failures; unknown evidence is never a pass. Failed conversion and unreadable/scanned content must fail or be explicitly rejected by the extraction quality gate before rule or AI evaluation. | T20 |

Four result states avoid conflating absent evidence with compliance: `pass`, `fail`, `insufficient_evidence` and `not_applicable`. A document with no extractable text must fail extraction rather than receive a compliant result. Criteria requiring unsupported visual metadata stay unverified. Ambiguous requirements must be confirmed by the user before becoming executable rules.

The versioned result contract uses criterion_id, status, engine, explanation, evidence and recommendation. Evidence contains block_id and a matching quote; PDF page numbers are nullable and DOCX uses paragraph/table anchors. The rule source is resolved from the confirmed criterion version. The backend checks completeness, uniqueness, schema conformance and anchor validity before exposing results. The API details are maintained separately under PCA-25.

## Backlog and responsibilities

[YouTrack MVP board](https://paper-compliance-assistant.youtrack.cloud/agiles/204-1/current) is the task source of truth. The [traceability matrix](requirements.csv) maps each requirement to its priority, acceptance criterion, use case, test, owner and implementation/verification cards. [Test plan](test_plan.csv) defines T01–T20; these are planned verification procedures, not claims of executed application tests. The optional JSON export has no dedicated implementation card yet; reconsider it after Must items.

| Stage | Talgat | Kaisar |
| --- | --- | --- |
| PA2 — design and PoCs | PCA-23, PCA-25, PCA-27, PCA-29 | PCA-24, PCA-26, PCA-28, PCA-30 |
| MTR — initial integrated flow | PCA-31, PCA-33, PCA-37, PCA-38 | PCA-32, PCA-34, PCA-35, PCA-36 |
| PA3 — criteria and evaluation | PCA-39, PCA-43, PCA-44 | PCA-40, PCA-41, PCA-42 |
| PA4 — history and verification | PCA-45, PCA-47 | PCA-46, PCA-48 |
| ETR — final MVP and defense | PCA-49 | PCA-50 |

Talgat owns the web application, public API, storage, consent and integration. Kaisar owns document processing, criteria normalization, rule/LLM evaluation and AI verification; UX review is his design contribution. Shared requirements require both sides to meet the agreed contract. PA2 PoCs and design artifacts support later implementation but do not establish end-to-end functionality.

## Analysis to requirements and tasks

The DA-R identifiers refer to the original domain analysis retained in the [first-checkpoint archive](https://github.com/sajltaha/paper-compliance-assistant/tree/prob-period-1). The implementation references below now use the current Capstone backlog.

| Analysis | Requirements | Implementation tasks | Design consequence |
| --- | --- | --- | --- |
| DA-R1 | FR03 FR04 FR08 NFR01 | PCA-39 PCA-40 PCA-43 PCA-45 | Venue/edition/type/stage and frozen rule source belong to the confirmed version. |
| DA-R2 | FR02 FR05 FR07 | PCA-34 PCA-35 PCA-41 | Use labelled main-text/reference sections; abstain if counting cannot be established. |
| DA-R3 | FR04 FR05 NFR08 | PCA-39 PCA-40 PCA-41 PCA-42 | Required/optional/unknown have different applicability and result states. |
| DA-R4 | FR06 NFR02 | PCA-42 PCA-43 PCA-46 | Both rule source and manuscript anchors are checked. |
| DA-R5 | FR05 FR06 NFR08 | PCA-41 PCA-42 PCA-44 PCA-46 | Located identifier warnings are limited checks, never anonymity certification. |
| DA-R6 | FR02 NFR08 | PCA-34 PCA-35 PCA-46 | Conversion failures cannot become a pass. |
| DA-R7 | FR03 FR04 NFR01 | PCA-39 PCA-40 PCA-43 | Confirm editable source-derived rules and preserve version. |
| DA-R8 | FR06 NFR02 | PCA-42 PCA-43 PCA-46 | Check evidence support separately from quote existence. |

The first-checkpoint archive remains available; the baseline is updated for Capstone without changing the original archived submission.
