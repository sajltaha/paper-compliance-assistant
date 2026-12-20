"""Generate original synthetic fixtures; never use private manuscript data."""
from pathlib import Path
from reportlab.pdfgen import canvas
from reportlab.lib.pagesizes import A4
from reportlab.lib.utils import ImageReader
from reportlab.lib.pdfencrypt import StandardEncryption
from PIL import Image, ImageDraw

EXPECTED = {
    "single.pdf": ["Abstract", "This is a synthetic abstract.", "Methodology",
                   "We tested five synthetic samples.", "Results", "All samples were recorded."],
    "columns.pdf": ["Introduction", "Left column first.", "Left column second.",
                    "Right column first.", "Right column second."],
    "table.pdf": ["Results", "Group", "Value", "Alpha", "10", "Beta", "20"],
}


def generate(directory: Path):
    directory.mkdir(parents=True, exist_ok=True)
    def pdf(name):
        return canvas.Canvas(str(directory / name), pagesize=A4, invariant=True)

    c = pdf("single.pdf")
    for i, line in enumerate(EXPECTED["single.pdf"][:4]):
        c.drawString(50, 780 - 24*i, line)
    c.showPage()
    for i, line in enumerate(EXPECTED["single.pdf"][4:]):
        c.drawString(50, 780 - 24*i, line)
    c.save()

    c = pdf("columns.pdf")
    c.drawString(250, 790, "Introduction")
    # Deliberately interleave the source writing order.
    c.drawString(50, 750, EXPECTED["columns.pdf"][1])
    c.drawString(340, 750, EXPECTED["columns.pdf"][3])
    c.drawString(50, 725, EXPECTED["columns.pdf"][2])
    c.drawString(340, 725, EXPECTED["columns.pdf"][4])
    c.save()

    c = pdf("table.pdf")
    c.drawString(50, 780, "Results")
    for i, (key, value) in enumerate([("Group", "Value"), ("Alpha", "10"), ("Beta", "20")]):
        c.drawString(50, 750 - i*25, key)
        c.drawString(150, 750 - i*25, value)
    c.save()

    c = pdf("blank.pdf")
    c.showPage()
    c.save()
    image = Image.new("RGB", (600, 150), "white")
    ImageDraw.Draw(image).text((20, 30), "Synthetic scan without a text layer", fill="black")
    c = pdf("scan.pdf")
    c.drawImage(ImageReader(image), 50, 550, width=400, height=100)
    c.save()
    c = pdf("mixed.pdf")
    c.drawString(50, 750, "Text is present on page one.")
    c.showPage()
    c.showPage()
    c.save()
    c = canvas.Canvas(str(directory / "encrypted.pdf"), pagesize=A4, invariant=True,
                      encrypt="synthetic-password")
    c.drawString(50, 750, "Synthetic encrypted content.")
    c.save()
    c = canvas.Canvas(str(directory / "encrypted-empty-password.pdf"), pagesize=A4, invariant=True,
                      encrypt=StandardEncryption("", ownerPassword="synthetic-owner"))
    c.drawString(50, 750, "Readable with an empty opening password, but encrypted.")
    c.save()
    (directory / "corrupt.pdf").write_bytes(b"%PDF-1.7\nnot a valid document")
    (directory / "wrong-type.pdf").write_text("Not a PDF", encoding="utf-8")


if __name__ == "__main__":
    import sys
    generate(Path(sys.argv[1] if len(sys.argv) > 1 else "generated-fixtures"))
