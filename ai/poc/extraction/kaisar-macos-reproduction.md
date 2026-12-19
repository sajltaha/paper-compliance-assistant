# PCA-24 — Kaisar's local reproduction (macOS)

The student checked out PR #11 at commit `3183503d058af8394f237b734509b0bdd5df68cf` in a separate local copy and ran the following commands. Results below are summarized from the terminal output supplied by Kaisar; the attached synthetic single-page-pair PDF was independently checked against its reported hash and content.

Environment: macOS 15.7.3 ARM64 (Apple Silicon), Python 3.12.16, pypdf 6.21.4, pdfplumber 0.11.9, reportlab 4.4.10. Dependencies installed successfully in an isolated venv.

## Reproduction

```sh
python3.12 -m venv .venv
source .venv/bin/activate
python -m pip install -r requirements.txt
python -m unittest -v
python fixtures.py /tmp/pca24-fixtures
python extract.py /tmp/pca24-fixtures/single.pdf
python compare.py
```

All 10 unit tests passed on the student's MacBook (0.067 s reported by unittest). The two-page single-column fixture returned extraction_status=completed; six blocks were identified, with IDs b1–b6, section labels abstract/methodology/results, and real page anchors (first four on page 1, last two on page 2). The supplied fixture's SHA-256 was verified as `650ba96af53a2ca6bc591205254d3df13739c6d19cbe64c67cb43bb51b960b4f`, identical to the extraction document_hash.

## Local comparison

| Synthetic input | pypdf exact token order / blocks / one run (ms) | pdfplumber+heuristic exact token order / blocks / one run (ms) |
|---|---|---|
| single.pdf | true / 2 / 0.68 | true / 6 / 2.25 |
| columns.pdf | false / 1 / 0.54 | true / 5 / 2.25 |
| table.pdf | true / 1 / 0.45 | true / 7 / 1.64 |

Both retained all expected tokens for the three readable fixtures. Both rejected all six negative fixtures (blank, corrupt, encrypted, mixed, image-only scan and wrong-type), returning no blocks. For supported files, pypdf preserved token order in 2/3 cases and pdfplumber+heuristic in 3/3. The exact-order comparison follows the fixture labels, not general scientific-paper accuracy. These one-off timings are diagnostic only, not a latency benchmark. Neither approach establishes table structure, OCR or visual compliance. Docling was tested separately in the assisted Linux environment; GROBID remains locally untested.

Conclusion: the Mac reproduction corroborates the initial two-parser pilot and supports the temporary pdfplumber adapter, not a final production parser decision. Review with Talgat and compare on rights-cleared scientific papers before final selection. No actual semantic LLM call or real-paper experiment is claimed.
