import copy
import json
import unittest
from pathlib import Path
from hybrid import evaluate, mock_provider, EvaluationError, finding, expected_http_status, normalize

BASE = json.loads(Path(__file__).with_name("sample.json").read_text())


class HybridTests(unittest.TestCase):
    def setUp(self):
        self.sample = copy.deepcopy(BASE)

    def run_sample(self, provider=mock_provider):
        return evaluate(self.sample, provider)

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
        self.sample["quality"]["abstract_complete"] = False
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
        self.sample.update(provider_mode="external", provider="openai", model="fixture-model", input_hash="3"*64)
        self.assert_failure(self.run_sample(must_not_call),"CONSENT_INVALID",False)

    def test_provider_timeout(self):
        def timeout(c,b): raise TimeoutError()
        self.assert_failure(self.run_sample(timeout),"PROVIDER_TIMEOUT",True)

    def test_provider_refusal(self):
        def refusal(c,b): raise EvaluationError("PROVIDER_REFUSED","Provider refused.", False)
        self.assert_failure(self.run_sample(refusal),"PROVIDER_REFUSED",False)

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

    def test_v1_envelope(self):
        r = self.run_sample()
        self.assertEqual(set(r), {"status", "result", "metadata"})
        self.assertEqual(set(r["result"]), {"run_id", "findings"})
        self.assertEqual(r["metadata"], {"provider_mode": "mock", "provider": None, "model": None,
            "prompt_version": "pca26-semantic-v1", "schema_version": "v1",
            "input_tokens": None, "output_tokens": None, "elapsed_ms": None})
        self.assertEqual(expected_http_status(r), 200)

    def test_blank_run_id(self):
        for val in ("", " \t", "\u00a0"):
            self.sample["run_id"] = val
            self.assert_failure(self.run_sample(lambda *_: self.fail("provider called")), "INVALID_REQUEST", False)

    def test_blank_criterion_id(self):
        for val in ("", " \n"):
            self.sample["criteria"][1]["id"] = val
            self.assert_failure(self.run_sample(lambda *_: self.fail("provider called")), "INVALID_REQUEST", False)

    def test_blank_wording(self):
        for val in ("", "  ", "\u2003"):
            self.sample["criteria"][1]["wording"] = val
            self.assert_failure(self.run_sample(lambda *_: self.fail("provider called")), "INVALID_REQUEST", False)

    def test_other_invalid_ids_and_hash(self):
        for key, value in (("document_id", " "), ("criteria_set_id", ""), ("document_hash", "A"*64),
                           ("version", True), ("version", 0)):
            with self.subTest(key=key):
                self.sample=copy.deepcopy(BASE)
                self.sample[key]=value
                self.assert_failure(self.run_sample(), "INVALID_REQUEST", False)

    def test_missing_quality_flag(self):
        del self.sample["quality"]["abstract_complete"]
        self.assert_failure(self.run_sample(), "INVALID_REQUEST", False)

    def test_block_shape_and_id(self):
        for key, value in (("block_id", " "), ("section", ""), ("anchor", ""), ("page", True)):
            with self.subTest(key=key):
                self.sample=copy.deepcopy(BASE)
                self.sample["blocks"][0][key]=value
                self.assert_failure(self.run_sample(), "INVALID_REQUEST", False)

    def test_local_abstains_without_call(self):
        self.sample["provider_mode"] = "local"
        r = self.run_sample(lambda *_: self.fail("provider called in local mode"))
        self.assertEqual([f["status"] for f in r["result"]["findings"]], ["fail", "insufficient_evidence"])
        self.assertIsNone(r["metadata"]["prompt_version"])

    def test_unsupported_rule_abstains(self):
        self.sample["criteria"][0].update(kind="unsupported_rule", max_words=None)
        self.assertEqual(self.run_sample()["result"]["findings"][0]["status"], "insufficient_evidence")

    def test_invalid_modality_and_source_reference(self):
        for key, val in (("modality", "unknown"), ("priority", "Maybe"), ("source_ref", {"block_id": "", "quote": "x"}),
                         ("max_words", 1), ("applicability", "unknown"), ("kind", "other")):
            with self.subTest(key=key):
                self.sample=copy.deepcopy(BASE)
                self.sample["criteria"][1][key]=val
                self.assert_failure(self.run_sample(lambda *_: self.fail("provider called")), "INVALID_REQUEST", False)

    def test_valid_external_grant_still_offline(self):
        self.sample.update(provider_mode="external", provider="openai", model="fixture-model", input_hash="3"*64,
                           consent={"consent_id":"grant", "operation":"evaluate", "provider":"openai",
                                    "model":"fixture-model", "input_hash":"3"*64})
        r = self.run_sample(lambda *_: self.fail("external provider called"))
        self.assert_failure(r, "PROVIDER_FAILURE", False)
        self.assertEqual(expected_http_status(r), 502)
        for key, value in (("operation", "normalize"), ("input_hash", "4"*64), ("model", "changed")):
            grant=copy.deepcopy(self.sample["consent"])
            self.sample["consent"][key]=value
            r=self.run_sample(lambda *_: self.fail("external provider called"))
            self.assert_failure(r, "CONSENT_INVALID", False)
            self.assertEqual(expected_http_status(r), 403)
            self.sample["consent"]=grant

    def test_offline_rejects_legacy_boolean_consent(self):
        self.sample["consent"] = True
        self.assert_failure(self.run_sample(), "INVALID_REQUEST", False)

    def test_null_page_evidence(self):
        self.sample["blocks"][-1]["page"] = None
        r = self.run_sample()
        self.assertIsNone(r["result"]["findings"][1]["evidence"][0]["page"])

    def test_float_page_rejected(self):
        def bad(c,b):
            f=mock_provider(c,b)
            f["evidence"][0]["page"]=2.0
            return f
        self.assert_failure(self.run_sample(bad), "INVALID_RESULT", False)

    def test_unicode_whitespace_matches_go(self):
        self.assertEqual(normalize(" a\u00a0\u2003b\n "), "a b")
        self.assertEqual(normalize("a\u001cb"), "a\u001cb")
        def good(c,b):
            f=mock_provider(c,b)
            f["evidence"][0]["quote"]=f["evidence"][0]["quote"].replace(" ", "\u00a0")
            return f
        self.assertEqual(self.run_sample(good)["status"], "completed")

    def assert_failure(self,r,code,retryable):
        self.assertEqual(set(r), {"error"})
        self.assertEqual(set(r["error"]), {"code", "message", "retryable"})
        self.assertEqual(r["error"]["code"],code)
        self.assertEqual(r["error"]["retryable"],retryable)


if __name__ == "__main__":
    unittest.main()
