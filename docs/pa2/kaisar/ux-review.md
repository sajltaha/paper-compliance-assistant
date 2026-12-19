# PCA-28 — UX prototype review (19 December 2026)

Issue: https://paper-compliance-assistant.youtrack.cloud/issue/PCA-28

Reviewed the existing standalone HTML demo on main (blob 672b6f1709b2d6bd0a843d87fe607e88b6c7cfa7) against the current SRS and single-user architecture. Existing simulated-DOM smoke tests passed before the modifications. The retained editable mockup is `prototype/index.html`; the revised tests are in `tests/prototype_smoke.cjs`.

| Scenario / requirement | Prior prototype | Change / remaining boundary |
|---|---|---|
| Upload FR01 / FR02 | PDF/DOCX name and size checks; no content extraction | Retained explicit demo warning and file validation; real authorization, storage and extraction are backend tasks. |
| Source / confirm FR03 / FR04 | Pasted wording and review checkbox | Added venue, edition, track, stage, source version, capture date, unknown fields. Editing invalidates confirmation/consent. Actual requirement file extraction, normalized editable thresholds/modality and versioning remain implementation work. |
| Consent FR12 | Informational warning only | Explicit consent for each simulated run; cancel resets checkbox; changed input/recheck clears consent. No provider calls. |
| Findings FR05–FR07 | Four statuses, rule/semantic indicators, evidence and recommendations | Retained clear synthetic status and filters; not an actual assessment. |
| History/recheck FR08 / FR10 | Edit and recheck, no run list | Separate demo run IDs and immutable sample findings in session memory, reopen without rerun, revised-file selection when rechecking past results. Reload clears history; production local persistence is Go/SQLite work. |
| Local deletion FR12 | Not represented | Two-step remove demo record; explicit no actual file/data deletion. |
| Accessibility NFR07 | Labels, focus, responsive CSS | Added labeled consent/source controls, live feedback, keyboard-operable history buttons and mobile navigation CSS; full accessibility and visual review pending. |

## Verification

Executed `node tests/prototype_smoke.cjs` in Node v24.24.0 before/after. The revised suite passes all listed assertions; see `ux-smoke-results.txt`. Coverage includes previous validation, consent/cancel, separate runs, reopening without re-analysis, revised file selection, and two-step demo removal.

An optional real-browser script `tests/prototype_browser_smoke.cjs` covers the same core flows plus narrow viewport checks. Local Chromium executable was missing and Playwright's browser download could not complete in this environment: the real-browser script was **not executed successfully**, so visual/mobile results are not claimed. To review locally, install Playwright in a separate temporary directory or from the project root (`npm install --no-save playwright; npx playwright install chromium`), then `node tests/prototype_browser_smoke.cjs`. Open the HTML file manually and check desktop + mobile layouts and keyboard focus.

The prototype uses mocked findings and in-memory sessions only. It must not become an unreviewed production API/UI contract. Talgat should review the flows before Vue implementation. No supervisor feedback yet. AI use: ChatGPT analyzed prior mockup, drafted changes and tests, assisted by the handoff and task prompts. The student should reproduce and understand the changes.
