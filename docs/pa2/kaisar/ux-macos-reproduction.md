# PCA-28 — Kaisar's local UX verification

Kaisar checked out PR #13 at commit `95c157a007961d22bf579eabc49ac64c35758b41` in his separate review clone on macOS 15.7.3 ARM64. Node.js v22.17.0; npm 10.9.2; installed Playwright in a temporary directory and used the installed Google Chrome executable. The following summarizes the terminal output and screenshots supplied in the project conversation.

## Reproduction

```sh
node tests/prototype_smoke.cjs
open prototype/index.html
PW_DIR=$(mktemp -d)
npm install --prefix "$PW_DIR" playwright
NODE_PATH="$PW_DIR/node_modules" CHROMIUM_PATH="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" node tests/prototype_browser_smoke.cjs
```

- Simulated DOM smoke test: PASS. Empty input, confirmation, five demo findings with four statuses, export filename preservation, evidence toggle, filtering, recheck, custom-criterion abstention, file validation, consent/cancellation, separate run records, reopen without analysis, revised-file selection, confirmed removal.
- Real browser automation: PASS. Chromium desktop and 390 px viewport; consent gate/cancellation, separate run IDs, reopen without rerun, source metadata, confirmed removal, no horizontal overflow in the tested history and input views, no HTTP requests or page errors during the tested flow.
- Manual desktop screenshots: observed paper/criteria view, simulated external provider consent, five findings (one meets criterion, two need revision, one insufficient evidence, one not applicable), human-readable recommendations, history with demo-run-1 and reopened result explicitly marked “no new analysis.” Screenshots supplied in the conversation, not committed to avoid unrelated browser chrome/account details.

This supersedes the earlier assisted-environment Chromium setup limitation. It validates the standalone synthetic demo, not actual file parsing, AI inference, storage persistence or a full accessibility audit. Mobile check is an automated viewport/overflow assertion, not a physical-device usability study. Talgat's review and production Vue implementation remain pending.
