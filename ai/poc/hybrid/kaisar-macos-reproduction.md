# PCA-26 — Kaisar's macOS reproduction

Kaisar checked out PR #12 at commit `def79e3de9d29fe5bb14e591657588489e82d63b` in a separate review clone on his Apple Silicon MacBook (macOS 15.7.3; Python 3.12.16). The following evidence records the student-supplied terminal output.

```sh
cd ai/poc/hybrid
python3.12 -m venv .venv
source .venv/bin/activate
python -m pip install -r requirements.txt
python -m unittest -v
python hybrid.py
```

All 17 automated tests passed (reported elapsed 0.002 s). They include rule pass/fail, unverified abstract abstention, semantic uncertainty, excluded/unconfirmed criteria, duplicate criterion, failed extraction, no consent, provider refusal/timeout, invalid schema, incorrect criterion/page, fake anchor, invented quote and missing evidence. jsonschema 4.26.0 installed successfully.

## Observed response

Run `pca26-synthetic-01` completed, provider_mode=mock, error=null. Two findings:

| Criterion | Engine | Status | Explanation / source evidence | Recommendation |
|---|---|---|---|---|
| c-abstract | rule | fail | Verified abstract has 9 words; limit is 8. b2, page 1: “This synthetic paper evaluates a small document processing prototype.” | Shorten the abstract by at least 1 word. |
| c-limitations | llm | pass (scripted mock) | MOCK: the example describes a limitation of the dataset. b4, page 2: “Our dataset contains only five examples from one institution.” | null |

This reproduces the PoC response on the student's Mac. The inputs are hand-authored synthetic blocks, separate from the extraction PDF; the second finding is an explicitly scripted mock rather than an actual model judgment. The test suite checks response/lexical-anchor validation and explicit failure behavior, not real semantic accuracy, external provider availability, paid API cost or end-to-end FastAPI integration. Talgat's contract review remains pending.
