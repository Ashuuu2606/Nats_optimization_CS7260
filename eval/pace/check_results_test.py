"""Run with python3 -B -m unittest discover -s eval/pace -p '*_test.py'."""
import itertools
import json
from pathlib import Path
import tempfile
import unittest

from check_results import Audit, COUNTERS, PLANS, check_benchmark, check_matrix, check_part_b


class CheckResultsTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)

    @staticmethod
    def write_rows(path, rows):
        path.write_text("".join(json.dumps(row) + "\n" for row in rows))

    def matrix(self):
        rows = []
        for label, config in itertools.product(*PLANS["headline"]):
            probe = not config.endswith("-noprobe")
            rows.append({**dict.fromkeys(COUNTERS, 0), "label": label, "config": config, "rep": 1,
                         **dict.fromkeys(("server_cpu_pct", "harness_cpu_pct", "server_cpu_ns_per_op",
                                          "alloc_bytes_per_op", "lat_p50_us", "lat_p99_us"), 0),
                         "window_s": 5.01, "in_msgs_per_s": 1000, "probe_on": probe,
                         "probe_iters": 500 if probe else 0, "cpu_model": "fixture CPU",
                         "server_cpus_allowed": "0-3", "harness_cpus_allowed": "8-15",
                         "args": {"traffic": "pub", "procs": "4", "servercpus": "0-7", "clientcpus": "8-15"}})
        path = self.root / "2026-11-23_fixture_headline.jsonl"
        for suffix in (".md", ".csv", "_machine.txt"):
            path.with_name(path.stem + suffix).write_text("fixture\n")
        return path, rows

    def test_default_matrix_size(self):
        self.assertEqual(sum(len(labels) * len(configs) * 10 for labels, configs in PLANS.values()), 7240)

    def test_complete_matrix_and_probe_controls_pass(self):
        path, rows = self.matrix()
        self.write_rows(path, rows)
        audit = Audit()
        check_matrix(audit, [path], 1, ["headline"])
        self.assertEqual(audit.errors, [])

    def test_manifest_layout_with_twins_tag_and_accounts(self):
        path = self.root / "2026-11-25_fixture_accounts-same4.jsonl"
        pairs = [("acct-reuse+rr", c) for c in ("stock", "stock-noprobe", "lockfree", "lockfree-noprobe")]
        path.with_name(path.stem + "_expected.tsv").write_text(
            "# reps=2 plan=accounts\n" + "".join(f"{l}\t{c}\n" for l, c in pairs))
        for suffix in (".md", ".csv", "_machine.txt"):
            path.with_name(path.stem + suffix).write_text("fixture\n")
        rows = []
        for (label, config), rep in itertools.product(pairs, (1, 2)):
            probe = not config.endswith("-noprobe")
            rows.append({**dict.fromkeys(COUNTERS, 0), "label": label, "config": config, "rep": rep,
                         **dict.fromkeys(("server_cpu_pct", "harness_cpu_pct", "server_cpu_ns_per_op",
                                          "alloc_bytes_per_op", "lat_p50_us", "lat_p99_us"), 0),
                         "window_s": 5.0, "in_msgs_per_s": 1000, "probe_on": probe,
                         "probe_iters": 500 if probe else 0, "cpu_model": "fixture CPU",
                         "server_cpus_allowed": "0-3", "harness_cpus_allowed": "8-15",
                         "accounts": [{"account": "A", "throughput": 900, "delivery_missing": 0, "req_errors": 0},
                                      {"account": "B", "throughput": 50, "delivery_missing": 0, "req_errors": 0}],
                         "args": {"traffic": "pub", "procs": "4", "servercpus": "0-7", "clientcpus": "8-15"}})
        self.write_rows(path, rows)
        audit = Audit()
        check_matrix(audit, [path], 10, ["accounts-same4"])
        self.assertEqual(audit.errors, [])
        rows[-1]["accounts"][1]["delivery_missing"] = 3
        del rows[0]
        self.write_rows(path, rows)
        audit = Audit()
        check_matrix(audit, [path], 10, ["accounts-same4"])
        self.assertTrue(any("missing trials" in x for x in audit.errors))
        self.assertTrue(any("account B: delivery_missing=3" in x for x in audit.errors))

    def test_duplicate_cannot_hide_missing_trial(self):
        path, rows = self.matrix()
        rows[-1] = rows[0].copy()
        self.write_rows(path, rows)
        audit = Audit()
        check_matrix(audit, [path], 1, ["headline"])
        self.assertTrue(any("missing trials" in x for x in audit.errors))
        self.assertTrue(any("duplicate" in x for x in audit.errors))

    def test_missing_counter_and_overlap_fail(self):
        path, rows = self.matrix()
        del rows[0]["probe_errors"]
        rows[1]["harness_cpus_allowed"] = "2-9"
        rows[2]["probe_stale"] = 1
        self.write_rows(path, rows)
        audit = Audit()
        check_matrix(audit, [path], 1, ["headline"])
        self.assertTrue(any("MISSING" in x for x in audit.errors))
        self.assertTrue(any("overlap" in x for x in audit.errors))
        self.assertTrue(any("probe_stale=1" in x for x in audit.errors))

    def test_profile_file_does_not_enter_measurements(self):
        path, rows = self.matrix()
        self.write_rows(path, rows)
        profile = path.with_name(path.stem + "_pprof.jsonl")
        profile.write_text("not measured JSON\n")
        audit = Audit()
        check_matrix(audit, [path, profile], 1, ["headline"])
        self.assertEqual(audit.errors, [])

    def test_invalid_json_is_reported(self):
        path, rows = self.matrix()
        self.write_rows(path, rows)
        with path.open("a") as f:
            f.write('{"partial":\n')
        audit = Audit()
        check_matrix(audit, [path], 1, ["headline"])
        self.assertTrue(any("invalid JSON" in x for x in audit.errors))

    def test_part_b_checks_full_errors_not_only_compact_rows(self):
        rows = []
        groups = [(f"phase-{n}", mode) for n in (5, 15, 8)
                  for mode in ("stock", "part-a-scan", "integrated-scan", "adaptive", "off")]
        groups += [("indexed-churn", mode) for mode in ("off", "integrated-scan", "dense", "trie")]
        for label, config in groups:
            row = {**dict.fromkeys(COUNTERS, 0), "label": label, "config": config, "rep": 0,
                   "probe_iters": 100, "in_msgs_per_s": 800000}
            rows.append(row)
            self.write_rows(self.root / f"{label}-0-{config}.json", [row])
        self.write_rows(self.root / "runs.jsonl", rows)
        (self.root / "pinning.json").write_text(json.dumps({"cpu_model": "fixture CPU",
            "server_cpus_pool": "0-7", "client_cpus": "8-15"}, indent=2))
        (self.root / "provenance.json").write_text(json.dumps(dict.fromkeys(
            ("go", "stock", "part_a", "harness", "integrated_head"), "fixture")))
        audit = Audit()
        check_part_b(audit, self.root, 1)
        self.assertEqual(audit.errors, [])
        rows[0]["req_errors"] = 1
        self.write_rows(self.root / "phase-5-0-stock.json", [rows[0]])
        audit = Audit()
        check_part_b(audit, self.root, 1)
        self.assertTrue(any("req_errors=1" in x for x in audit.errors))

    def test_benchmark_requires_all_cases_and_positive_metrics(self):
        lines = ["# Machine: fixture CPU\n"]
        for s, c, config in itertools.product((0, 1, 8), (0, 1000, 10000), ("stock", "lockfree")):
            lines.extend([f"BenchmarkCacheServerChurn/subscribers={s}/churn={c}/config={config}-8 2000000 500 ns/op 2 Mmsgs/s\n"] * 10)
            record = {"server_cpus_allowed": "0-7", "client_cpus_allowed": "8-15",
                      "server_gomaxprocs": 8, "client_gomaxprocs": 8,
                      "benchmark": f"BenchmarkCacheServerChurn/subscribers={s}/churn={c}/config={config}"}
            lines.extend(["# cache-bench " + json.dumps(record) + "\n"] * 10)
        lines.append("PASS\n")
        path = self.root / "bench_raw.txt"
        path.write_text("".join(lines))
        audit = Audit()
        check_benchmark(audit, path)
        self.assertEqual(audit.errors, [])
        path.write_text("".join(lines[1:]))
        audit = Audit()
        check_benchmark(audit, path)
        self.assertTrue(any("machine" in x for x in audit.errors))


if __name__ == "__main__":
    unittest.main()
