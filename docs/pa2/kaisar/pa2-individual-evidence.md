# PA2 — Project Plan, Requirements and Design: individual evidence (Kaisar)

Review draft, 20 December 2026. Paper Compliance Assistant / Development of an Intelligent Web System for Analyzing Scientific Articles for Compliance with Scientific Conference Requirements and Generating Recommendations.

Kaisar Nuryshev — AI/document processing, internal Python/FastAPI, evaluation and UX support. Talgat Sailaubekov owns Vue/Go, storage and integration. The common design is referenced rather than claimed as individual work. PA2 is a design and proof-of-concept checkpoint, not the integrated MVP. As of this draft the PoCs are in separate unmerged PRs.

## Requirements and backlog (8/30)

Shared baseline: [SRS](https://github.com/sajltaha/paper-compliance-assistant/blob/a5ab0d43e42d0d3398a4d429028a4c38f2854444/docs/06_requirements.md), [architecture](https://github.com/sajltaha/paper-compliance-assistant/blob/cf48ca77a9db1093974be0be3bcac9914ac467bd/docs/07_architecture.md), [API contract](https://github.com/sajltaha/paper-compliance-assistant/blob/cf48ca77a9db1093974be0be3bcac9914ac467bd/docs/API_CONTRACT.md), [JSON schema](https://github.com/sajltaha/paper-compliance-assistant/blob/cf48ca77a9db1093974be0be3bcac9914ac467bd/docs/ai_contract.schema.json). Requirements priority is Must/Should/Could; the shared SRS provides unique IDs, priority and acceptance criteria. PCA-23 is the shared SRS/backlog update by Talgat. The PCA-23 revision and its 20 planned test cases are in PR #15; PR #16 supplies the updated architecture and contract. These are proposed shared artifacts, still unmerged.

| PA2 issue | Traceability | Acceptance evidence / current boundary |
|---|---|---|
| [PCA-24](https://paper-compliance-assistant.youtrack.cloud/issue/PCA-24) | FR01–02, NFR08 (Must) | Ordered stable PDF blocks with actual pages, warnings and explicit failure; 12 synthetic tests passed in assisted Linux and independently on Kaisar's Mac (0.035 s); empty-password encryption now rejected. DOCX, real-paper diagnostics and final parser pending. |
| [PCA-26](https://paper-compliance-assistant.youtrack.cloud/issue/PCA-26) | FR05–07, FR11, NFR01–02, NFR08 (Must) | Confirmed criteria, one finding each, four statuses, rule/mock pathways; schema and lexical anchors validated, error never becomes success. 32 synthetic tests passed in assisted Linux and independently on Kaisar's Mac (0.004 s). Real semantic judgment, original requirement source, retry, HTTP pending. |
| [PCA-28](https://paper-compliance-assistant.youtrack.cloud/issue/PCA-28) | FR01–04, FR05–08, FR10, FR12 (Must), NFR07 (Should) | Updated standalone mock interactions; confirmation/consent, separate simulated runs, history/recheck/delete, visible limitations. No persistence or real processing. Desktop/390px automated browser smoke passed on Kaisar’s Mac; full accessibility audit pending. |
| [PCA-30](https://paper-compliance-assistant.youtrack.cloud/issue/PCA-30) | NFR01 and NFR06 (Must), NFR05 (Should) | Proposed protocol, workload, dependencies and risks; benchmark not run. |

Prioritize Must FR02/NFR08 first, then FR05–07/11/NFR02, then consent/history and verification protocol; accessibility and cost measurement remain Should, not silently dropped. FR03/04 criteria-file ingestion and confirmation, FR08 persistent storage and FR12 actual deletion remain shared implementation tasks. FR09 JSON export is Should. Scope excludes OCR/scans, unsupported formatting guarantees, multi-user and automated publication decisions.

Standards: ISO/IEC/IEEE 29148:2018 (https://www.iso.org/standard/72089.html), requirements-engineering guidance, informs unique testable requirements, priorities, traceability and acceptance criteria. ISO/IEC/IEEE 42010:2022 (https://www.iso.org/standard/74393.html), architecture-description guidance, informs stakeholder concerns, context/use-case/component views, decision rationale and consistency. This is an applicability mapping based on the public standard descriptions, not formal certification or a full clause audit. ISO/IEC 25010:2023 also informs quality attributes in the revised shared architecture. National/local standards applicability is pending supervisor review.

## Justified architecture and design (10/30)

The team design keeps Vue as the client; Go is the only public API and owns consent, orchestration, storage (SQLite/local files), error handling, final validation; internal Python/FastAPI owns extraction, normalization and hybrid evaluation. OpenAI is a planned external provider authorized separately before each external normalization or evaluation operation. One Python process with replaceable adapters avoids premature microservices, queues and vector databases. Local SQLite supports the single-user scope without an extra database container. Python must not access the DB. The shared editable diagrams are [context](https://github.com/sajltaha/paper-compliance-assistant/blob/cf48ca77a9db1093974be0be3bcac9914ac467bd/diagrams/01_context.svg), [use cases](https://github.com/sajltaha/paper-compliance-assistant/blob/cf48ca77a9db1093974be0be3bcac9914ac467bd/diagrams/02_use_cases.svg), [components](https://github.com/sajltaha/paper-compliance-assistant/blob/cf48ca77a9db1093974be0be3bcac9914ac467bd/diagrams/03_components.svg), deployment, sequence and ER views. Refer to the shared architecture work/PR; do not count it as Kaisar's own diagram authoring.

Proposed internal sequence (editable Mermaid design, not implemented HTTP):
```mermaid
sequenceDiagram
    actor User
    participant Vue
    participant Go
    participant Python
    participant AI as External LLM
    User->>Vue: Select paper
    Vue->>Go: Upload
    Go->>Python: POST /extract (file)
    Python-->>Go: Ordered source blocks or explicit failure
    Vue->>Go: Requirements text
    opt External normalization (otherwise local/manual)
        Go-->>Vue: Provider/model, operation, input preview and challenge
        User->>Vue: Approve normalization or cancel
        Vue->>Go: Approve challenge; Go validates and consumes grant
    end
    Go->>Python: POST /normalize (local or authorized external)
    Python-->>Go: Draft criteria
    User->>Vue: Confirm criteria/version
    opt External evaluation (otherwise local)
        Go-->>Vue: Separate evaluation preview and challenge
        User->>Vue: Approve evaluation or cancel
        Vue->>Go: Approve challenge; Go validates and consumes grant
    end
    Go->>Python: POST /evaluate (confirmed criteria, blocks, scoped grant if external)
    opt Authorized semantic evaluation
        Python->>AI: Permitted content and criterion
        AI-->>Python: Structured finding or error
    end
    Python-->>Go: Findings or failure
    Go->>Go: Check schema, anchors and persist
    Go-->>Vue: Results or explicit error
```

### Contract reconciliation

Extraction success uses document_id, SHA-256, parser metadata, ordered blocks and quality.abstract_complete (false until verified). PDF pages are positive integers; DOCX pages may be null. Evidence references manuscript block_id, exact whitespace-normalized quote and matching page; criterion source_ref instead addresses the stored requirements source, validated by Go. Confirmed rule version, criterion modality/applicability/priority and explicit provider modes are required. The evaluation success body has status, result and metadata; errors contain only error.code/message/retryable. Typed failures map to 400, 403, 409, 422, 502 or 504 per the proposed contract; Python CLI mappings are tests, not a running HTTP service. Local semantic checks abstain; mock is isolated, and external calls are disabled in the PoC even with a matching grant. Go’s PCA-27 adapter uses httptest, not live FastAPI. Agree code/HTTP/retryability consistency and the no-unchanged-invalid-output-retry policy before integration.

### Two proposed individual decision records

**ADR-K01 — Parser adapter (provisional).** Concern: preserve reading order and page anchors in scientific PDFs; reject invalid input. Compare pypdf (simple and lightweight, synthetic column order failed), pdfplumber with a geometry heuristic (correct synthetic column order, weak on complex layouts), Docling (rich provenance/structure, larger dependencies, synthetic column order failed and headings merged), GROBID plus a DOCX parser (scientific TEI/coordinates, separate service; local CRF trial completed, selected TEI output retained incomplete tokens). Use pdfplumber as temporary PoC adapter; do not declare the final parser. Consequence: preserve stable block IDs and failure gate; benchmark on approved manuscripts and discuss integration before MTR. No OCR or table interpretation claims.

**ADR-K02 — Hybrid evaluation behind replaceable provider (proposed implementation detail).** Rules-only is reproducible and inexpensive but cannot answer semantic requirements. Whole-document LLM adds semantic coverage but is less controlled and may produce unsupported claims. Hybrid uses a verified formal rule and criterion-level semantic result behind a provider boundary with JSON/anchor checks, explicit uncertainty and failure. Use a scripted mock for PA2 until consent, key, budget and shared contract are agreed; no semantic-quality claim. Go still performs final checks, keeps persistence, and owns consent. Cost: more validation and careful handling of uncertain evidence; compare B0/B1/B2 in the planned benchmark.

### Executed technical evidence

- [PCA-24 draft PR #11](https://github.com/sajltaha/paper-compliance-assistant/pull/11), commit `3183503d058af8394f237b734509b0bdd5df68cf`, `ai/poc/extraction/`: 10/10 Python tests passed. Nine original synthetic fixtures, 3 readable (single-column two-page, interleaved columns, simple table), 6 invalid/unreadable/unsupported. pypdf 6.21.4 correct token order on single/table but not columns; pdfplumber 0.11.9 heuristic correct token order on all three, 6/5 anchored blocks on first two. Docling 2.159.1 on CPU local Linux: correct tokens for single/table; incorrect order on columns, 2 blocks each on first two; simple table not detected as structured. Common preflight rejected six, not a direct Docling/GROBID negative test. First Docling attempt failed dependency; resolved; timings include first model setup and are not benchmark. Initial GROBID loopback service was unavailable in the assisted environment; Kaisar subsequently ran GROBID 0.9.1-crf on his MacBook using Docker 29.10.2 (linux/amd64 emulation). Student local baseline reproduced 10/10 tests (0.067 s) and matching document SHA-256. Correct-order fixtures: pypdf 2/3, pdfplumber 3/3, Docling 2/3 (assisted Linux), selected GROBID TEI adapter 0/3 (student Mac); GROBID returned partial selected text for columns/single and no selected blocks for table. Common gate rejected the six negative cases before GROBID invocation. The adapter omits other TEI fields, so not a raw-parser completeness claim. Setup and single-run timing not comparable. See ADVANCED_COMPARISON.md, JSON logs and `kaisar-macos-reproduction.md` in PR #11, historical commit `3a7f8f02aefdba767df4341a413ffd59c9fae977`. Talgat reproduced 10/10 and reported an empty-password encrypted PDF bypass. Regression first reproduced the defect; the new explicit encryption gate rejects it even if text is readable. Updated assisted Linux tests passed 12/12; the baseline comparison has seven negative cases rejected and exact order unchanged (2/3 pypdf; 3/3 pdfplumber). Advanced parser diagnostics remain historical. Tested revision `1336481edde0f3b2e7a43dede2165e26a9cf8662`: Kaisar independently reran all 12 tests on his MacBook (0.035 s, OK). Results recorded in documentation-only commit `696402f64ac5c73ffb4cea08fcef6233ee641dd0`; peer re-review pending.
- [PCA-26 draft PR #12](https://github.com/sajltaha/paper-compliance-assistant/pull/12), commit `def79e3de9d29fe5bb14e591657588489e82d63b`, `ai/poc/hybrid/`: 17/17 tests, hand-authored synthetic input blocks, shared findings schema. Formal abstract threshold 8 words, found 9 -> fail with b2/page 1; semantic limitation mock pass b4/page 2. Verified completeness, single criterion results, engines, applicability, page, exact whitespace-normalized quotation, evidence, refusal/timeout/invalid output and consent. Kaisar independently reproduced 17/17 tests (0.002 s) and the example finding JSON on macOS. See `ai/poc/hybrid/kaisar-macos-reproduction.md` in PR #12, historical commit `2195ea20ffa091969123537ee848d7ac5a0bd515`. Talgat reproduced 17/17 and requested rejection of blank IDs/wording and v1 alignment. Revised direct-call body matches the pinned #16 local/mock and consent-denial fixtures; simulated timeout matches the contract error. Assisted Linux tests passed 32/32. Tested revision `772f3fccde36fa875f17743e1c4b07242288baa9`: Kaisar independently reran all 32 tests on his MacBook (0.004 s, OK). Results recorded in documentation-only commit `fa506cba45b042ff369e54539ead43869291b05b`; peer re-review pending. Neither an actual LLM inference nor end-to-end extraction integration; lexical validity is not semantic support.
- [PCA-28 draft PR #13](https://github.com/sajltaha/paper-compliance-assistant/pull/13), commit `95c157a007961d22bf579eabc49ac64c35758b41`, `prototype/index.html`, simulated-DOM smoke script passed before and after revision. Explicit per-run consent/cancel/reset, source metadata, history/reopen/recheck with independent run IDs, two-step demo removal and mobile/keyboard controls. All results are mocked and history in memory. The initially unsuccessful assisted browser setup was superseded by Kaisar's successful local Chrome automation (Node 22.17.0). Desktop and 390 px viewport assertions passed: consent/cancellation, separate run IDs, reopening without a rerun, source metadata, confirmed removal, no overflow in tested views, HTTP requests or page errors. Student screenshots show all four statuses, history and reopened results. Full accessibility and physical-device usability testing remain pending. See ux-review.md, ux-smoke-results.txt and `ux-macos-reproduction.md` on PR #13, historical commit `2e8fe78399e80ceb578fc2eb49dae9025d76a6a2`. Talgat independently reproduced the DOM test and noted CI had passed, with no blocking issue. Updated review records Mac browser results, remaining SRS/contract gaps and separate external operation consent; minor copy changes clarify local review. Updated head `9660a2775044f652af5e84161a5eedc103ecce8d`. Browser result applies to the earlier tested revision.

## Project plan, effort and risk (12/30)

[Evaluation protocol](evaluation-protocol.md) defines corpus, annotation, comparison baselines and metrics before experiments. There are no measured semantic accuracy results, external API costs or benchmark latency. [Planning and risk register](plan-and-risks.md) provides milestones, dependencies, responsibilities, remaining effort and financial risk response. Cross-checked Talgat’s [project plan PR #18](https://github.com/sajltaha/paper-compliance-assistant/pull/18): 90 Kaisar + 86 Talgat = 176 planned remaining hours; R01–R09 agree, with shared R10–R12 added to the team register. Exact Kaisar Moodle dates, supervisor advice and the common checkpoint remain pending.

## AI use log and review

ChatGPT assisted in interpreting the handoff, evaluating alternatives, creating and testing PoC code/fixtures, prototype changes, draft plans and report. Key prompts (19 December; summarized from actual instructions):
- "Изучи полностью прикреплённый файл PCA_Capstone_Handoff_Kaisar.md ... Начнём с задачи PCA-24 — Document Extraction PoC."
- "Создать отдельную ветку и draft PR от моего аккаунта stqnlee, PCA-24 перевести в «Разработка»."
- "pa2 надо сдавать ввиде ворд репорта в мудл ... начни выполнение этих моих 4 задач по очереди и говори что от меня требуется."
- User selected mock provider first; Docker initially absent, subsequently installed and ran GROBID locally; no supervisor feedback or Talgat contract confirmation yet.

Automated tests were executed in the assisted environment and reproduced independently by Kaisar on his macOS 15.7.3 ARM64 MacBook: extraction 10/10 originally and 12/12 after review, hybrid 17/17 originally and 32/32 after review, simulated DOM and actual Chrome desktop/390px checks passed. Local Docker GROBID diagnostic completed; raw output and screenshots were provided in the conversation. Student understanding, Talgat review and supervisor feedback remain required. On 20 December Talgat left review comments on PRs #11–14; the relevant fixes and updated evidence are recorded above. This is not final approval. The public YouTrack board shows PCA-24/26/28/30 in Develop and PCA-23/25/27/29 in Review; no tracker state or hours changed during reconciliation. AI assistance was also used for this contract reconciliation and local regression tests. No LLM calls to evaluate manuscripts, no invented feedback, no completed full benchmark. The PRs are draft and require review, not merged; the old checkpoint tag is unchanged. PA2 tag is not created until jointly approved. This artifact is a review draft, not an attestation of completed human review or final Moodle submission.
