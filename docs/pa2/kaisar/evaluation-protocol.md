# PCA-30 — Evaluation protocol proposal (20 December 2026)

Status: draft for team/supervisor review, not a completed benchmark. Aligned with [shared evaluation plan](../../09_evaluation.md) and NFR06. Freeze the corpus manifest, criteria, rubric, splits, gold labels, evaluation script, configurations and comparison protocol in a reviewed commit before held-out runs. Changes after freeze must be disclosed and assessed on a new held-out split, not silently tuned.

## Questions and experimental design

- RQ1: Does hybrid evaluation identify criterion violations better than rules alone? RQ2: Does criterion-level grounding improve supported explanations over a whole-document prompt? RQ3: What are the latency, cost and stability trade-offs?
- B0: deterministic supported rules only; semantic criteria abstain. B1: same confirmed criteria and available model, whole-document prompt without staged evidence validation. B2: rules for measurable properties, criterion-level semantic prompts over source blocks, structured results and anchor checks. Keep model, available input and fixed limits comparable; report truncation, refusal and failure explicitly. No model has been selected/tested with paid requests yet.
- 8 unique development and at least 20 unique held-out English text-based scientific manuscripts, each with 8–12 source-derived criteria. Use permissively licensed papers or consented drafts; record DOI/source, license/permission, content hash, base-document group, split, guideline source/version/capture date. No private content or secrets in Git; keep a manifest with non-sensitive identifiers. Controlled synthetic violations stay in the same base-document group and are reported separately. The nine original synthetic extraction fixtures plus the new empty-password encryption regression fixture and synthetic hybrid example are unit/PoC evidence, not eligible held-out papers.
- Two annotators independently label applicability, gold pass/fail/insufficient evidence and supporting text for each criterion; record disagreements and adjudication before the test runs. Seek a qualified reviewer for semantic criteria. Unsupported layout claims and unclear rubric conditions are not guessed. Preserve the gold labels independently from prompt tuning.
- Same input, confirmed criteria and document versions for B0/B1/B2; evaluate common subsets and eligible criterion types separately. Three repetitions on preselected representative documents/configuration. Record hardware, environment, parser, model/version, prompt/schema version, temperature/limits, hash, timestamps, stage latency, tokens, errors, retries and prices. Separately report cold setup vs warm runs, and failure counts. Go may retry a transient retryable error at most once; never retry permanent errors, refusals or unchanged invalid output automatically.

## Metrics (proposed targets, not results)

| Metric | Calculation / condition | Target or reporting rule |
|---|---|---|
| Violation precision, recall, conditional macro-F1 | Fail is positive; per-type precision=TP/(TP+FP), recall=TP/(TP+FN), F1=2TP/(2TP+FP+FN); average predeclared types with gold positives on answered gold-assessable cases. A gold-positive type with no predicted positives has F1=0; types without gold positives reported separately. | Macro-F1 >= 0.80 hypothesis; counts, confusion matrix, per-type values and number of included types. |
| Coverage and end-to-end recall | Answered pass/fail / all gold-assessable applicable criteria; report insufficient_evidence and abstained positives/negatives; E2E recall treats abstention on gold violation as missed. | Always accompany conditional F1; not_applicable and gold-not-assessable separately. |
| Grounding | Lexically valid anchors/quotes divided by citations checked; independently human-supported explanations / explanations with evidence. Report evidence-less findings. | Supported explanations >= 0.90 hypothesis. Valid quoting alone is not semantic support. |
| Latency and cost | p50/p95 end-to-end and per stage; token usage; estimated cost=(input tokens × input rate + output tokens × output rate)/1,000,000, rates in currency per million tokens, including separate cached/retry charges if applicable. | p95 <=120s for <=10 text-PDF pages and <=10 criteria is hypothesis; no price/model/budget approved. Mock has no paid provider requests. |
| Stability | Compare status agreement over 3 repetitions on fixed inputs/settings; report divergence and evidence changes. | Report; no determinism guarantee. |
| Usability | Actual participants locate evidence and select a next revision; record completion, time, ratings, comments and consent. | Exploratory pilot only; no population claim. |

Report paired results by base-document group, not independent criteria; resample base-document groups if appropriate. Categorize failures into extraction, criterion interpretation, evidence selection, rules, model judgment, schema/integration and interface. The first external pilot requires approved key, spending limit, rights-cleared content, operation-specific consent for each external normalization or evaluation and frozen settings; stop at the budget limit. Do not alter NFR06 or claim >=20 papers evaluated. If the complete experiment cannot fit Capstone, ask the supervisor to explicitly approve a revised milestone while retaining the diploma goal.

## Pre-run checklist
1. Confirm parser/contract with Talgat; locally reproduce synthetic tests and add real paper diagnostics.
2. Collect and document corpus rights and guideline versions. Confirm annotators and adjudication.
3. Commit evaluation manifest/rubric and scripts; freeze labels and metric rules before tuning.
4. Select/configure model, estimate cost and obtain explicit limit. Use server environment key; never commit it. Obtain separate scoped consent before each external normalization or evaluation call, bound to the provider/model, operation and exact input hash. Local-only and mock operations send nothing.
5. Run paired baselines, record raw non-private outputs and errors, review evidence with humans; analyze and report without changing definitions.
