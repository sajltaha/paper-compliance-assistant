import tempfile
import unittest
from pathlib import Path

from extract import extract_pdf
from fixtures import generate, EXPECTED


class ExtractionTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.tmp = tempfile.TemporaryDirectory()
        cls.root = Path(cls.tmp.name)
        generate(cls.root)

    @classmethod
    def tearDownClass(cls):
        cls.tmp.cleanup()

    def test_two_pages_and_real_anchors(self):
        result = extract_pdf(self.root / "single.pdf")
        self.assertEqual(result["extraction_status"], "completed")
        self.assertEqual([b["text"] for b in result["blocks"]], EXPECTED["single.pdf"])
        self.assertEqual([b["page"] for b in result["blocks"]], [1, 1, 1, 1, 2, 2])
        self.assertEqual(result["blocks"][-1]["section"], "results")
        for i, b in enumerate(result["blocks"], 1):
            self.assertEqual(b["block_id"], f"b{i}")
            self.assertTrue(b["anchor"].startswith(f"pdf:{b['page']}:"))

    def test_stable_identifiers(self):
        path = self.root / "single.pdf"
        self.assertEqual(extract_pdf(path), extract_pdf(path))

    def test_two_column_reading_order(self):
        result = extract_pdf(self.root / "columns.pdf")
        self.assertEqual(result["extraction_status"], "completed")
        self.assertEqual([b["text"] for b in result["blocks"]], EXPECTED["columns.pdf"])

    def test_table_text_not_structure(self):
        result = extract_pdf(self.root / "table.pdf")
        self.assertEqual(result["extraction_status"], "completed")
        self.assertEqual(" ".join(b["text"] for b in result["blocks"]).split(),
                         " ".join(EXPECTED["table.pdf"]).split())
        self.assertTrue(any("table structure" in w for w in result["warnings"]))

    def test_blank(self):
        self.assert_failure("blank.pdf")

    def test_image_only_scan(self):
        self.assert_failure("scan.pdf")

    def test_mixed(self):
        self.assert_failure("mixed.pdf")

    def test_corrupt(self):
        self.assert_failure("corrupt.pdf")

    def test_encrypted(self):
        self.assert_failure("encrypted.pdf")

    def test_wrong_type(self):
        self.assert_failure("wrong-type.pdf")

    def assert_failure(self, name):
        result = extract_pdf(self.root / name)
        self.assertEqual(result["extraction_status"], "failed")
        self.assertEqual(result["blocks"], [])
        self.assertFalse(result["error"]["retryable"])


if __name__ == "__main__":
    unittest.main()
