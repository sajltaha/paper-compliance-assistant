# PCA-24 — extended parser pilot (19 December 2026)

## Reproduction

The original nine synthetic fixtures and expected token sequences were retained unchanged. This is a controlled pilot, not evidence of general parser accuracy. The optional runner uses a common conservative page-text preflight; its six rejected fixtures are not tests of the internal failure handling of Docling or GROBID.

```bash
cd ai/poc/extraction
python -m pip install -r requirements.txt
python -m unittest -v
python compare.py
python -m pip install docling==2.159.1
python advanced_compare.py docling
```

The first Docling run can download model weights. OCR is off; table structure is enabled. For GROBID, start a local service following the official Docker guide, then run `python advanced_compare.py grobid`. The runner only sends generated synthetic PDFs to loopback 127.0.0.1:8070. Do not send private drafts to a public service. Record image tag/model and system specifications before measuring.

## Executed findings

| Readable fixture | pypdf 6.21.4 | pdfplumber 0.11.9 + heuristic | Docling 2.159.1 |
|---|---|---|---|
| Single-column, two pages | Correct token order (2 blocks) | Correct (6 blocks) | Correct (2 blocks, both anchored) |
| Interleaved columns | Incorrect order (all tokens retained) | Correct (5 anchored blocks) | Incorrect order (all tokens retained; 2 anchored blocks) |
| Simple table | All tokens in expected order; no inferred structure | All tokens in expected order; no inferred structure | All tokens in expected order; output classified as text, not a table |

Docling ran locally under Python 3.12.16 on Linux; a CPU PyTorch installation was used. Its first conversion (including model setup/download) took ~30.3 seconds; the next two took ~0.87 and ~0.44 seconds. These one-off timings are not a comparable latency benchmark. The six non-readable fixtures were rejected by the common preflight (not the candidate itself). A first run failed due to a missing proxy dependency; after installing socksio the three readable cases completed. See `docling-first-attempt.json` and `docling-attempt.json`.

GROBID was attempted but no local service was available (curl exit 7). No quality or performance metrics for GROBID are claimed. The optional runner records text/coordinate coverage from TEI and deliberately does not invent page numbers. It is diagnostic; GROBID's joint PDF/DOCX architecture would still need a separate DOCX parser.

## Decision and caveats

Use the existing pdfplumber-based PoC as the **temporary test adapter**, not a final architecture decision. The geometry-based heuristic matches the intended reading order on the small synthetic pair but is sensitive to layout. Docling provides meaningful item/page provenance; it merged the simple section headings into body text in the single-column sample and misordered the interleaved synthetic columns. Its behavior on real scientific tables is not established by this fixture. Compare on rights-cleared real papers with columns, tables, footnotes and nonstandard headings before the MTR parser decision; involve Talgat in the contract discussion. The production DOCX extraction remains PCA-35.

Official references consulted:
- Docling, custom conversion: https://docling-project.github.io/docling/_generated/examples/custom_convert/
- Docling, document provenance: https://docling-project.github.io/docling/reference/docling_document/
- GROBID, REST API: https://grobid.readthedocs.io/en/latest/Grobid-service/
- GROBID, PDF coordinates: https://grobid.readthedocs.io/en/latest/Coordinates-in-PDF/
- GROBID, Docker: https://grobid.readthedocs.io/en/latest/Grobid-docker/
