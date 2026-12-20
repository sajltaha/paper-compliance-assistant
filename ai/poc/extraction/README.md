# PCA-24 — Document Extraction PoC (initial experiment)

Status: draft, not production. Related issue: [PCA-24](https://paper-compliance-assistant.youtrack.cloud/issue/PCA-24). Requirements: FR01 (encrypted input rejection), FR02 (ordered stable source blocks), NFR08 (honest extraction failures). Related: NFR01 (version/hash). This local CLI does not implement FastAPI, Go integration, DOCX extraction, OCR, font/margin checks, or evaluation. It uses no external AI provider and no private manuscripts.

## Reproduce

From the repository root, Python 3.12 recommended:

```bash
cd ai/poc/extraction
python3 -m venv .venv
source .venv/bin/activate
python -m pip install -r requirements.txt
python -m unittest -v
python fixtures.py /tmp/pca24-fixtures
python extract.py /tmp/pca24-fixtures/single.pdf --document-id d-example
python compare.py
```

Exit status 0 means extraction completed, 1 means failed. The generated fixtures are original synthetic documents, not real papers. Do not commit private input or local virtual environments. Compare against fixture labels in `fixtures.py`, fixed independently from the extraction code. The experiment checks token presence and exact token order with known fixture content, page anchors (unit tests), explicit failure and single-run timings; timings are diagnostic, not benchmark estimates.

## Output

Sample (abridged):

```json
{
  "document_id": "d-example",
  "extraction_status": "completed",
  "parser": {"name": "pdfplumber", "version": "0.11.9"},
  "blocks": [
    {"block_id": "b1", "section": "abstract", "text": "Abstract", "page": 1, "anchor": "pdf:1:line:1"},
    {"block_id": "b2", "section": "abstract", "text": "This is a synthetic abstract.", "page": 1, "anchor": "pdf:1:line:2"}
  ],
  "quality": {"abstract_complete": false},
  "warnings": ["Text-only PoC: layout, table structure and OCR are not verified."]
}
```

The complete response includes SHA-256 of the input. IDs are deterministic for the same file, parser version and algorithm; Go will scope them to a document ID. They are not stable across document revisions or parser changes.
The proposed [PCA-25 v1 contract](https://github.com/sajltaha/paper-compliance-assistant/pull/16) is now the design reference: when passed a Go-generated document ID, success has the v1 fields including quality.abstract_complete. This heuristic cannot verify the complete abstract, so the flag remains false (word-count check must abstain). The CLI retains its diagnostic failure envelope; a future HTTP adapter must map its error to the v1 error-only body (e.g. INVALID_DOCUMENT 422, FILE_TOO_LARGE 413). The optional document ID is for offline shape review; Go validates it and the document hash in production. Actual page numbers are one-based. Unknown sections are marked `unknown`; recognized whole-line headings set section context. Failed extraction returns an empty blocks array and an explicit non-retryable error. A no-text page fails conservatively, even if it is intentionally blank. A mixed document may still have partially unreadable content that this heuristic cannot detect.

## Initial comparison (17 Dec 2026)

| Fixture | pypdf (page-text baseline) | pdfplumber + geometry heuristic |
| --- | --- | --- |
| Two-page single-column | Correct tokens and order, 2 page blocks | Correct tokens and order, 6 line blocks |
| Interleaved two-column | Tokens retained; order incorrect, 1 page block | Correct tokens/order, 5 line blocks |
| Simple table | Correct token order, no table structure inference | Correct token order, no table structure inference |
| Blank, scan, mixed blank/text, corrupt, encrypted, wrong type | Explicit failed status | Explicit failed status |

Detailed measured outputs with hashes and parser/environment versions are recorded in `comparison-results.json`. Automated test output is in `test-results.txt`. The experiments were executed locally on synthetic inputs in a Linux/Python 3.12 environment, not on an M4 Mac or a real paper corpus.

### Trade-offs and next steps

- pypdf: simple local page-text baseline; page-level provenance is too coarse for some criterion evidence. In the synthetic interleaved fixture the text order was not the desired reading order.
- pdfplumber: word geometry enables a transparent initial two-column heuristic and line-level anchors; more expensive per synthetic example. The heuristic assumes a central gutter and uses fixed geometric thresholds; it can mishandle different column layouts, multi-line headings, footnotes, equations, headers and tables. It does not recover true table cells or reliable semantic sections.
- Docling remains the provisional structured parsing candidate from the agreed architecture. GROBID plus a separate DOCX parser is another candidate. Neither was run during the original 17 December experiment; see the follow-up results below for both candidates. Next use additional rights-cleared scientific papers, compare reading order, heading/table retention, anchors, failure handling, setup and latency. Use actual source references and versioned configuration before selecting a production parser.
- No parser selection is final. Prefer a replaceable extraction adapter; agree on output contract and quality gates with Talgat before PCA-32/PCA-34/PCA-35. Do not merge this draft as a production implementation.

AI assistance is recorded in `AI_USE.md`. Kaisar independently reproduced the original 10 tests on his MacBook; the new review fixes below still need student/teammate reproduction.

## Follow-up pilot (19 December)

See [advanced comparison](ADVANCED_COMPARISON.md) for the assisted Docling run and initial GROBID setup limitation; [Kaisar’s MacBook reproduction](kaisar-macos-reproduction.md) records the later successful local GROBID CRF diagnostic. On the three original readable synthetic fixtures, exact token order was retained by pypdf 2/3, pdfplumber+heuristic 3/3, Docling 2/3 (assisted Linux), and the selected GROBID TEI adapter 0/3 (Mac Docker 0.9.1-crf, amd64 emulation). GROBID returned partial selected text for two fixtures and no selected table blocks; the adapter does not score every TEI field. Six original negative fixtures were preflight-rejected; this is not a direct negative-input test of Docling/GROBID. Single-run timing is not comparable. No final parser selection has been made.

## Review follow-up (20 December)

Talgat reproduced the original 10 tests and reported that a PDF encrypted with an empty opening password was accepted. The added synthetic fixture reproduced that failure before the fix. The extractor now checks the pypdf encryption flag before pdfplumber opens the content; both password-protected and empty-password encryption are rejected with INVALID_DOCUMENT. The suite also checks the v1 success shape and conservative abstract flag. **12/12 tests passed in the assisted Linux/Python environment** after the fix; the original Mac result remains 10/10. On the expanded ten fixtures, the two baseline parsers rejected all seven negative inputs; the readable token-order results remained 2/3 and 3/3. Docling/GROBID were not rerun on the added negative fixture. See the appended run in test-results.txt. Strict PDF preflight may reject malformed files accepted by a more permissive parser; production resource limits, quality checks and parser selection remain open. No API service, OCR or DOCX implementation is claimed.
