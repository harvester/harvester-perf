"""Run: python3 -m unittest discover -s skills/hvperf/scripts"""

import json
import unittest
from datetime import datetime, timezone
from pathlib import Path

import render_report as rr

HERE = Path(__file__).resolve().parent
NOW = datetime(2026, 11, 30, 13, 0, 0, tzinfo=timezone.utc)


class RenderTest(unittest.TestCase):
    def setUp(self):
        results = json.loads((HERE / "testdata" / "results.json").read_text())
        self.out = rr.render(results, "lab", rr.DEFAULT_TEMPLATE.read_text(), NOW)

    def test_header(self):
        self.assertIn("# hvperf report: lab", self.out)
        self.assertIn("| lab | 2026-11-30T13:00:00Z | abc12 |", self.out)

    def test_summary_counts(self):
        self.assertIn("| etcd-benchmark | **ERROR** | 1 | 1 | 1 | 3 |", self.out)
        self.assertIn("| density | **ERROR** | 0 | 1 | 0 | 1 |", self.out)

    def test_failures_by_level(self):
        for row in [
            "| density | - | suite | - | image import failed \\| retry |",
            "| etcd-benchmark | metrics | metric query | `etcd_disk_wal_fsync_duration_seconds` | query timed out |",
            "| density | ramp | capacity cleanup | virtualmachines.kubevirt.io | vm-3 stuck |",
        ]:
            self.assertIn(row, self.out)

    def test_skip_is_not_a_failure(self):
        failures = self.out.split("## Failures")[1].split("### Skipped cases")[0]
        self.assertNotIn("etcd-expose-metrics", failures)
        self.assertIn("| etcd-benchmark | metrics-exposed | etcd-expose-metrics is not enabled |", self.out)

    def test_case_details(self):
        self.assertIn("Result: PASS | Duration: 1m05s", self.out)
        self.assertIn("Result: SKIP | Duration: -", self.out)
        self.assertIn('"p99": 0.012', self.out)
        self.assertIn("| virtualmachines.kubevirt.io | 40 | batch 50 timed out | vm-3 stuck |", self.out)
        self.assertEqual(self.out.count("<!-- interpretation -->"), 4)


if __name__ == "__main__":
    unittest.main()
