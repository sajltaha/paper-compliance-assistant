"""PCA-24: local, text-only PDF extraction proof of concept."""
from __future__ import annotations

import argparse
import hashlib
import json
import sys
from importlib.metadata import version
from pathlib import Path

import pdfplumber
from pypdf import PdfReader

MAX_BYTES = 20 * 1024 * 1024
HEADINGS = {
    "abstract", "introduction", "background", "related work", "methodology",
    "methods", "results", "discussion", "limitations", "conclusion", "references",
}


class ExtractionError(Exception):
    pass


def _lines(page):
    # Basic geometry heuristic: recognize lines from two non-overlapping
    # half-page regions and order each left column before right column.
    words = page.extract_words()
    rows = []
    for word in sorted(words, key=lambda w: (w["top"], w["x0"])):
        if not rows or abs(word["top"] - rows[-1][0]["top"]) > 3:
            rows.append([word])
        else:
            rows[-1].append(word)
    middle = page.width / 2
    left, right, spanning = [], [], []
    for row in rows:
        row.sort(key=lambda w: w["x0"])
        # Words at the same height in different columns may be separate lines.
        groups = [[row[0]]]
        for word in row[1:]:
            if word["x0"] - groups[-1][-1]["x1"] > 35:
                groups.append([])
            groups[-1].append(word)
        for group in groups:
            item = (group[0]["top"], group[0]["x0"], group[-1]["x1"],
                    " ".join(w["text"] for w in group))
            if item[2] <= middle - 8:
                left.append(item)
            elif item[1] >= middle + 8:
                right.append(item)
            else:
                spanning.append(item)
    two_columns = len(left) >= 2 and len(right) >= 2
    if not two_columns:
        return sorted(left + right + spanning), False
    ordered = []
    pending = left + right
    for header in sorted(spanning):
        above = [line for line in pending if line[0] < header[0]]
        ordered.extend(sorted(above, key=lambda x: (x[1] >= middle, x[0], x[1])))
        pending = [line for line in pending if line[0] >= header[0]]
        ordered.append(header)
    ordered.extend(sorted(pending, key=lambda x: (x[1] >= middle, x[0], x[1])))
    return ordered, True


def extract_pdf(path: Path, *, document_id: str | None = None) -> dict:
    blocks = []
    warnings = ["Text-only PoC: layout, table structure and OCR are not verified."]
    try:
        with path.open("rb") as source:
            raw = source.read(MAX_BYTES + 1)
        if len(raw) > MAX_BYTES:
            raise ExtractionError("FILE_TOO_LARGE")
        if not raw.startswith(b"%PDF-"):
            raise ExtractionError("INVALID_DOCUMENT: expected a PDF signature")
        sha = hashlib.sha256(raw).hexdigest()
        from io import BytesIO
        # A reader can open an encrypted PDF with an empty user password.
        # Inspect the encryption flag before any text extraction.
        if PdfReader(BytesIO(raw), strict=True).is_encrypted:
            raise ExtractionError("INVALID_DOCUMENT: encrypted PDF")
        section = "unknown"
        with pdfplumber.open(BytesIO(raw)) as pdf:
            if not pdf.pages:
                raise ExtractionError("EXTRACTION_FAILED: PDF has no pages")
            for page_number, page in enumerate(pdf.pages, 1):
                lines, two_columns = _lines(page)
                if not lines:
                    raise ExtractionError(f"EXTRACTION_FAILED: no extractable text on page {page_number}")
                if two_columns:
                    warnings.append(f"Page {page_number}: heuristic two-column reading order; verify manually.")
                for line_number, (_, _, _, line) in enumerate(lines, 1):
                    label = line.strip().lower().rstrip(":")
                    if label in HEADINGS:
                        section = label
                    blocks.append({
                        "block_id": f"b{len(blocks)+1}",
                        "section": section,
                        "text": line,
                        "page": page_number,
                        "anchor": f"pdf:{page_number}:line:{line_number}",
                    })
        if not blocks:
            raise ExtractionError("EXTRACTION_FAILED: no text blocks")
        return {
            **({"document_id": document_id} if document_id is not None else {}),
            "extraction_status": "completed",
            "document_hash": sha,
            "parser": {"name": "pdfplumber", "version": version("pdfplumber")},
            "blocks": blocks,
            # A heading heuristic cannot verify complete abstract boundaries.
            "quality": {"abstract_complete": False},
            "warnings": warnings,
        }
    except ExtractionError as exc:
        message = str(exc)
        code = message.split(":", 1)[0]
    except Exception as exc:
        # Do not return paths or private document contents in parser errors.
        code = "INVALID_DOCUMENT"
        message = f"INVALID_DOCUMENT: PDF could not be opened or parsed ({type(exc).__name__})"
    return {
        "extraction_status": "failed",
        "blocks": [],
        "warnings": warnings,
        "error": {"code": code, "message": message, "retryable": False},
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("pdf", type=Path)
    parser.add_argument("--document-id", help="Optional Go-generated ID for a v1-shaped success sample")
    args = parser.parse_args()
    result = extract_pdf(args.pdf, document_id=args.document_id)
    print(json.dumps(result, indent=2, ensure_ascii=False))
    return 0 if result["extraction_status"] == "completed" else 1


if __name__ == "__main__":
    sys.exit(main())
