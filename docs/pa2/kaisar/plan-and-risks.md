# PA2 — individual implementation plan and risks (draft)

Estimates are future planning hours, not actual timesheets. Course checkpoints are weeks 4 (PA2), 5 (MTR), 6 (PA3), 8 (PA4), 10 (ETR); Kaisar must check Moodle for exact deadlines. This covers only the remaining AI/document-processing/UX-support work, not the whole 150-hour course or Talgat's work. Do not add these estimates/dates to YouTrack cards. Review estimates after integration and supervisor feedback.

| Milestone | Issue / deliverable | Owner | Dependencies | Estimated hours |
|---|---|---|---|---:|
| PA2 W4 | PCA-24/26/28/30: reproduce and review PoCs, finalize evidence, supervisor feedback and tag | Kaisar | PCA-23/SRS, PCA-25/contract, Talgat review | 8 |
| MTR W5 | PCA-32 FastAPI skeleton | Kaisar | PCA-25 | 5 |
| MTR W5 | PCA-34 supported PDF conversion | Kaisar | PCA-24/32 | 8 |
| MTR W5 | PCA-35 DOCX conversion with paragraph/table anchors | Kaisar | PCA-32/34 contract | 6 |
| MTR W5 | PCA-36 initial rule and semantic evaluation | Kaisar | PCA-26/32/34; mock first; consent/key only for external | 7 |
| PA3 W6 | PCA-40 criteria normalization | Kaisar | PCA-32, confirmed source schema; PCA-39 for external consent | 8 |
| PA3 W6 | PCA-41 rule engine | Kaisar | PCA-34/35/40 | 8 |
| PA3 W6 | PCA-42 AI evaluation and evidence generation | Kaisar | PCA-36/40/41, approved budget; Talgat integration | 10 |
| PA4 W8 | PCA-46 extraction/evidence reliability tests | Kaisar | PCA-34/35/42/43, integrated system | 10 |
| PA4 W8 | PCA-48 benchmark/performance | Kaisar | PCA-30/46, operational integration, frozen labels, approved providers | 12 |
| ETR W10 | PCA-50 evaluation documentation/defense | Kaisar | PCA-48/49, team acceptance | 8 |
| | Total remaining estimate | | | 90 |

Talgat owns Vue/Go, SQLite and local file storage, public API, orchestration, final validation, integration/Compose and shared SRS/architecture work. Kaisar owns internal Python/FastAPI, document extraction, normalization, evaluation, evidence and AI verification; UX review is support. The schedule is a proposal; benchmark annotation effort/budget could require revision with supervisor approval. The revised [team plan](https://github.com/sajltaha/paper-compliance-assistant/pull/18) matches these estimates: Kaisar 90 h and Talgat 86 h (176 h total; W5 26/28 h, W6 26/24 h). Shared risks R10 capacity (H/H, 8–16h, both), R11 persistence/deletion (M/H, 6–12h, Talgat), R12 broken submission/evidence links (M/M, 2–4h, Talgat) are maintained in the team register, not duplicate estimates. Key dependency: integrate only after stable payload/error contracts; use mocks so neither participant must wait to implement independent components.

## Risk register

Probability and impact are qualitative initial judgments (L/M/H), not observed frequencies. Cost is estimated extra effort and/or financial exposure, not incurred cost. Review each at milestone, assign residual risk and evidence. No paid model calls or budget approved; therefore monetary costs remain uncommitted.

| ID | Risk and trigger | P | Impact | Cost estimate | Owner | Response |
|---|---|---|---|---|---|---|
| R01 | Wrong PDF reading order or missing sections (complex layouts) | H | H | 8–16h | Kaisar | Compare candidate outputs, inspect anchors, quality gate; abstain or fail rather than guess. |
| R02 | Invalid semantic judgment/unsupported evidence or document prompt injection | H | H | 12–20h | Kaisar + Talgat | Isolate instructions; validate schema/quotes; human evidence checks; adversarial tests; no tools from documents. |
| R03 | Unsupported OCR/layout requirements mistaken for checks | M | H | 4–8h | Kaisar | Scope text-based only; visibly mark unsupported; no certified fonts, margins or anonymity. |
| R04 | API costs exceed plan, quota, timeout/refusal | M | H | 6–10h plus variable provider fees | Kaisar + Talgat | Obtain approved cap before any calls, preflight token limits, at most one Go retry for a transient retryable error; no unchanged invalid-output retry, record failed runs/cost; no payment without approval. |
| R05 | Private manuscripts or keys leaked | M | H | 8–16h + unquantified incident impact | Talgat + Kaisar | Local storage, server-side secret, explicit operation-specific consent before each external normalization/evaluation, approved content, deletion, excludes and tests. |
| R06 | Contract mismatch blocks integration | M | H | 6–12h | Both | Review PCA-25, agree block IDs/anchors, applicability/error shape, schema version; contract tests. |
| R07 | Insufficient rights-cleared papers or inconsistent labels | H | H | 12–24h | Kaisar | Start corpus/permissions early; two independent labels, adjudicate, freeze; escalate NFR06 timing to supervisor. |
| R08 | UX confusion on consent/history or narrow screens | M | M | 4–8h | Talgat + Kaisar | Actual desktop/mobile and keyboard checks; human pilot; fix before claiming accessibility. |
| R09 | Local GROBID/model setup unavailable or heavy | M | M | 3–8h | Kaisar | Local Docker only if required; record failed setup; use small baseline meanwhile, compare real articles before selecting. |

## Feedback and closure gates

20 December: supervisor PA2 feedback is still unconfirmed. Talgat reviewed PRs #11–14 and provided actionable feedback; fixes and updated evidence are recorded in the PRs. #15–18 remain unmerged and require shared approval, including the contract and Go/Python integration boundary. No fictional comments or review outcomes. Ask supervisor: local single-user scope and unsupported OCR/layout, applicable Kazakhstan/domestic institutional/national standards (if any) in addition to ISO/IEC/IEEE 29148:2018 and 42010:2022, evaluation corpus/target and milestone if full NFR06 cannot fit, and acceptance of initial offline mock. Record actual dated feedback, correction/commit and outcome here when received. Ask Talgat to review extraction contract, shared result schema/consent/error mapping, UX and shared artifact links. YouTrack shows Kaisar’s four issues in Develop and Talgat’s four in Review as of 20 December; no hours or statuses changed here. Reproduce updated tests, secure peer re-review, confirm exact Kaisar Moodle deadline, and only jointly merge approved work and create the immutable pa2 tag at the agreed checkpoint.
