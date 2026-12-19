# PA2 — Project Plan, Requirements and Design: individual evidence (Kaisar)

Draft, 19 December 2026. Paper Compliance Assistant / Development of an Intelligent Web System for Analyzing Scientific Articles for Compliance with Scientific Conference Requirements and Generating Recommendations.

Kaisar Nuryshev — AI/document processing, internal Python/FastAPI, evaluation and UX support. Talgat Sailaubekov owns Vue/Go, storage and integration. The common design is referenced rather than claimed as individual work. PA2 is a design and proof-of-concept checkpoint, not the integrated MVP. As of this draft the PoCs are in separate unmerged PRs.

## Requirements and backlog (8/30)

Shared baseline: [SRS](../../06_requirements.md), [architecture](../../07_architecture.md), [API contract](../../API_CONTRACT.md), [JSON schema](../../ai_contract.schema.json). Requirements priority is Must/Should/Could; the shared SRS provides unique IDs, priority and acceptance criteria. PCA-23 is the shared SRS/backlog update by Talgat. This mapping supersedes the legacy issue references for Kaisar's current PA2 work, without rewriting the SRS.

| PA2 issue | Traceability | Acceptance evidence / current boundary |
|---|---|---|
| [PCA-24](https://paper-compliance-assistant.youtrack.cloud/issue/PCA-24) | FR02, NFR08 (Must) | Ordered stable PDF blocks with actual pages, warnings and explicit failure; ten synthetic tests. DOCX, real-paper diagnostics and final parser pending. |
| [PCA-26](https://paper-compliance-assistant.youtrack.cloud/issue/PCA-26) | FR05–07, FR11, NFR02, NFR08 (Must) | Confirmed criteria, one finding each, four statuses, rule/mock pathways; schema and lexical anchors validated, error never becomes success. 17 tests. Real semantic judgment, original requirement source, retry, HTTP pending. |
| [PCA-28](https://paper-compliance-assistant.youtrack.cloud/issue/PCA-28) | FR01–04, FR05–08, FR10, FR12 (Must), NFR07 (Should) | Updated standalone mock interactions; confirmation/consent, separate simulated runs, history/recheck/delete, visible limitations. No persistence or real processing. Desktop/390px automated browser smoke passed on Kaisar’s Mac; full accessibility audit pending. |
| [PCA-30](https://paper-compliance-assistant.youtrack.cloud/issue/PCA-30) | NFR01 and NFR06 (Must), NFR05 (Should) | Proposed protocol, workload, dependencies and risks; benchmark not run. |

Prioritize Must FR02/NFR08 first, then FR05–07/11/NFR02, then consent/history and verification protocol; accessibility and cost measurement remain Should, not silently dropped. FR03/04 criteria-file ingestion and confirmation, FR08 persistent storage and FR12 actual deletion remain shared implementation tasks. FR09 JSON export is Should. Scope excludes OCR/scans, unsupported formatting guarantees, multi-user and automated publication decisions.

Standards: ISO/IEC/IEEE 29148:2018 (https://www.iso.org/standard/72089.html), requirements-engineering guidance, informs unique testable requirements, priorities, traceability and acceptance criteria. ISO/IEC/IEEE 42010:2022 (https://www.iso.org/standard/74393.html), architecture-description guidance, informs stakeholder concerns, context/use-case/component views, decision rationale and consistency. This is an applicability mapping based on the public standard descriptions, not formal certification or a full clause audit. National/local standards applicability is pending supervisor review.

## Justified architecture and design (10/30)

The team design keeps Vue as the client; Go is the only public API and owns consent, orchestration, storage (SQLite/local files), error handling, final validation; internal Python/FastAPI owns extraction, normalization and hybrid evaluation. OpenAI is a planned external provider authorized per run. One Python process with replaceable adapters avoids premature microservices, queues and vector databases. Local SQLite supports the single-user scope without an extra database container. Python must not access the DB. The shared editable diagrams are [context](../../../diagrams/01_context.svg), [use cases](../../../diagrams/02_use_cases.svg) and [components](../../../diagrams/03_components.svg). Refer to the shared architecture work/PR; do not count it as Kaisar's own diagram authoring.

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
    Go->>Python: POST /normalize
    Python-->>Go: Draft criteria
    User->>Vue: Confirm criteria and external consent
    Vue->>Go: Request analysis
    Go->>Python: POST /evaluate (confirmed criteria, blocks)
    opt Authorized semantic evaluation
        Python->>AI: Permitted content and criterion
        AI-->>Python: Structured finding or error
    end
    Python-->>Go: Findings or failure
    Go->>Go: Check schema, anchors and persist
    Go-->>Vue: Results or explicit error
```

### Two proposed individual decision records

**ADR-K01 — Parser adapter (provisional).** Concern: preserve reading order and page anchors in scientific PDFs; reject invalid input. Compare pypdf (simple and lightweight, synthetic column order failed), pdfplumber with a geometry heuristic (correct synthetic column order, weak on complex layouts), Docling (rich provenance/structure, larger dependencies, synthetic column order failed and headings merged), GROBID plus a DOCX parser (scientific TEI/coordinates, separate service; local CRF trial completed, selected TEI output retained incomplete tokens). Use pdfplumber as temporary PoC adapter; do not declare the final parser. Consequence: preserve stable block IDs and failure gate; benchmark on approved manuscripts and discuss integration before MTR. No OCR or table interpretation claims.

**ADR-K02 — Hybrid evaluation behind replaceable provider (proposed implementation detail).** Rules-only is reproducible and inexpensive but cannot answer semantic requirements. Whole-document LLM adds semantic coverage but is less controlled and may produce unsupported claims. Hybrid uses a verified formal rule and criterion-level semantic result behind a provider boundary with JSON/anchor checks, explicit uncertainty and failure. Use a scripted mock for PA2 until consent, key, budget and shared contract are agreed; no semantic-quality claim. Go still performs final checks, keeps persistence, and owns consent. Cost: more validation and careful handling of uncertain evidence; compare B0/B1/B2 in the planned benchmark.

### Executed technical evidence

- [PCA-24 draft PR #11](https://github.com/sajltaha/paper-compliance-assistant/pull/11), commit `3183503d058af8394f237b734509b0bdd5df68cf`, `ai/poc/extraction/`: 10/10 Python tests passed. Nine original synthetic fixtures, 3 readable (single-column two-page, interleaved columns, simple table), 6 invalid/unreadable/unsupported. pypdf 6.21.4 correct token order on single/table but not columns; pdfplumber 0.11.9 heuristic correct token order on all three, 6/5 anchored blocks on first two. Docling 2.159.1 on CPU local Linux: correct tokens for single/table; incorrect order on columns, 2 blocks each on first two; simple table not detected as structured. Common preflight rejected six, not a direct Docling/GROBID negative test. First Docling attempt failed dependency; resolved; timings include first model setup and are not benchmark. Initial GROBID loopback service was unavailable in the assisted environment; Kaisar subsequently ran GROBID 0.9.1-crf on his MacBook using Docker 29.10.2 (linux/amd64 emulation). Student local baseline reproduced 10/10 tests (0.067 s) and matching document SHA-256. Correct-order fixtures: pypdf 2/3, pdfplumber 3/3, Docling 2/3 (assisted Linux), selected GROBID TEI adapter 0/3 (student Mac); GROBID returned partial selected text for columns/single and no selected blocks for table. Common gate rejected the six negative cases before GROBID invocation. The adapter omits other TEI fields, so not a raw-parser completeness claim. Setup and single-run timing not comparable. See ADVANCED_COMPARISON.md, JSON logs and `kaisar-macos-reproduction.md` in PR #11, latest commit `3a7f8f02aefdba767df4341a413ffd59c9fae977`.
- [PCA-26 draft PR #12](https://github.com/sajltaha/paper-compliance-assistant/pull/12), commit `def79e3de9d29fe5bb14e591657588489e82d63b`, `ai/poc/hybrid/`: 17/17 tests, hand-authored synthetic input blocks, shared findings schema. Formal abstract threshold 8 words, found 9 -> fail with b2/page 1; semantic limitation mock pass b4/page 2. Verified completeness, single criterion results, engines, applicability, page, exact whitespace-normalized quotation, evidence, refusal/timeout/invalid output and consent. Kaisar independently reproduced 17/17 tests (0.002 s) and the example finding JSON on macOS. See `ai/poc/hybrid/kaisar-macos-reproduction.md` in PR #12, latest commit `2195ea20ffa091969123537ee848d7ac5a0bd515`. Neither an actual LLM inference nor end-to-end extraction integration; lexical validity is not semantic support.
- [PCA-28 draft PR #13](https://github.com/sajltaha/paper-compliance-assistant/pull/13), commit `95c157a007961d22bf579eabc49ac64c35758b41`, `prototype/index.html`, simulated-DOM smoke script passed before and after revision. Explicit per-run consent/cancel/reset, source metadata, history/reopen/recheck with independent run IDs, two-step demo removal and mobile/keyboard controls. All results are mocked and history in memory. The initially unsuccessful assisted browser setup was superseded by Kaisar's successful local Chrome automation (Node 22.17.0). Desktop and 390 px viewport assertions passed: consent/cancellation, separate run IDs, reopening without a rerun, source metadata, confirmed removal, no overflow in tested views, HTTP requests or page errors. Student screenshots show all four statuses, history and reopened results. Full accessibility and physical-device usability testing remain pending. See ux-review.md, ux-smoke-results.txt and `ux-macos-reproduction.md` on PR #13, latest commit `2e8fe78399e80ceb578fc2eb49dae9025d76a6a2`.

## Project plan, effort and risk (12/30)

[Evaluation protocol](evaluation-protocol.md) defines corpus, annotation, comparison baselines and metrics before experiments. There are no measured semantic accuracy results, external API costs or benchmark latency. [Planning and risk register](plan-and-risks.md) provides milestones, dependencies, responsibilities, remaining effort and financial risk response. Exact Moodle dates, supervisor advice and the common checkpoint remain pending.

## AI use log and review

ChatGPT assisted in interpreting the handoff, evaluating alternatives, creating and testing PoC code/fixtures, prototype changes, draft plans and report. Key prompts (19 December; summarized from actual instructions):
- "Изучи полностью прикреплённый файл PCA_Capstone_Handoff_Kaisar.md ... Начнём с задачи PCA-24 — Document Extraction PoC."
- "Создать отдельную ветку и draft PR от моего аккаунта stqnlee, PCA-24 перевести в «Разработка»."
- "pa2 надо сдавать ввиде ворд репорта в мудл ... начни выполнение этих моих 4 задач по очереди и говори что от меня требуется."
- User selected mock provider first; Docker initially absent, subsequently installed and ran GROBID locally; no supervisor feedback or Talgat contract confirmation yet.

Automated tests were executed in the assisted environment and reproduced independently by Kaisar on his macOS 15.7.3 ARM64 MacBook: extraction 10/10, hybrid 17/17, simulated DOM and actual Chrome desktop/390px checks passed. Local Docker GROBID diagnostic completed; raw output and screenshots were provided in the conversation. Student understanding, Talgat review and supervisor feedback remain required. GitHub review lists for PRs #11–14 were empty at the latest check. No LLM calls to evaluate manuscripts, no invented feedback, no completed full benchmark. The PRs are draft and require review, not merged; the old checkpoint tag is unchanged. PA2 tag is not created until jointly approved. This artifact is a review draft, not an attestation of completed human review or final Moodle submission.
