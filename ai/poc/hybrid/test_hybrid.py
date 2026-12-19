import copy
import json
import unittest
from pathlib import Path
from hybrid import evaluate, mock_provider, EvaluationError, finding

BASE = json.loads(Path(__file__).with_name("sample.json").read_text())


class HybridTests(unittest.TestCase):
    def setUp(self):
        self.sample = copy.deepcopy(BASE)

    def run_sample(self, provider=mock_provider, **kwargs):
        return evaluate(self.sample, provider, **kwargs)

    def test_rule_fail_and_mock_semantic_pass(self):
        r = self.run_sample()
        self.assertEqual(r["status"], "completed")
        fs = r["result"]["findings"]
        self.assertEqual([f["status"] for f in fs], ["fail", "pass"])
        self.assertEqual([f["engine"] for f in fs], ["rule", "llm"])
        self.assertEqual(fs[1]["evidence"][0]["page"], 2)

    def test_rule_pass(self):
        self.sample["criteria"][0]["max_words"] = 20
        self.assertEqual(self.run_sample()["result"]["findings"][0]["status"], "pass")

    def test_unverified_abstract_abstains(self):
        self.sample["abstract_complete"] = False
        self.assertEqual(self.run_sample()["result"]["findings"][0]["status"], "insufficient_evidence")

    def test_semantic_uncertainty(self):
        self.sample["blocks"].pop()
        self.assertEqual(self.run_sample()["result"]["findings"][1]["status"], "insufficient_evidence")

    def test_excluded(self):
        self.sample["criteria"][1]["applicability"] = "excluded"
        self.assertEqual(self.run_sample()["result"]["findings"][1]["status"], "not_applicable")

    def test_failed_extraction(self):
        self.sample["extraction_status"] = "failed"
        self.assert_failure(self.run_sample(),"EXTRACTION_FAILED",False)

    def test_unconfirmed(self):
        self.sample["confirmed"] = False
        self.assert_failure(self.run_sample(),"CRITERIA_NOT_CONFIRMED",False)

    def test_duplicate_criterion(self):
        self.sample["criteria"].append(self.sample["criteria"][0])
        self.assert_failure(self.run_sample(),"INVALID_REQUEST",False)

    def test_no_external_without_consent(self):
        def must_not_call(c,b): self.fail("Provider was called without consent")
        self.assert_failure(self.run_sample(must_not_call,provider_mode="external"),"CONSENT_REQUIRED",False)

    def test_provider_timeout(self):
        def timeout(c,b): raise TimeoutError()
        self.assert_failure(self.run_sample(timeout),"PROVIDER_TIMEOUT",True)

    def test_provider_refusal(self):
        def refusal(c,b): raise EvaluationError("PROVIDER_FAILURE","Provider refused.", False)
        self.assert_failure(self.run_sample(refusal),"PROVIDER_FAILURE",False)

    def test_invalid_schema(self):
        self.assert_failure(self.run_sample(lambda c,b: {"status":"pass"}),"INVALID_RESULT",False)

    def test_fake_anchor(self):
        def bad(c,b):
            f = mock_provider(c,b)
            f["evidence"][0]["block_id"] = "invented"
            return f
        self.assert_failure(self.run_sample(bad),"INVALID_RESULT",False)

    def test_wrong_page(self):
        def bad(c,b):
            f = mock_provider(c,b)
            f["evidence"][0]["page"] = 3
            return f
        self.assert_failure(self.run_sample(bad),"INVALID_RESULT",False)

    def test_invented_quote(self):
        def bad(c,b):
            f = mock_provider(c,b)
            f["evidence"][0]["quote"] = "Not in manuscript"
            return f
        self.assert_failure(self.run_sample(bad),"INVALID_RESULT",False)

    def test_missing_evidence(self):
        def bad(c,b): return finding(c,"llm","pass","Unsupported answer")
        self.assert_failure(self.run_sample(bad),"INVALID_RESULT",False)

    def test_wrong_criterion_id(self):
        def bad(c,b):
            f = mock_provider(c,b); f["criterion_id"] = "other"; return f
        self.assert_failure(self.run_sample(bad),"INVALID_RESULT",False)

    def assert_failure(self,r,code,retryable):
        self.assertEqual(r["status"],"failed")
        self.assertIsNone(r["result"])
        self.assertEqual(r["error"]["code"],code)
        self.assertEqual(r["error"]["retryable"],retryable)


if __name__ == "__main__":
    unittest.main()
