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

    def test_table_of_contents(self):
        toc = self.out.split("## Contents")[1].split("## Summary")[0]
        self.assertIn("- [Summary](#summary)", toc)
        self.assertIn("- [Cluster health after the run](#cluster-health-after-the-run)", toc)
        self.assertNotIn("[Contents]", toc)
        self.assertNotIn("$toc", self.out)

    def test_toc_anchors(self):
        md = "## A b\n### x.y\n```\n## not a heading\n```\n### x.y\n"
        self.assertEqual(rr.render_toc(md), "- [A b](#a-b)\n  - [x.y](#xy)\n  - [x.y](#xy-1)")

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
        self.assertIn("| lab | 2026-11-30T13:00:00Z | r1 |\n\n## Contents", out)

    def test_run_specific_query_parts_match(self):
        old = "min(min_over_time(longhorn_volume_state{pvc='kbench-a', state='attached'}[918s]))"
        new = "min(min_over_time(longhorn_volume_state{pvc='kbench-b', state='attached'}[923s]))"
        self.assertEqual(rr.query_key(old), rr.query_key(new))
        self.assertNotEqual(rr.query_key("rate(x[5m])"), rr.query_key("rate(x[10m])"))

    def test_run_sized_go_duration_windows_match(self):
        for old, new in [("[1m25s]", "[1m31s]"), ("[85s]", "[1m31s]"), ("[1h0m5s]", "[59m59s]")]:
            with self.subTest(old=old, new=new):
                self.assertEqual(rr.query_key(f"rate(x{old})"), rr.query_key(f"rate(x{new})"))

    def test_parameter_windows_stay_distinct(self):
        # zero-second windows are suite parameters, not run-sized
        for a, b in [("[5m0s]", "[10m0s]"), ("[5m0s]", "[1m25s]"), ("[1h0m0s]", "[5m]")]:
            with self.subTest(a=a, b=b):
                self.assertNotEqual(rr.query_key(f"rate(x{a})"), rr.query_key(f"rate(x{b})"))
        self.assertEqual(rr.query_key("rate(x[5m0s])"), "rate(x[5m0s])")

    def test_subquery_windows(self):
        # run-sized range matches; the resolution and zero-second ranges stay distinct
        key = lambda w: rr.query_key(f"avg_over_time((sum(x))[{w}])")
        self.assertEqual(key("330s:30s"), key("334s:30s"))
        self.assertEqual(key("1m25s:30s"), key("5m34s:30s"))
        self.assertNotEqual(key("330s:30s"), key("330s:1m"))
        self.assertEqual(key("5m0s:30s"), "avg_over_time((sum(x))[5m0s:30s])")
        self.assertEqual(key("5m:30s"), "avg_over_time((sum(x))[5m:30s])")

    def test_signed(self):
        self.assertEqual(rr.signed(-0.0001, 3), "0.000")
        self.assertEqual(rr.signed(0.25, 2), "+0.25")
        self.assertEqual(rr.signed(-0.25, 2), "-0.25")


def fio_job(name, rw, iops, bw_bytes, mean_ns, p99_ns):
    idle = {"total_ios": 0}
    busy = {"total_ios": 10, "iops": iops, "bw_bytes": bw_bytes, "lat_ns": {"mean": mean_ns},
            "clat_ns": {"percentile": {"99.000000": p99_ns}}}
    return {"jobname": name, "job options": {"bs": "4K", "iodepth": "32", "numjobs": "4"},
            "read": busy if rw == "read" else idle, "write": busy if rw == "write" else idle}


class FioTest(unittest.TestCase):
    """storage-kbench: one fio summary table per case, above the raw stdout."""

    def setUp(self):
        fio = lambda job: {"fio version": "fio-3.42", "jobs": [job], "disk_util": [{"name": "sdd", "util": 99.94}]}
        case = {"CaseName": "kbench pod pvc", "State": "PASS", "CmdResults": [
            {"Cmd": "cat read.json", "Stdout": fio(fio_job("rand-read-iops", "read", 16868.4, 69093429, 7585920, 20578304))},
            {"Cmd": "cat write.json", "Stdout": fio(fio_job("rand-write-lat", "write", 2391.2, 9793536, 416130, 1122304))},
            {"Cmd": "echo hi", "Stdout": "not fio"},
        ]}
        self.case = case
        self.out = rr.render_case(case)

    def test_one_row_per_busy_direction(self):
        self.assertEqual(self.out.count("**fio summary**"), 1)
        self.assertIn("| rand-read-iops | read | 4K / 32 / 4 | 16868 | 65.89 MiB/s | 7.59 ms | 20.58 ms | sdd 99.9% |", self.out)
        self.assertIn("| rand-write-lat | write | 4K / 32 / 4 | 2391 | 9.34 MiB/s | 0.42 ms | 1.12 ms | sdd 99.9% |", self.out)
        self.assertNotIn("| rand-read-iops | write |", self.out)

    def test_summary_before_raw_output(self):
        self.assertLess(self.out.index("**fio summary**"), self.out.index("<details><summary>stdout"))

    def test_compare_with_previous(self):
        prev = {("rand-read-iops", "read"): ["rand-read-iops", "read", "-", 20000.0, 50.0, 10.0, None, "-"]}
        out = rr.render_fio(self.case["CmdResults"], prev)
        self.assertIn("| 16868 (20000, -15.66%) | 65.89 MiB/s (50.00 MiB/s, +31.79%) | 7.59 ms (10.00 ms, -24.14%) | 20.58 ms (not measured) |", out)
        self.assertIn("| 2391 (not measured) |", out)
        self.assertIn("Metric cells: value in this run (previous run, change).", out)

    def test_no_fio_no_table(self):
        self.assertEqual(rr.render_fio([{"Stdout": "plain"}, {"Stdout": {"jobs": []}}]), "")


def perfdash(op, p50, p90, p99):
    return {"version": "v1", "dataItems": [{"data": {"Perc50": p50, "Perc90": p90, "Perc99": p99},
                                            "labels": {"Operation": op}, "unit": "ms"}]}


class PerfdashTest(unittest.TestCase):
    """etcd-benchmark: one latency table per case, from --report-perfdash JSON."""

    CMDS = [
        {"Cmd": "benchmark --conns 1 --clients 1 put --total 10000", "Stdout": perfdash("PUT", 0.675, 1.1875, 1.8953)},
        {"Cmd": "benchmark --conns 1 --clients 1 range k --consistency l", "Stdout": perfdash("RANGE", 0.1289, 0.1853, 0.4674)},
        {"Cmd": "benchmark --conns 100 --clients 500 range k --consistency s", "Stdout": perfdash("RANGE", 2.5813, 8.8674, 31.7973)},
        {"Cmd": "etcdctl check perf", "Stdout": "PASS"},
    ]

    def test_rows_named_from_command(self):
        out = rr.render_perfdash(self.CMDS)
        self.assertEqual(out.count("**etcd benchmark summary**"), 1)
        self.assertIn("| put, 1 client | 0.68 ms | 1.19 ms | 1.90 ms |", out)
        self.assertIn("| range (linearizable), 1 client | 0.13 ms | 0.19 ms | 0.47 ms |", out)
        self.assertIn("| range (serializable), 500 clients | 2.58 ms | 8.87 ms | 31.80 ms |", out)

    def test_compare_with_previous(self):
        prev = rr.perfdash_index([{"Cmd": self.CMDS[0]["Cmd"], "Stdout": perfdash("PUT", 0.5, 1.0, 2.0)}])
        out = rr.render_perfdash(self.CMDS, prev)
        self.assertIn("| put, 1 client | 0.68 ms (0.50 ms, +35.00%) | 1.19 ms (1.00 ms, +18.75%) | 1.90 ms (2.00 ms, -5.24%) |", out)
        self.assertIn("| range (linearizable), 1 client | 0.13 ms (not measured) |", out)
        self.assertIn("Metric cells: value in this run (previous run, change).", out)

    def test_in_case_before_raw_output(self):
        out = rr.render_case({"CaseName": "etcd benchmark (serial)", "State": "PASS", "CmdResults": self.CMDS})
        self.assertLess(out.index("**etcd benchmark summary**"), out.index("<details><summary>stdout"))

    def test_other_output_is_ignored(self):
        self.assertEqual(rr.render_perfdash([{"Cmd": "x", "Stdout": {"dataItems": [{"data": {"Perc50": "?"}}]}},
                                             {"Cmd": "y", "Stdout": "text"}]), "")


NETPERF_STREAM = ("MIGRATED TCP STREAM TEST from 0.0.0.0 ...\nTHROUGHPUT=1245.14\nTHROUGHPUT_UNITS=10^6bits/s\n"
                  "LOCAL_SEND_CALLS=1519978\nREMOTE_RECV_CALLS=1301040\nLOCAL_TRANSPORT_RETRANS=6\n")
NETPERF_RR = ("MIGRATED UDP REQUEST/RESPONSE TEST ...\nTHROUGHPUT=44654.21\nTHROUGHPUT_UNITS=Trans/s\nMIN_LATENCY=13\n"
              "MEAN_LATENCY=22.32\nP50_LATENCY=20\nP90_LATENCY=25\nP99_LATENCY=44\nMAX_LATENCY=10993\n"
              "LOCAL_TRANSPORT_RETRANS=-1\n")


def iperf3(protocol, streams, blksize, sent_bps, received_bps, retransmits=None, lost=None, jitter=None):
    end = {"sum_sent": {"bits_per_second": sent_bps}, "sum_received": {"bits_per_second": received_bps},
           "cpu_utilization_percent": {"host_total": 98.589, "remote_total": 64.016}}
    if retransmits is not None:
        end["sum_sent"]["retransmits"] = retransmits
    if lost is not None:
        end["sum"] = {"lost_percent": lost, "jitter_ms": jitter}
    return {"start": {"test_start": {"protocol": protocol, "num_streams": streams, "blksize": blksize, "duration": 10}},
            "end": end}


class NetworkSummaryTest(unittest.TestCase):
    """network-benchmark: one summary table per case, from netperf -k output or iperf3 -J JSON."""

    STREAM = {"Cmd": "netperf -s 2 -H 10.52.0.64 -l 10 -t TCP_STREAM -- -k THROUGHPUT -m 1024 -P 42424",
              "Stdout": NETPERF_STREAM}
    RR = {"Cmd": "netperf -s 2 -H 10.52.0.72 -l 10 -t UDP_RR -- -k THROUGHPUT -r 1024,1024 -P 42424",
          "Stdout": NETPERF_RR}

    def test_netperf_stream(self):
        out = rr.render_network([{"Cmd": "netserver -d -4", "Stdout": ""}, self.STREAM])
        self.assertEqual(out.count("**network summary**"), 1)
        for row in ("| Test length | 10 s |", "| Message size (bytes) | 1024 |", "| Throughput | 1245.14 Mbit/s |",
                    "| Send calls/s | 151998 |", "| Receive calls/s | 130104 |", "| Retransmissions | 6 |"):
            self.assertIn(row, out)

    def test_netperf_rr_skips_unmeasured_retransmissions(self):
        out = rr.render_network([self.RR])
        for row in ("| Message size (bytes) | 1024,1024 |", "| Throughput | 44654.21 trans/s |",
                    "| Latency p50 | 20 µs |", "| Latency p99 | 44 µs |", "| Latency mean | 22.32 µs |",
                    "| Latency max | 10993 µs |"):
            self.assertIn(row, out)
        self.assertNotIn("Retransmissions", out)  # netperf prints -1 when it cannot measure them

    def test_calls_per_second_compare_across_test_lengths(self):
        longer = dict(self.STREAM, Cmd=self.STREAM["Cmd"].replace("-l 10", "-l 60"),
                      Stdout=NETPERF_STREAM.replace("1519978", "9119868"))  # same rate over 60 s
        out = rr.render_network([longer], rr.network_index([self.STREAM]))
        self.assertIn("| Test length | 60 s (10 s) |", out)
        self.assertIn("| Send calls/s | 151998 (151998, 0.00%) |", out)

    def test_iperf3_tcp(self):
        out = rr.render_network([{"Cmd": "iperf3 -c x -J", "Stdout": iperf3("TCP", 1, 1024, 1184919790.05, 1184913500.22, 49)}])
        for row in ("| Protocol / streams | TCP / 1 |", "| Message size (bytes) | 1024 |", "| Duration | 10 s |",
                    "| Throughput sent | 1184.92 Mbit/s |", "| Throughput received | 1184.91 Mbit/s |",
                    "| Retransmissions | 49 |", "| CPU, client | 98.59% |", "| CPU, server | 64.02% |"):
            self.assertIn(row, out)
        self.assertNotIn("Datagrams lost", out)

    def test_iperf3_udp(self):
        out = rr.render_network([{"Cmd": "iperf3 -c x -J -u", "Stdout": iperf3("UDP", 1, 1024, 1391950344.13, 1384095492.65,
                                                                            lost=0.5637, jitter=0.0041)}])
        self.assertIn("| Datagrams lost | 0.56% |", out)
        self.assertIn("| Jitter | 0.004 ms |", out)
        self.assertNotIn("Retransmissions", out)

    def test_compare_settings_and_values(self):
        prev = rr.network_index([{"Stdout": iperf3("TCP", 1, 1024, 1e9, 1e9, 49)}])
        out = rr.render_network([{"Stdout": iperf3("TCP", 4, 131072, 4e9, 4e9, 100)}], prev)
        self.assertIn("| Protocol / streams | TCP / 4 (TCP / 1) |", out)
        self.assertIn("| Message size (bytes) | 131072 (1024) |", out)
        self.assertIn("| Throughput sent | 4000.00 Mbit/s (1000.00 Mbit/s, +300.00%) |", out)
        self.assertIn("Rows without a number show the test settings.", out)

    def test_row_missing_in_previous(self):
        out = rr.render_network([self.STREAM], rr.network_index([self.RR]))
        self.assertIn("| Send calls/s | 151998 (not measured) |", out)

    def test_in_case_before_raw_output(self):
        out = rr.render_case({"CaseName": "netperf TCP_STREAM", "State": "PASS", "CmdResults": [self.STREAM]})
        self.assertLess(out.index("**network summary**"), out.index("<details><summary>stdout"))

    def test_other_output_is_ignored(self):
        # an iperf3 run that failed before printing JSON, and unrelated output
        self.assertEqual(rr.render_network([{"Cmd": "iperf3 -c x -J -u", "Stdout": ""},
                                            {"Cmd": "x", "Stdout": {"error": "block size invalid"}},
                                            {"Cmd": "y", "Stdout": "PASS"}]), "")


if __name__ == "__main__":
    unittest.main()
