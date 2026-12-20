"""Run both installed parser candidates on identical synthetic fixtures."""
from __future__ import annotations

import json
import hashlib
import platform
import tempfile
from importlib.metadata import version
from pathlib import Path
from time import perf_counter

from pypdf import PdfReader

from extract import extract_pdf
from fixtures import EXPECTED, generate


def simple_baseline(path):
    try:
        reader = PdfReader(path, strict=True)
        if reader.is_encrypted:
            raise ValueError("encrypted")
        blocks = []
        for index, page in enumerate(reader.pages, 1):
            text = (page.extract_text() or "").strip()
            if not text:
                raise ValueError("no text")
            blocks.append({"text": text, "page": index, "anchor": f"pdf:{index}"})
        return {"extraction_status": "completed", "blocks": blocks}
    except Exception:
        return {"extraction_status": "failed", "blocks": []}


def run_comparison():
    rows = []
    with tempfile.TemporaryDirectory() as temp:
        root = Path(temp)
        generate(root)
        for path in sorted(root.glob("*.pdf")):
            for name, parser in [("pypdf", simple_baseline), ("pdfplumber+heuristic", extract_pdf)]:
                start = perf_counter()
                result = parser(path)
                elapsed = (perf_counter() - start) * 1000
                blocks = result["blocks"]
                actual = " ".join(b["text"] for b in blocks).split()
                expected = " ".join(EXPECTED.get(path.name, [])).split()
                rows.append({
                    "fixture": path.name,
                    "fixture_sha256": hashlib.sha256(path.read_bytes()).hexdigest(),
                    "parser": name,
                    "status": result["extraction_status"],
                    "exact_token_order": actual == expected if expected else None,
                    "all_expected_tokens": sorted(actual) == sorted(expected) if expected else None,
                    "pages": [b["page"] for b in blocks],
                    "anchors": [b["anchor"] for b in blocks],
                    "blocks": len(blocks),
                    "elapsed_ms_single_run": round(elapsed, 2),
                })
    return {"environment": {"python": platform.python_version(),
                            "platform": platform.platform(),
                            "pypdf": version("pypdf"), "pdfplumber": version("pdfplumber"),
                            "reportlab": version("reportlab")}, "rows": rows}


if __name__ == "__main__":
    print(json.dumps(run_comparison(), indent=2))
