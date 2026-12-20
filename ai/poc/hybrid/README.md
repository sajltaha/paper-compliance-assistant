# PCA-26 — Hybrid Evaluation PoC (19 December 2026)

Issue: https://paper-compliance-assistant.youtrack.cloud/issue/PCA-26. Scope: FR05, FR06, FR07, FR11, NFR02, NFR08.

This independent offline PoC demonstrates deterministic and mock semantic paths using original synthetic blocks and two illustrative confirmed criteria. The sample blocks are hand-authored to match the proposed extraction interface, not an output of the production PDF service. The current shared findings schema is loaded from `docs/ai_contract.schema.json` (main blob 31d3f2470ec94bf28475db4273733ca08574589b). The 20 December revision uses the proposed PCA-25 v1 request and response shapes in offline local/mock mode; team approval is pending. It does not implement HTTP, database persistence, provider API calls, or a real LLM inference. No key or provider budget is required.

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

The validator first checks the shared JSON schema. It also checks one ordered finding per confirmed criterion, matching engine and applicability, nonempty evidence for pass/fail, existing block IDs, page equality and whitespace-normalized quoted substrings. These checks establish lexical grounding, not whether a quote semantically supports a conclusion. Excluded criteria use not_applicable. Unclear evidence yields insufficient_evidence. Timeout, provider refusal, bad output and failed extraction return the typed error-only JSON body, with no findings; a transient timeout is marked retryable. expected_http_status documents the v1 mapping (not an HTTP handler). Go will own bounded retry; no retry loop is implemented.

## Observed result

| Criterion | Engine | Status | Evidence |
|---|---|---|---|
| Abstract <=8 words | rule | fail (9 words) | b2, page 1 |
| Specific limitation stated | llm (scripted mock) | pass (mock response) | b4, page 2 |

The original 17/17 tests passed on Linux and Kaisar’s MacBook. On 20 December the expanded 32/32 suite passed in assisted Linux; the updated suite has not yet been reproduced on the Mac. They cover pass/fail, uncertainty, exclusion, invalid request, failed extraction, consent, mock timeout/refusal, invalid schema, wrong criterion ID, invalid block, page and quotation, and decisive finding without evidence. See `test-results.txt` and `sample-result.json`. No semantic model quality, token usage, cost or provider reliability has been measured. An actual provider test later requires user consent for synthetic/approved input, server-side API key, approved budget, model ID, and validation against the shared schema. Do not paste secrets in Git or report.

## Review follow-up and v1 integration boundary

Compared with the exact [PCA-25 fixtures](https://github.com/sajltaha/paper-compliance-assistant/blob/cf48ca77a9db1093974be0be3bcac9914ac467bd/docs/contract_fixtures.json) and Go adapter in [PCA-27](https://github.com/sajltaha/paper-compliance-assistant/pull/17). Blank/whitespace-only run, document, criterion-set, block and criterion IDs and blank wording are rejected before any synthetic provider dispatch. Validate required block/criterion fields, source_ref shape, threshold, modality, applicability, priority, version, hash and quality.abstract_complete. Go checks source_ref against the stored requirement source; the Python evaluator has manuscript blocks only. Evidence retains block_id, quote and nullable page; Unicode White_Space normalization matches Go strings.Fields. The findings schema is unchanged.

The example sample.json mirrors PCA-25's synthetic evaluate request in mock mode. Local mode returns insufficient_evidence for applicable semantic checks without calling even the mock. Mock is isolated scripted test data only. External requests with absent/mismatched grants return CONSENT_INVALID (403); even matching grants cannot enable a real provider in this PoC, and return PROVIDER_FAILURE (502, non-retryable). This is not production authorization; Go-generated server consent challenge and immutable input binding must be implemented and tested for normalize and evaluate. Local normalization can run without external processing; external normalization requires its own consent first. No generic consent boolean is accepted.

Exact body and design HTTP mapping were checked offline against the pinned shared fixtures evaluate, mock_evaluate, external_without_consent; the provider_timeout error was reproduced by a mock stub only (504). These are JSON compatibility checks, not a live Python–Go HTTP integration test. Invalid output and refusal map to 502 INVALID_RESULT/PROVIDER_REFUSED (non-retryable). The full Go validation, bounded retry, source ingestion, HTTP endpoints and real provider remain MTR/PA3 work. See the appended test-results.txt for the current run. Final v1 approval and updated Mac reproduction are pending.

AI use: ChatGPT drafted code and tests in response to the user's request to complete the four PA2 tasks sequentially; the user selected mock-provider first (19 December). The tests were actually executed. Student must reproduce, inspect and be able to explain the code; no supervisor feedback is claimed. Talgat’s 20 December review was addressed with regression tests and a proposed v1 offline adaptation; re-review is pending.
