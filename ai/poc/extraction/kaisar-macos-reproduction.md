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

Both retained all expected tokens for the three readable fixtures. Both rejected all six negative fixtures (blank, corrupt, encrypted, mixed, image-only scan and wrong-type), returning no blocks. For supported files, pypdf preserved token order in 2/3 cases and pdfplumber+heuristic in 3/3. The exact-order comparison follows the fixture labels, not general scientific-paper accuracy. These one-off timings are diagnostic only, not a latency benchmark. Neither approach establishes table structure, OCR or visual compliance. Docling was tested separately in the assisted Linux environment; the GROBID follow-up is documented below.

Conclusion: the Mac reproduction corroborates the initial two-parser pilot and supports the temporary pdfplumber adapter, not a final production parser decision. Review with Talgat and compare on rights-cleared scientific papers before final selection. No actual semantic LLM call or real-paper experiment is claimed.

## GROBID follow-up on Kaisar's MacBook

Docker 29.10.2; local container `grobid/grobid:0.9.1-crf`, image digest `sha256:223957791ac2bbe48609dcc58a689b16b60baeae13a8734ef440ae6bfb38f4cd`; linux/amd64 emulation on ARM64. The service was bound to loopback only and `GET /api/isalive` returned true.

```sh
docker run -d --rm --platform linux/amd64 --init --ulimit core=0 --name pca-grobid -p 127.0.0.1:8070:8070 grobid/grobid:0.9.1-crf
curl http://127.0.0.1:8070/api/isalive
python advanced_compare.py grobid
```

Student's terminal output: elapsed wall time 16714.7 ms, Python 3.12.16, macOS 15.7.3 ARM64. The local diagnostic adapter selects title, abstract and body paragraphs from GROBID's TEI response; it does not score all TEI fields or table contents.

| Input | Adapter status | Exact token order | All expected tokens | Anchored blocks | Single-run time (ms) |
|---|---|---|---|---:|---:|
| columns.pdf | completed | false | false | 3 | 1871.90 |
| single.pdf | completed | false | false | 2 | 13547.74 |
| table.pdf | no_blocks | false | false | 0 | 1220.64 |

Observed adapter text (all anchors reported from TEI coordinates):
- columns.pdf: “Left column first.” (page 1); “Right column first.” (page 1); “Left column second. Right column second.” (page 1).
- single.pdf: “We tested five synthetic samples.” (page 1); “All samples were recorded.” (page 2). The selected output lacks the expected abstract and headings.
- table.pdf: no selected text blocks.

The common preflight rejected the six negative files before invoking GROBID. Thus GROBID failure handling was not separately tested. The three small synthetic fixtures are not representative scientific manuscripts, and the adapter intentionally omits non-selected TEI elements; missing tokens do not establish that GROBID's raw TEI lacks them. Timings include emulator/service overhead and possible cold initialization, not comparable benchmark results.

Across the same three readable fixture labels, exact token-order matches were pypdf 2/3, pdfplumber+heuristic 3/3, Docling 2/3 (previous assisted Linux run), and the selected GROBID TEI adapter 0/3 (this macOS run). The temporary pdfplumber test adapter is still justified for this controlled pilot, not a final parser choice. Test real rights-cleared scientific PDFs, inspect raw TEI and discuss with Talgat before MTR.

## Post-review regression reproduction (20 December 2026)

Kaisar fetched PR #11 and checked out tested commit `1336481edde0f3b2e7a43dede2165e26a9cf8662` in detached HEAD. He activated the existing local venv and ran `python -m unittest -v`. All 12 tests passed (0.035 s reported by unittest), including `test_encrypted_empty_password` and `test_v1_success_shape_and_conservative_quality`. The student ran only the revised unit suite on this checkout; earlier parser comparison and GROBID diagnostic remain separate historical runs.

```text
Ran 12 tests in 0.035s

OK
```

Source: student-supplied terminal output on the MacBook Air. Peer re-review and joint checkpoint approval remain pending.
