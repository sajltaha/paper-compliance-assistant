"""Optional layout parser comparison (local services and synthetic fixtures only)."""
from __future__ import annotations

import argparse
import hashlib
import json
import platform
import subprocess
import tempfile
import time
import xml.etree.ElementTree as ET
from importlib.metadata import version
from pathlib import Path

from compare import simple_baseline
from fixtures import generate, EXPECTED

NS = {"tei": "http://www.tei-c.org/ns/1.0"}


def preflight(path):
    # This is a deliberately conservative common input gate; candidate output
    # is evaluated on readable fixtures, not credited for gate-only failures.
    return simple_baseline(path)["extraction_status"] == "completed"


def docling_runner():
    from docling.document_converter import DocumentConverter, PdfFormatOption
    from docling.datamodel.base_models import InputFormat, ConversionStatus
    from docling.datamodel.pipeline_options import PdfPipelineOptions
    from docling_core.types.doc import TextItem, TableItem
    opts = PdfPipelineOptions()
    opts.do_ocr = False
    opts.do_table_structure = True
    converter = DocumentConverter(format_options={InputFormat.PDF: PdfFormatOption(pipeline_options=opts)})

    def parse(path):
        result = converter.convert(path)
        if result.status != ConversionStatus.SUCCESS:
            raise ValueError(str(result.status))
        blocks = []
        for item, _ in result.document.iterate_items():
            if isinstance(item, TextItem):
                text = item.text.strip()
            elif isinstance(item, TableItem):
                # Serialize extracted cells in row/column order, not Markdown separators.
                cells = sorted(item.data.table_cells, key=lambda c: (c.start_row_offset_idx, c.start_col_offset_idx))
                text = " ".join(c.text for c in cells)
            else:
                continue
            pages = sorted({p.page_no for p in item.prov})
            if text:
                blocks.append({"text": text, "pages": pages, "label": str(item.label)})
        return blocks
    return parse


def grobid_parse(path):
    # Never use a public third-party service for manuscript content.
    response = subprocess.run([
        "curl", "--fail", "--silent", "--show-error", "--max-time", "120",
        "--form", f"input=@{path}", "--form", "teiCoordinates=p",
        "--form", "teiCoordinates=title", "--form", "teiCoordinates=figure",
        "http://127.0.0.1:8070/api/processFulltextDocument"
    ], capture_output=True, check=True)
    root = ET.fromstring(response.stdout)
    blocks = []
    # In this diagnostic comparison preserve only title, abstract and body
    # text; missing or unanchored content is recorded rather than invented.
    selected = root.findall(".//tei:titleStmt/tei:title", NS)
    selected += root.findall(".//tei:abstract//tei:p", NS)
    selected += root.findall(".//tei:body//tei:p", NS)
    for element in selected:
        text = " ".join("".join(element.itertext()).split())
        coords = element.get("coords", "")
        pages = sorted({int(part.split(",")[0]) for part in coords.split(";")
                        if part.split(",")[0].isdigit()})
        if text:
            blocks.append({"text": text, "pages": pages, "label": element.tag.rsplit("}", 1)[-1]})
    return blocks


def run(candidate):
    started = time.perf_counter()
    try:
        parse = docling_runner() if candidate == "docling" else grobid_parse
        parser_version = version("docling") if candidate == "docling" else "record service image/version separately"
    except Exception as exc:
        return {"candidate": candidate, "status": "not_run", "reason": type(exc).__name__ + ": " + str(exc)}
    rows = []
    with tempfile.TemporaryDirectory() as temp:
        root = Path(temp)
        generate(root)
        for path in sorted(root.glob("*.pdf")):
            row = {"fixture": path.name, "sha256": hashlib.sha256(path.read_bytes()).hexdigest()}
            if not preflight(path):
                rows.append({**row, "status": "preflight_rejected", "candidate_invoked": False})
                continue
            start = time.perf_counter()
            try:
                blocks = parse(path)
                actual = " ".join(b["text"] for b in blocks).split()
                expected = " ".join(EXPECTED[path.name]).split()
                rows.append({**row, "status": "completed" if blocks else "no_blocks", "candidate_invoked": True,
                             "exact_token_order": actual == expected, "all_expected_tokens": sorted(actual) == sorted(expected),
                             "anchored_blocks": sum(bool(b["pages"]) for b in blocks), "blocks": blocks,
                             "elapsed_ms": round((time.perf_counter()-start)*1000,2)})
            except Exception as exc:
                rows.append({**row, "status":"candidate_error", "candidate_invoked":True, "error":(f"curl exit {exc.returncode}" if isinstance(exc, subprocess.CalledProcessError) else type(exc).__name__+": "+str(exc))})
    return {"candidate": candidate, "parser_version": parser_version, "platform": platform.platform(),
            "python":platform.python_version(), "wall_elapsed_ms": round((time.perf_counter()-started)*1000,2),
            "rows": rows}


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("candidate", choices=["docling", "grobid"])
    args = parser.parse_args()
    print(json.dumps(run(args.candidate), indent=2))
