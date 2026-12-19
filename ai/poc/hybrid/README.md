# PCA-26 — Hybrid Evaluation PoC (19 December 2026)

Issue: https://paper-compliance-assistant.youtrack.cloud/issue/PCA-26. Scope: FR05, FR06, FR07, FR11, NFR02, NFR08.

This independent offline PoC demonstrates deterministic and mock semantic paths using original synthetic blocks and two illustrative confirmed criteria. The sample blocks are hand-authored to match the proposed extraction interface, not an output of the production PDF service. The current shared findings schema is loaded from `docs/ai_contract.schema.json` (main blob 31d3f2470ec94bf28475db4273733ca08574589b). The PoC envelope and input are provisional pending PCA-25. It does not implement HTTP, database persistence, provider API calls, or a real LLM inference. No key or provider budget is required.

## Run

```bash
cd ai/poc/hybrid
python3 -m venv .venv
source .venv/bin/activate
python -m pip install -r requirements.txt
python -m unittest -v
python hybrid.py
```

## Design

The formal rule counts words in the verified complete abstract; the threshold is supplied as a confirmed criterion (8 for this synthetic fixture), not a universal conference requirement. Without verified boundaries, it abstains instead of guessing. A semantic provider callable supplies a criterion-level finding; the default is an explicitly scripted mock, not a classifier. The proposed semantic prompt is versioned in hybrid.py and is not executed by a real model.

The validator first checks the shared JSON schema. It also checks one ordered finding per confirmed criterion, matching engine and applicability, nonempty evidence for pass/fail, existing block IDs, page equality and whitespace-normalized quoted substrings. These checks establish lexical grounding, not whether a quote semantically supports a conclusion. Excluded criteria use not_applicable. Unclear evidence yields insufficient_evidence. Timeout, provider refusal, bad output and failed extraction return failed status with result=null; a transient timeout is marked retryable. No retry loop is implemented.

## Observed result

| Criterion | Engine | Status | Evidence |
|---|---|---|---|
| Abstract <=8 words | rule | fail (9 words) | b2, page 1 |
| Specific limitation stated | llm (scripted mock) | pass (mock response) | b4, page 2 |

17/17 local Python unittest tests passed. They cover pass/fail, uncertainty, exclusion, invalid request, failed extraction, consent, mock timeout/refusal, invalid schema, wrong criterion ID, invalid block, page and quotation, and decisive finding without evidence. See `test-results.txt` and `sample-result.json`. No semantic model quality, token usage, cost or provider reliability has been measured. An actual provider test later requires user consent for synthetic/approved input, server-side API key, approved budget, model ID, and validation against the shared schema. Do not paste secrets in Git or report.

## Integration decision pending

Discuss with Talgat (PCA-25): accepted block/criterion types, extraction completeness flags, operational metadata vs findings-only schema, provider consent, timeout/refusal error mapping and Go-side final validation. Production endpoints are MTR/PA3 tasks.

AI use: ChatGPT drafted code and tests in response to the user's request to complete the four PA2 tasks sequentially; the user selected mock-provider first (19 December). The tests were actually executed. Student must reproduce, inspect and be able to explain the code; no supervisor feedback or review is claimed.
