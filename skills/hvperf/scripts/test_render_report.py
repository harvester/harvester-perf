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


def sample(value, **labels):
    return {"metric": labels, "value": [0, str(value)]}


FOOTPRINT = [{"Name": "system-footprint", "RunID": "r1", "Results": [
    {"CaseName": "usage", "State": "PASS", "MetricResults": [
        {"Query": 'sum by (namespace, node) (rate(container_cpu_usage_seconds_total{}[5m]))',
         "Samples": [sample(0.5, namespace="a", node="n1"), sample(0.0042, namespace="b", node="n1")]},
        {"Query": "sum by (namespace, node) (container_memory_working_set_bytes{})",
         "Samples": [sample(2 * 2**30, namespace="a", node="n1"), sample(2**30, namespace="b", node="n1")]},
        {"Query": "node_memory_MemTotal_bytes * on(instance) group_left(nodename) node_uname_info",
         "Samples": [sample(8 * 2**30, nodename="n1")]},
        {"Query": "rate(etcd_disk_wal_write_bytes_total[5m])", "Samples": [sample(1234.5)]},
        {"Query": "longhorn_instance_manager_cpu_usage_millicpu", "Samples": [sample(250)]},
    ]},
    {"CaseName": "allocatable", "State": "PASS", "MetricResults": [
        {"Query": 'kube_node_status_allocatable{resource="cpu"}',
         "Samples": [sample(10, node="n1", resource="cpu")]},
        {"Query": 'kube_node_status_allocatable{resource="memory"}',
         "Samples": [sample(12 * 2**30, node="n1", resource="memory")]},
    ]},
]}]


class FootprintUnitsTest(unittest.TestCase):
    def setUp(self):
        self.out = rr.render(FOOTPRINT, "lab", rr.DEFAULT_TEMPLATE.read_text(), NOW)

    def test_cpu_in_cores_with_percent_and_total(self):
        # One small value moves the whole Value column to 3 places; the
        # percent column has no value under 0.01, so it stays at 2.
        self.assertIn("| namespace=a, node=n1 | 0.500 cores | 5.00% |", self.out)
        self.assertIn("| namespace=b, node=n1 | 0.004 cores | 0.04% |", self.out)
        self.assertIn("| **Total** node=n1 | 0.504 cores | 5.04% |", self.out)

    def test_memory_in_gib_with_percent_and_total(self):
        self.assertIn("| namespace=a, node=n1 | 2.00 GiB | 16.67% |", self.out)
        self.assertIn("| **Total** node=n1 | 3.00 GiB | 25.00% |", self.out)

    def test_host_memory_matches_nodename(self):
        self.assertIn("| nodename=n1 | 8.00 GiB | 66.67% |", self.out)

    def test_allocatable_has_no_percent_column(self):
        self.assertIn("| node=n1, resource=cpu | 10.00 cores |", self.out)

    def test_other_metrics_stay_raw(self):
        self.assertIn("| - | 1234.5 |", self.out)
        self.assertIn("| - | 250 |", self.out)

    def test_no_percent_without_allocatable(self):
        out = rr.render_samples({"Query": "container_memory_working_set_bytes",
                                 "Samples": [sample(2**30, namespace="a")]})
        self.assertEqual(out, "| Labels | Value |\n|---|---|\n| namespace=a | 1.00 GiB |")

    def test_places_per_column(self):
        self.assertEqual(rr.places([0.5, 1.25]), 2)
        self.assertEqual(rr.places([0.5, 0.004]), 3)
        self.assertEqual(rr.places([0.0, 0.5]), 2)  # exact zero does not force 3
        self.assertEqual(rr.places([]), 2)

    def test_non_numeric_value_stays_raw(self):
        out = rr.render_samples({"Query": "container_memory_working_set_bytes",
                                 "Samples": [{"metric": {}, "value": [0, "oops"]}]})
        self.assertIn("| - | oops |", out)


class CompareTest(unittest.TestCase):
    """--previous adds Previous and Change columns, matched by query text."""

    def previous(self):
        prev = json.loads(json.dumps(FOOTPRINT))
        usage = prev[0]["Results"][0]["MetricResults"]
        usage[0]["Samples"] = [sample(0.25, namespace="a", node="n1"),
                               sample(0.0042, namespace="b", node="n1"),
                               sample(0.1, namespace="gone", node="n1")]
        usage[1]["Query"] = "an older query text"
        return prev

    def setUp(self):
        self.out = rr.render(FOOTPRINT, "lab", rr.DEFAULT_TEMPLATE.read_text(), NOW,
                             previous=self.previous(), previous_name="hvperf-lab-old")

    def test_header_names_previous_run(self):
        self.assertIn("Compared with the previous run: `hvperf-lab-old` (Run ID r1).", self.out)

    def test_previous_and_change_columns(self):
        self.assertIn("| Labels | Value | % of allocatable | Previous | Change |", self.out)
        self.assertIn("| namespace=a, node=n1 | 0.500 cores | 5.00% | 0.250 cores | +0.25 cores |", self.out)

    def test_zero_change_has_no_sign(self):
        self.assertIn("| namespace=b, node=n1 | 0.004 cores | 0.04% | 0.004 cores | 0.00 cores |", self.out)

    def test_row_only_in_previous_is_kept(self):
        self.assertIn("| namespace=gone, node=n1 | not measured | - | 0.100 cores | - |", self.out)

    def test_totals_compared(self):
        self.assertIn("| **Total** node=n1 | 0.504 cores | 5.04% | 0.354 cores | +0.15 cores |", self.out)

    def test_changed_query_is_flagged(self):
        self.assertIn("_Not in the previous run: the query is new or its text changed._", self.out)

    def test_raw_metrics_get_previous_only(self):
        self.assertIn("| Labels | Value | Previous |", self.out)
        self.assertIn("| - | 1234.5 | 1234.5 |", self.out)

    def test_no_previous_means_no_comparison(self):
        out = rr.render(FOOTPRINT, "lab", rr.DEFAULT_TEMPLATE.read_text(), NOW)
        self.assertNotIn("Previous", out)
        self.assertNotIn("$comparison", out)
        self.assertIn("| lab | 2026-11-30T13:00:00Z | r1 |\n\n## Summary", out)

    def test_signed(self):
        self.assertEqual(rr.signed(-0.0001, 3), "0.000")
        self.assertEqual(rr.signed(0.25, 2), "+0.25")
        self.assertEqual(rr.signed(-0.25, 2), "-0.25")


if __name__ == "__main__":
    unittest.main()
