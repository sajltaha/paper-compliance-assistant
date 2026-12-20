# Capstone MVP project plan and risk register

**PCA-29 | Planning baseline for PA2.** This plan is for the Capstone MVP, not the full diploma scope. The [YouTrack board](https://paper-compliance-assistant.youtrack.cloud/agiles/204-1/current) remains the source of task status. Hours below are planning estimates, not actual time or YouTrack fields. Review them with both students after each checkpoint. The original first-checkpoint evidence remains in [prob-period-1](https://github.com/sajltaha/paper-compliance-assistant/tree/prob-period-1).

## Milestones and exit criteria

| Course week | Milestone | Evidence required before closure |
|---|---|---|
| 4 | PA2: design and plan | Prioritized SRS, acceptance tests, architecture/ADRs, contract, offline PoCs, UX review, evaluation protocol, plan/risks and individual reports. Review and reconcile PRs. |
| 5 | MTR: core prototype | Local Vue/Go/Python flow: upload a supported PDF/DOCX, extract blocks, run initial checks with fixture or approved provider, show results/errors; demonstrate own component and report plan vs actual. |
| 6 | PA3: integrated implementation | Source ingestion (pasted or attached requirements), editable confirmed criteria, consent before any external call, rules and semantic evaluation, validated result UI, documented CI and reviewed tagged release. |
| 7 | PA4 preparation | History/deletion and integration tests; security checks, corpus freeze and pilot evaluation; record bugs and risk changes. |
| 8 | PA4: testing and evaluation | Requirement-to-test evidence, restart/recheck/delete and clean integration checks, baseline comparison and measured limitations/cost/latency. |
| 9 | ETR preparation | Reproducible Compose setup, clean-environment check, technical report draft and demo rehearsal. |
| 10 | ETR: complete project readiness | Complete Must workflow, reproducible deployment, evaluation evidence, documentation, individual contribution statements and review. |
| Final exam | Project demonstration and individual oral defense | Demonstrate the shared MVP and independently explain own implementation, decisions, tests, limitations and contribution. |

Source: Capstone syllabus, independent-study schedule and assessment criteria (weeks 4–10). Talgat's PA2 LMS due date is 27 December 2026, 23:59. Follow each instructor's Moodle deadlines; later calendar dates are not assumed.

Must scope: one local user; one English text-based PDF/DOCX paper; source text or attached requirements; confirmed criteria; rule/LLM findings with source evidence and uncertainty; history/recheck/deletion. The front end calls only Go; Python/FastAPI is internal; SQLite and document files are local. No auth, multi-user service, OCR, universal formatting compliance or PDF export. JSON export FR09 is Should, added only after Must work. See [PCA-23 SRS](https://github.com/sajltaha/paper-compliance-assistant/pull/15).

## Optional extensions after the core MVP

The mandatory Capstone scope remains single-user and local. The following ideas are future enhancements, not new Must/Should requirements, assigned tasks or committed deadlines. Revisit them only after the core workflow is working and tested and the team has spare capacity.

- **Accounts and multi-user mode:** add registration, authentication, per-user document/history ownership and isolation. Reassess database and deployment choices only when the need for concurrent users is demonstrated.
- **Journal and conference requirements catalogue / venue matching:** suggested by Talgat's Capstone instructor during his defense, as reported by Talgat. Explore reusable, versioned requirement profiles for relevant Kazakhstan journals and conferences (e.g., AITU venues, subject to verified official requirements). A user could select a profile instead of entering criteria manually, or compare a manuscript against several eligible profiles to identify better-fitting venues. Preserve source URLs, edition/track, effective dates and criteria provenance; distinguish mandatory failures, unsupported checks and thematic fit. An eventual ranking is a decision aid, not a prediction or guarantee of acceptance. Validate the scoring and catalogue maintenance approach before implementation.

No YouTrack cards, effort estimates or changes to the agreed MVP baseline are introduced by these ideas.

## Remaining work and effort

Estimates include implementation, initial tests and review. Talgat owns Vue, Go API, storage, consent, result validation and integration. Kaisar owns document processing, FastAPI, rule/LLM evaluation and its verification. Each prepares their individual submission. The dependency column is a planning gate (not a new YouTrack formal link); interface fixtures support concurrent development.

| Stage | Task | Owner | Inputs / dependency | Estimate (h) |
|---|---|---|---|---:|
| PA2 W4 | PCA-23/25/27/29: review SRS and architecture, Go PoC, plan/report; reconcile PRs | Talgat | PCA-23 → 25 → 27; 23/25/27 → 29 | 6 |
| PA2 W4 | PCA-24/26/28/30: review PoCs, UX, evaluation/report | Kaisar | 24/25 → 26; 23 → 28; 24/26/28 → 30 | 8 |
| MTR W5 | PCA-31 Initialize frontend and backend | Talgat | PCA-25 | 5 |
| MTR W5 | PCA-32 Initialize FastAPI | Kaisar | PCA-25 | 5 |
| MTR W5 | PCA-33 Document upload and storage | Talgat | PCA-31, upload contract | 8 |
| MTR W5 | PCA-34 PDF extraction | Kaisar | PCA-24/32 | 8 |
| MTR W5 | PCA-35 DOCX extraction | Kaisar | PCA-32/34 contract | 6 |
| MTR W5 | PCA-36 Initial rule and AI evaluation | Kaisar | PCA-26/32/34; provider approval if real | 7 |
| MTR W5 | PCA-37 Go and Python integration | Talgat | PCA-27/32/33/34/35/36; mock first | 8 |
| MTR W5 | PCA-38 Basic analysis interface | Talgat | PCA-28/31; PCA-37 for live demo | 7 |
| PA3 W6 | PCA-39 Criteria editor and user consent | Talgat | PCA-38; PCA-40 contract; support attached source | 9 |
| PA3 W6 | PCA-40 Criteria normalization | Kaisar | PCA-32, source schema, consent for external calls | 8 |
| PA3 W6 | PCA-41 Rule-based evaluation engine | Kaisar | PCA-34/35/40 | 8 |
| PA3 W6 | PCA-42 AI evaluation and evidence generation | Kaisar | PCA-36/40/41; approved provider/budget | 10 |
| PA3 W6 | PCA-43 Analysis API and result validation | Talgat | PCA-37/39/40/41/42; fixture first | 9 |
| PA3 W6 | PCA-44 Analysis results interface | Talgat | PCA-38/43; fixture first | 6 |
| PA4 W7–8 | PCA-45 Analysis history, recheck and deletion | Talgat | PCA-33/43/44 | 9 |
| PA4 W7–8 | PCA-46 Document and evidence reliability tests | Kaisar | PCA-34/35/42/43 | 10 |
| PA4 W7–8 | PCA-47 Integration testing and Docker Compose | Talgat | PCA-37/43/44/45 | 11 |
| PA4 W7–8 | PCA-48 Evaluation benchmark and performance | Kaisar | PCA-30/46; frozen labels; operational integration | 12 |
| ETR W9–10 | PCA-49 Final MVP review, documentation and defense | Talgat | PCA-45/47/48 | 8 |
| ETR W9–10 | PCA-50 Final AI evaluation, documentation and defense | Kaisar | PCA-48/49 coordinated readiness | 8 |
| | **Remaining total** | **Talgat / Kaisar** | Proposed estimates as of PA2 | **86 / 90** |

Kaisar's estimate (90 h) is taken from his [draft plan in PR #14](https://github.com/sajltaha/paper-compliance-assistant/pull/14), not a new commitment. Talgat's 86 h is a proposed estimate; total 176 person-hours. The concentrated W5/W6 allocations (Talgat 28/24 h; Kaisar 26/26 h) are a capacity risk, not a guarantee. Start independent work early where possible; verify weekly availability and escalate the required scope/timing if needed. Do not silently move Must requirements out of the MVP. The estimate does not represent the full 150-hour course, earlier work or a separate final-defense timesheet.

**Integration gates.** PA2 integration review and merging are complete: PRs #11–18 were merged into main after contract reconciliation. Actual Go/Python service integration remains an MTR gate. Talgat can implement Vue/Go using mock JSON while Kaisar develops FastAPI and parser/evaluation independently. Both need the agreed contract for real integration; neither must wait to begin. Confirm actual service tests before declaring MTR integrated. Freeze labels/corpus before held-out benchmarks; verify actual results before PA4. Only tag the shared accepted checkpoint when both approve it.

## Risk register

L/M/H probability and impact are initial qualitative judgments, not measured frequencies. Costs are estimated extra effort if a risk materializes, not actual or additive costs. Owners coordinate response; review open/residual risk at each milestone. R01–R09 align with Kaisar's draft register; R10–R12 extend application and schedule risks.

| ID | Risk / trigger | P | Impact | Cost estimate | Owner | Response |
|---|---|---|---|---|---|---|
| R01 | Incorrect reading order or missing blocks | H | H | 8–16 h | Kaisar | Compare parser outputs, validate anchors, reject unreadable input. |
| R02 | Semantic errors, unsupported evidence or document prompt injection | H | H | 12–20 h | Kaisar + Talgat | Separate instructions from data, no document-driven tools, validate schema/quotes and test semantic support with human labels. |
| R03 | OCR or layout treated as verified | M | H | 4–8 h | Kaisar | Explicit unsupported status; no font/margin/anonymity guarantee. |
| R04 | API charges, quota or timeout/refusal | M | H | 6–10 h + variable fees | Kaisar + Talgat | Approve a monetary cap and token limits before calls; estimate tokens × provider rates; record failures, tokens and spend; stop at cap; offline mock if not authorized. No approved budget or paid usage yet. |
| R05 | Manuscript or secret exposure | M | H | 8–16 h + unquantified incident impact | Talgat + Kaisar | Local files, server keys, no private content in Git, explicit consent per external operation, deletion and security tests. |
| R06 | Payload/error contract mismatch | M | H | 6–12 h | Both | Review shared v1 contract, test fixtures and both services; reconcile anchors, consent, errors and criterion coverage. |
| R07 | Insufficient licensed papers / inconsistent gold labels | H | H | 12–24 h | Kaisar | Start rights-cleared corpus, independent annotation/adjudication; freeze splits; ask supervisor if NFR06 timing cannot fit. |
| R08 | Confusing consent/history or narrow layout | M | M | 4–8 h | Talgat + Kaisar | Human pilot, desktop/mobile/keyboard checks; address defects. |
| R09 | Parser/model setup unavailable or too heavy | M | M | 3–8 h | Kaisar | Keep light baseline and replaceable adapter; document failures; benchmark before selection. |
| R10 | W5/W6 capacity or integration delays | H | H | 8–16 h | Both | Review weekly capacity, parallelize on fixtures, defer Should only; escalate milestone change early. |
| R11 | SQLite/file inconsistency or incomplete deletion | M | H | 6–12 h | Talgat | Test restart, transactional metadata, explicit failure and cleanup, generated paths, deletion of linked runs/files. |
| R12 | Evidence or submission links become inconsistent | M | M | 2–4 h | Talgat | Review PRs and traceability, verify links at accepted commit, agree immutable checkpoint and reports. |

## Feedback, evaluation and review

The first diploma checkpoint panel noted a strong analytical basis and documentation, but extraction, criterion evaluation, AI integration and persistence still needed implementation. It requested methodology validation and consistent documentation/submission links. The PA2 response is the SRS/traceability update (#15), design/contract (#16), offline integration PoC (#17) and Kaisar's extraction, hybrid, UX and benchmark proposals (#11–14); the integrated implementation and real evaluation remain open. Talgat reported the Capstone instructor's venue-catalogue suggestion; see Optional extensions above. No new diploma supervisor approval is recorded. Post-PA2 decision: the team will research applicable Kazakhstan standards and AITU diploma rules independently (see below and the [architecture applicability review](07_architecture.md#kazakhstan-applicability-post-pa2-review)). Proceed with the existing benchmark protocol without waiting for supervisor approval; present actual results, methodology and limitations to the supervisor afterwards and extend or revise the evaluation if needed. Preserve NFR06 (8 development + at least 20 held-out rights-cleared manuscripts, 8–12 criteria each), independent annotation/adjudication and freeze before held-out runs. The team intends to keep the existing single-user MVP and course milestones, and plans to fund OpenAI API usage for the hybrid method; model, budget cap and actual paid calls remain unconfirmed. Record actual feedback and revisions when received. The [evaluation protocol PR #14](https://github.com/sajltaha/paper-compliance-assistant/pull/14) proposes rules-only, whole-document LLM and hybrid baselines; macro-F1 with coverage, evidence support, latency, tokens/cost and stability. No actual external benchmark has been performed.

| Personal PA2 evidence (Talgat) | Status at baseline |
|---|---|
| [PCA-23 / PR #15](https://github.com/sajltaha/paper-compliance-assistant/pull/15) | SRS 20 unique requirements and 20 planned tests: consistency checked; no full application tests. |
| [PCA-25 / PR #16](https://github.com/sajltaha/paper-compliance-assistant/pull/16) | Six SVG views, four ADRs, API contract and fixtures; positive schema and invalid-anchor fixture checked. |
| [PCA-27 / PR #17](https://github.com/sajltaha/paper-compliance-assistant/pull/17) | Offline Go HTTP adapter; [backend CI](https://github.com/sajltaha/paper-compliance-assistant/actions/runs/50604709332) passed format and Go tests. No real provider, persistence or production deployment. |
| PCA-29 | This plan/risk register plus separate individual report; merged as PR #18. |

PRs #11–18 are merged into main. Kaisar's own local reproduction is described in his evidence; his work is referenced as shared, not Talgat's individual implementation. The PA2 checkpoint is archived in [pa2](https://github.com/sajltaha/paper-compliance-assistant/releases/tag/pa2). Subsequent planning research is recorded on main without moving the tag.


## AITU diploma submission readiness (post-PA2 review)

Sources: the publicly indexed AITU [bachelor diploma methodological instructions (ДП-AITU-19)](https://moodle.astanait.edu.kz/pluginfile.php/24480/block_html/content/%D0%9C%D0%B5%D1%82%D0%BE%D0%B4%D0%B8%D1%87%D0%B5%D1%81%D0%BA%D0%B8%D0%B5%20%D1%83%D0%BA%D0%B0%D0%B7%D0%B0%D0%BD%D0%B8%D1%8F%20%D0%BA%20%D0%B2%D1%8B%D0%BF%D0%BE%D0%BB%D0%BD%D0%B5%D0%BD%D0%B8%D1%8E%20%D0%B4%D0%B8%D0%BF%D0%BB%D0%BE%D0%BC%D0%BD%D1%8B%D1%85%20%D1%80%D0%B0%D0%B1%D0%BE%D1%82%20%D0%B8%20%D0%B4%D0%B8%D0%BF%D0%BB%D0%BE%D0%BC%D0%BD%D1%8B%D1%85%20%D0%BF%D1%80%D0%BE%D0%B5%D0%BA%D1%82%D0%BE%D0%B2%20%D0%A2%D0%9E%D0%9E%20%C2%ABAstana%20IT%20University%C2%BB.pdf), especially sections 4–6, and the [academic policy (ДП-AITU-01)](https://astanait.edu.kz/wp-content/uploads/2023/04/%D0%90%D0%BA%D0%B0%D0%B4%D0%B5%D0%BC%D0%B8%D1%87%D0%B5%D1%81%D0%BA%D0%B0%D1%8F-%D0%BF%D0%BE%D0%BB%D0%B8%D1%82%D0%B8%D0%BA%D0%B0.pdf). These are publicly available editions, not a confirmed 2026/27 cohort-specific handbook. Reconcile with the latest Moodle instructions, approved template and defense/submission checklist when available.

| AITU guidance | Evidence/action in the existing plan |
| --- | --- |
| Context, related solutions, technical assignment and justification of tools | Preserve the first checkpoint and PA1; use SRS, architecture and ADRs from PA2. Incorporate Kazakhstan standards references from docs/07_architecture.md. |
| Engineering model, implementation, test methods, quality criteria, results and interpretation | Implement and integrate at MTR/PA3; retain test evidence and actual B0/B1/B2 benchmark at PA4; distinguish measured results from targets and mock outcomes. |
| Diploma text and appendices | Assemble theoretical and practical sections, actual conclusions, references, code/test evidence where appropriate, and individual contributions at ETR/final diploma stage. |
| Formatting/submission (public instructions, paragraphs 42–48) | The published edition specifies an approved LaTeX template, editable/vector figures in a separate folder, compilable source and PDF, supervisor review and Moodle submission; confirm the current template/format before assembling the final diploma. Preserve current editable SVGs and convert to a supported vector format if needed. |
| Academic integrity | Verify sources, code and results; acknowledge AI assistance according to the current institutional/course rules and retain authentic contribution evidence. The public instructions require plagiarism review; the latest permitted AI-use policy for the cohort remains to be checked. |

No changes to the mandatory MVP or existing YouTrack task assignments are made by this review. Before any live external real-data processing, complete the legal/privacy safeguards described in [architecture](07_architecture.md#legal-and-privacy-design-considerations); development with mock and authorized synthetic inputs can proceed now. The full research experiment remains scheduled for PCA-48 after implementation and data/label preparation, not an already completed PA2 result.

## AI use record

At Talgat Sailaubekov's explicit request, ChatGPT helped analyze the assignment, draft/edit SRS and traceability, architecture/ADRs/API contract and fixtures, create Go PoC code and tests, check CI, and produce this plan and individual report. It also assisted review of the teammate's PRs. Key instructions (translated/summarized from the actual conversation):

- Keep Capstone MVP single-user with SQLite and a monorepo; create concise, independently assigned tasks and do not enter time estimates in YouTrack.
- Review the repository and YouTrack; work through PCA-23, PCA-25 and PCA-27 in order, preserving the agreed scope and teammate boundary.
- Check Kaisar's PA2 work, leave concrete PR feedback and identify blocking dependencies.
- Complete PCA-29 with project plan, effort estimate, risk register and individual PA2 report.

Generated artifacts are subject to student review. GitHub CI was actually executed for the Go PoC; no local reproduction by Talgat or supervisor acceptance is asserted. The student must inspect and reproduce the work and be able to defend decisions, code and limitations before assessment.
