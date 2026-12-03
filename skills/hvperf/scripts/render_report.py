#!/usr/bin/env python3
"""Render `hvperf run -o json` output as a markdown report skeleton.

Usage:
    render_report.py RESULTS_JSON --cluster NAME [--previous PREV_JSON] [--template FILE] > report.md

The script builds the deterministic parts of the report: the summary table, the
failures section and one section per suite with its parameters and per-case
tables. It leaves an `<!-- interpretation -->` marker under each case for the
agent to replace with a plain-language reading of the results.

Python 3.8+ standard library only. Tests: python3 -m unittest discover -s scripts
"""

import argparse
import json
import re
import string
import sys
from datetime import datetime, timezone
from pathlib import Path

DEFAULT_TEMPLATE = Path(__file__).resolve().parent.parent / "assets" / "report-template.md"
STATE_ICON = {"PASS": "PASS", "ERROR": "**ERROR**", "SKIP": "SKIP", "UNKNOWN": "**UNKNOWN**"}
ZERO_TIME = "0001-01-01T00:00:00Z"


def parse_time(value):
    """Parse a Go RFC 3339 timestamp, which may carry nanoseconds."""
    if not value or value == ZERO_TIME:
        return None
    value = value.replace("Z", "+00:00")
    # Go trims trailing zeros (1-9 fractional digits); Python before 3.11 needs
    # exactly 3 or 6.
    value = re.sub(r"\.(\d+)", lambda m: "." + (m.group(1) + "000000")[:6], value)
    return datetime.fromisoformat(value)


def duration(case):
    start, end = parse_time(case.get("DateTimeStart")), parse_time(case.get("DateTimeEnd"))
    if not start or not end:
        return "-"
    seconds = int((end - start).total_seconds())
    minutes, seconds = divmod(seconds, 60)
    return f"{minutes}m{seconds:02d}s" if minutes else f"{seconds}s"


def cell(value):
    """Make a value safe for a single markdown table cell."""
    text = str(value).strip().replace("|", "\\|")
    return "<br>".join(line for line in text.splitlines() if line.strip()) or "-"


def table(headers, rows):
    lines = ["| " + " | ".join(headers) + " |", "|" + "---|" * len(headers)]
    lines += ["| " + " | ".join(cell(v) for v in row) + " |" for row in rows]
    return "\n".join(lines)


def details(summary, body, lang=""):
    return f"<details><summary>{summary}</summary>\n\n```{lang}\n{body.rstrip()}\n```\n\n</details>"


def case_errors(case):
    """Return (level, subject, message) for every error in a case, per DEVELOPMENT.md."""
    errors = []
    if case.get("Err") and case.get("State") != "SKIP":
        errors.append(("case", case["CaseName"], case["Err"]))
    for c in case.get("CapacityResults") or []:
        if c.get("CleanupErr"):
            errors.append(("capacity cleanup", c.get("Resource", ""), c["CleanupErr"]))
    for c in case.get("CmdResults") or []:
        if c.get("Err"):
            errors.append(("command", f"`{c.get('Cmd', '')}` on {c.get('Node') or '-'}", c["Err"]))
    for m in case.get("MetricResults") or []:
        if m.get("Err"):
            errors.append(("metric query", f"`{m.get('Query', '')}`", m["Err"]))
    for p in case.get("PodLogResults") or []:
        if p.get("Err"):
            errors.append(("pod logs", p.get("Subject", ""), p["Err"]))
    for k in case.get("K8sResourceResults") or []:
        if k.get("Err"):
            errors.append(("k8s resource", f"{k.get('Resource', '')}/{k.get('Subject', '')}", k["Err"]))
    return errors


def render_summary(results):
    rows = []
    for suite in results:
        cases = suite.get("Results") or []
        count = lambda s: sum(1 for c in cases if c.get("State") == s)
        state = "**ERROR**" if suite.get("Err") or count("ERROR") or count("UNKNOWN") else "PASS"
        rows.append([suite["Name"], state, count("PASS"), count("ERROR"), count("SKIP"), len(cases)])
    return table(["Suite", "Result", "Passed", "Errored", "Skipped", "Total"], rows)


def render_failures(results):
    rows, skipped = [], []
    for suite in results:
        if suite.get("Err"):
            rows.append([suite["Name"], "-", "suite", "-", suite["Err"]])
        for case in suite.get("Results") or []:
            for level, subject, message in case_errors(case):
                rows.append([suite["Name"], case["CaseName"], level, subject, message])
            if case.get("State") == "SKIP":
                skipped.append([suite["Name"], case["CaseName"], case.get("Err") or "-"])
    out = table(["Suite", "Case", "Level", "Subject", "Error"], rows) if rows else "No errors."
    if skipped:
        out += "\n\n### Skipped cases\n\n" + table(["Suite", "Case", "Reason"], skipped)
    return out


ALLOCATABLE_METRIC = "kube_node_status_allocatable"
# kind -> (query pattern, divisor, unit). `_bytes\b` skips counters like `_bytes_total`.
UNITS = {
    "memory": (re.compile(r'_bytes\b|resource="memory"'), 2 ** 30, "GiB"),
    "cpu": (re.compile(r'container_cpu_usage_seconds_total|resource="cpu"'), 1, "cores"),
}


def resource_kind(query):
    """Return "memory" or "cpu" if the query measures that resource, else None."""
    return next((k for k, (rx, _, _) in UNITS.items() if rx.search(query or "")), None)


def places(values):
    """Decimal places for one table column: 2, or 3 if 2 would show any
    non-zero value as 0.00. One precision per column keeps values comparable."""
    return 3 if any(v and float(f"{v:.2f}") == 0 for v in values) else 2


def allocatable(results):
    """Map (node, "cpu"|"memory") to the node's allocatable amount, from any
    kube_node_status_allocatable query in the results."""
    out = {}
    for suite in results:
        for case in suite.get("Results") or []:
            for m in case.get("MetricResults") or []:
                if ALLOCATABLE_METRIC not in (m.get("Query") or ""):
                    continue
                for s in m.get("Samples") or []:
                    labels = s.get("metric") or {}
                    try:
                        out[(labels["node"], labels["resource"])] = float(s["value"][1])
                    except (KeyError, IndexError, TypeError, ValueError):
                        pass
    return out


def sample_value(sample):
    return (sample.get("value") or [None, "-"])[1]


def label_text(sample):
    return ", ".join(f"{k}={v}" for k, v in sorted((sample.get("metric") or {}).items())) or "-"


def numeric_entries(samples):
    """Return [(label, node, value)] with a **Total** row per node for
    per-namespace queries, or None if any value is not a number."""
    try:
        values = [float(sample_value(x)) for x in samples]
    except ValueError:
        return None
    entries, totals = [], {}
    for x, value in zip(samples, values):
        labels = x.get("metric") or {}
        node = labels.get("node") or labels.get("nodename", "-")
        entries.append((label_text(x), node, value))
        totals[node] = totals.get(node, 0) + value
    if len(samples) > 1 and all("namespace" in (x.get("metric") or {}) for x in samples):
        entries += [(f"**Total** node={node}", node, v) for node, v in sorted(totals.items())]
    return entries


NOT_MEASURED = "not measured"


def signed(value, digits):
    """Signed change; a change that rounds to zero prints unsigned, not -0.000."""
    text = f"{value:+.{digits}f}"
    return text[1:] if float(text) == 0 else text


def render_samples(metric, alloc=None, previous=None, compare=False):
    """Render one query's samples. With compare=True, add the previous run's
    value (from `previous`, the same query in the previous run) and the change."""
    samples = metric.get("Samples") or []
    prev_samples = (previous or {}).get("Samples") or []
    note = "\n\n_Not in the previous run: the query is new or its text changed._" if compare and previous is None else ""
    compare = compare and previous is not None
    if not samples and not prev_samples:
        return "_No samples returned._" + note
    query = metric.get("Query") or ""
    kind = resource_kind(query)
    entries = numeric_entries(samples)
    prev_entries = numeric_entries(prev_samples) if compare else []

    if not kind or entries is None or prev_entries is None:
        headers, rows = ["Labels", "Value"], [[label_text(x), sample_value(x)] for x in samples]
        if compare:
            prev = {label_text(x): sample_value(x) for x in prev_samples}
            headers.append("Previous")
            for row in rows:
                row.append(prev.get(row[0], NOT_MEASURED))
        return (table(headers, rows) if rows else "_No samples returned._") + note

    _, divisor, unit = UNITS[kind]
    alloc = alloc or {}
    show_pct = ALLOCATABLE_METRIC not in query and any(k == kind for _, k in alloc)
    current = {label: (node, v / divisor) for label, node, v in entries}
    prev = {label: v / divisor for label, _, v in prev_entries}
    # Rows that only the previous run has go last, so a vanished namespace shows.
    labels = [label for label, _, _ in entries] + [label for label in prev if label not in current]

    vp = places([v for _, v in current.values()] + list(prev.values()))
    changes = {label: current[label][1] - prev[label] for label in labels if label in current and label in prev}
    cp = places(changes.values())
    pcts = {label: 100 * v * divisor / alloc[(node, kind)]
            for label, (node, v) in current.items() if alloc.get((node, kind))}
    pp = places(pcts.values())

    rows = []
    for label in labels:
        row = [label, f"{current[label][1]:.{vp}f} {unit}" if label in current else NOT_MEASURED]
        if show_pct:
            row.append(f"{pcts[label]:.{pp}f}%" if label in pcts else "-")
        if compare:
            row.append(f"{prev[label]:.{vp}f} {unit}" if label in prev else NOT_MEASURED)
            row.append(f"{signed(changes[label], cp)} {unit}" if label in changes else "-")
        rows.append(row)
    headers = ["Labels", "Value"] + (["% of allocatable"] if show_pct else []) + (["Previous", "Change"] if compare else [])
    return table(headers, rows) + note


def fio_rows(stdout):
    """Return one [test, rw, IOPS, MiB/s, mean ms, p99 ms, disk util] row per
    job direction that did I/O, from fio `--output-format=json` (kbench), or
    [] if stdout is not fio JSON."""
    if not isinstance(stdout, dict) or "fio version" not in stdout:
        return []
    util = ", ".join(f"{d.get('name')} {d.get('util', 0):.1f}%" for d in stdout.get("disk_util") or []) or "-"
    rows = []
    for job in stdout.get("jobs") or []:
        opts = job.get("job options") or {}
        shape = f"{opts.get('bs', '-')} / {opts.get('iodepth', '-')} / {opts.get('numjobs', '-')}"
        for rw in ("read", "write", "trim"):
            x = job.get(rw) or {}
            if not x.get("total_ios"):
                continue
            p99 = ((x.get("clat_ns") or {}).get("percentile") or {}).get("99.000000")
            rows.append([job.get("jobname", "-"), rw, shape, x.get("iops", 0), x.get("bw_bytes", 0) / 2 ** 20,
                         (x.get("lat_ns") or {}).get("mean", 0) / 1e6, None if p99 is None else p99 / 1e6, util])
    return rows


def fio_index(cmds):
    """Map (test, direction) to its fio row, for comparison with another run."""
    return {(r[0], r[1]): r for c in cmds for r in fio_rows(c.get("Stdout"))}


def render_fio(cmds, previous=None):
    """One summary table for all fio outputs in a case, or "" if there are none.
    previous: fio_index() of the previous run's case; each metric cell then
    shows "value (previous, change %)"."""
    rows = [r for c in cmds for r in fio_rows(c.get("Stdout"))]
    if not rows:
        return ""
    # Column precision per places(); IOPS is a count, so no decimals.
    fmt = {i: places([r[i] for r in rows if r[i] is not None]) for i in (4, 5, 6)}
    fmt[3] = 0
    units = {3: "", 4: " MiB/s", 5: " ms", 6: " ms"}

    def metric(r, i):
        if r[i] is None:
            return "-"
        old = None if previous is None else (previous.get((r[0], r[1])) or [None] * 8)[i]
        return compare_cell(r[i], old, fmt[i], units[i], previous is not None)

    out = [[r[0], r[1], r[2]] + [metric(r, i) for i in (3, 4, 5, 6)] + [r[7]] for r in rows]
    return "\n**fio summary**\n\n" + table(
        ["Test", "Direction", "Block size / iodepth / jobs", "IOPS", "Bandwidth", "Mean latency",
         "p99 completion latency", "Disk util"], out) + (COMPARE_NOTE if previous is not None else "")


COMPARE_NOTE = "\n\nMetric cells: value in this run (previous run, change)."


def compare_cell(value, old, digits, unit, compare):
    """"value", or with compare=True "value (previous, change %)"."""
    text = f"{value:.{digits}f}{unit}"
    if not compare:
        return text
    if old is None:
        return f"{text} ({NOT_MEASURED})"
    change = f", {signed(100 * (value - old) / old, 2)}%" if old else ""
    return f"{text} ({old:.{digits}f}{unit}{change})"


PERCENTILES = ("Perc50", "Perc90", "Perc99")
CONSISTENCY = {"l": "linearizable", "s": "serializable"}


def perfdash_rows(cmd, stdout):
    """Return one [test, unit, p50, p90, p99] row per data item of etcd
    benchmark `--report-perfdash` JSON, or [] if stdout is not that format.
    The test name comes from the command: the operation, the range
    consistency, and the client count."""
    if not isinstance(stdout, dict) or not isinstance(stdout.get("dataItems"), list):
        return []
    consistency = re.search(r"--consistency[ =](\w+)", cmd or "")
    clients = re.search(r"--clients[ =](\d+)", cmd or "")
    rows = []
    for item in stdout["dataItems"]:
        data = item.get("data") or {}
        if not all(isinstance(data.get(k), (int, float)) for k in PERCENTILES):
            continue
        name = ((item.get("labels") or {}).get("Operation") or "-").lower()
        if consistency:
            name += f" ({CONSISTENCY.get(consistency.group(1), consistency.group(1))})"
        if clients:
            name += f", {clients.group(1)} client" + ("s" if clients.group(1) != "1" else "")
        rows.append([name, item.get("unit") or ""] + [float(data[k]) for k in PERCENTILES])
    return rows


def perfdash_index(cmds):
    """Map test name to its perfdash row, for comparison with another run."""
    return {r[0]: r for c in cmds for r in perfdash_rows(c.get("Cmd"), c.get("Stdout"))}


def render_perfdash(cmds, previous=None):
    """One latency table for all etcd benchmark outputs in a case, or "" if
    there are none. previous: perfdash_index() of the previous run's case."""
    rows = [r for c in cmds for r in perfdash_rows(c.get("Cmd"), c.get("Stdout"))]
    if not rows:
        return ""
    digits = {i: places([r[i] for r in rows]) for i in (2, 3, 4)}
    out = []
    for r in rows:
        old = None if previous is None else previous.get(r[0])
        unit = f" {r[1]}" if r[1] else ""
        out.append([r[0]] + [compare_cell(r[i], None if old is None else old[i], digits[i], unit, previous is not None)
                             for i in (2, 3, 4)])
    return "\n**etcd benchmark summary**\n\n" + table(["Test", "p50", "p90", "p99"], out) + (
        COMPARE_NOTE if previous is not None else "")


NETPERF_UNITS = {"10^6bits/s": " Mbit/s", "Trans/s": " trans/s"}
# (key, label, decimals): netperf prints percentiles and the maximum in whole µs.
NETPERF_LATENCY = (("P50_LATENCY", "Latency p50", 0), ("P90_LATENCY", "Latency p90", 0),
                   ("P99_LATENCY", "Latency p99", 0), ("MEAN_LATENCY", "Latency mean", 2),
                   ("MAX_LATENCY", "Latency max", 0))
# Call counts grow with the test length, so they are shown per second to stay
# comparable between runs of different lengths.
NETPERF_CALLS = (("LOCAL_SEND_CALLS", "Send calls/s"), ("REMOTE_RECV_CALLS", "Receive calls/s"))


def netperf_rows(cmd, stdout):
    """Return [label, value, unit, digits] rows from netperf `-k` KEY=VALUE
    output, or [] if stdout is not that format. Text rows (digits None) show
    the test shape, so a reader sees when two runs used different settings."""
    if not isinstance(stdout, str) or "THROUGHPUT=" not in stdout:
        return []
    kv = dict(re.findall(r"^(\w+)=(\S+)$", stdout, re.M))
    length = re.search(r"\s-l (\d+)", cmd or "")
    size = re.search(r"\s-[mr] (\S+)", cmd or "")
    rows = [["Test length", f"{length.group(1)} s" if length else "-", "", None],
            ["Message size (bytes)", size.group(1) if size else "-", "", None],
            ["Throughput", float(kv["THROUGHPUT"]), NETPERF_UNITS.get(kv.get("THROUGHPUT_UNITS"), ""), 2]]
    rows += [[label, float(kv[k]), " µs", digits] for k, label, digits in NETPERF_LATENCY if k in kv]
    if length and int(length.group(1)) > 0:
        rows += [[label, float(kv[k]) / int(length.group(1)), "", 0] for k, label in NETPERF_CALLS if k in kv]
    # netperf prints -1 for a value it could not measure, e.g. UDP retransmissions.
    if float(kv.get("LOCAL_TRANSPORT_RETRANS", -1)) >= 0:
        rows.append(["Retransmissions", float(kv["LOCAL_TRANSPORT_RETRANS"]), "", 0])
    return rows


def iperf3_rows(stdout):
    """Return [label, value, unit, digits] rows from iperf3 `-J` output, or []
    if stdout is not iperf3 JSON with an end summary."""
    if not isinstance(stdout, dict) or not isinstance(stdout.get("end"), dict):
        return []
    start = (stdout.get("start") or {}).get("test_start") or {}
    end = stdout["end"]
    sent, received, total = end.get("sum_sent") or {}, end.get("sum_received") or {}, end.get("sum") or {}
    cpu = end.get("cpu_utilization_percent") or {}
    rows = [["Protocol / streams", f"{start.get('protocol', '-')} / {start.get('num_streams', '-')}", "", None],
            ["Message size (bytes)", str(start.get("blksize", "-")), "", None],
            ["Duration", f"{start.get('duration', '-')} s", "", None]]
    for label, value, unit, digits in (
            ("Throughput sent", sent.get("bits_per_second"), " Mbit/s", 2),
            ("Throughput received", received.get("bits_per_second"), " Mbit/s", 2),
            ("Retransmissions", sent.get("retransmits"), "", 0),
            ("Datagrams lost", total.get("lost_percent"), "%", 2),
            ("Jitter", total.get("jitter_ms"), " ms", 3),
            ("CPU, client", cpu.get("host_total"), "%", 2),
            ("CPU, server", cpu.get("remote_total"), "%", 2)):
        if isinstance(value, (int, float)):
            rows.append([label, value / 1e6 if unit == " Mbit/s" else float(value), unit, digits])
    return rows


def network_rows(cmds):
    return [r for c in cmds for r in netperf_rows(c.get("Cmd"), c.get("Stdout")) + iperf3_rows(c.get("Stdout"))]


def network_index(cmds):
    """Map row label to its network row, for comparison with another run."""
    return {r[0]: r for r in network_rows(cmds)}


def render_network(cmds, previous=None):
    """One summary table for the netperf or iperf3 output in a case, or "" if
    there is none. previous: network_index() of the previous run's case."""
    rows = network_rows(cmds)
    if not rows:
        return ""
    out = []
    for label, value, unit, digits in rows:
        old = None if previous is None else (previous.get(label) or [None, None])[1]
        if digits is None:
            text = value if previous is None else f"{value} ({NOT_MEASURED if old is None else old})"
        else:
            text = compare_cell(value, old if isinstance(old, (int, float)) else None, digits, unit, previous is not None)
        out.append([label, text])
    note = "\n\nCells: value in this run (previous run, change). Rows without a number show the test settings." \
        if previous is not None else ""
    return "\n**network summary**\n\n" + table(["Metric", "Value"], out) + note


def render_case(case, alloc=None, previous=None):
    """previous maps query text to the same case's metric in the previous run,
    or is None when there is no comparison."""
    parts = [f"### {case['CaseName']}", "",
             f"Result: {STATE_ICON.get(case.get('State'), case.get('State'))} | Duration: {duration(case)}"]
    if case.get("State") == "SKIP" and case.get("Err"):
        parts.append(f"\nSkipped: {case['Err']}")
    for c in case.get("CapacityResults") or []:
        parts.append("\n" + table(["Resource", "Max healthy", "Stop reason", "Cleanup error"],
                                  [[c.get("Resource"), c.get("Max"), c.get("Err") or "-", c.get("CleanupErr") or "-"]]))
    for k in case.get("K8sResourceResults") or []:
        data = sorted((k.get("Data") or {}).items())
        headers = ["Attribute", "Value"]
        if previous is not None:
            old = previous.get(("k8s", k.get("Resource"), k.get("Subject")), {})
            headers.append("Previous")
            data = [[a, v, old.get(a, NOT_MEASURED)] for a, v in data]
        parts.append(f"\n**{k.get('Resource')}/{k.get('Subject')}**\n\n" + table(headers, data))
    for m in case.get("MetricResults") or []:
        parts.append(f"\nQuery: `{m.get('Query')}`\n\n" + render_samples(
            m, alloc, (previous or {}).get(query_key(m.get("Query"))), previous is not None))
        for w in m.get("Warnings") or []:
            parts.append(f"\n> Warning: {w}")
    fio = render_fio(case.get("CmdResults") or [], None if previous is None else previous.get("fio", {}))
    if fio:
        parts.append(fio)
    perfdash = render_perfdash(case.get("CmdResults") or [], None if previous is None else previous.get("perfdash", {}))
    if perfdash:
        parts.append(perfdash)
    network = render_network(case.get("CmdResults") or [], None if previous is None else previous.get("network", {}))
    if network:
        parts.append(network)
    for c in case.get("CmdResults") or []:
        stdout = c.get("Stdout")
        body = json.dumps(stdout, indent=2) if isinstance(stdout, (dict, list)) else str(stdout or "")
        parts.append(f"\nCommand on {c.get('Node') or '-'}: `{c.get('Cmd')}`")
        if body.strip():
            parts.append("\n" + details("stdout", body, "json" if isinstance(stdout, (dict, list)) else ""))
        if (c.get("Stderr") or "").strip():
            parts.append("\n" + details("stderr", c["Stderr"]))
    for p in case.get("PodLogResults") or []:
        if (p.get("Logs") or "").strip():
            parts.append("\n" + details(f"logs: {p.get('Subject')}", p["Logs"]))
    parts.append("\n<!-- interpretation -->")
    return "\n".join(parts)


def render_suites(results, alloc=None, previous=None):
    sections = []
    for suite in results:
        parts = [f"## {suite['Name']}", ""]
        params = [[p.get("Key"), p.get("Value")] for p in suite.get("Params") or []]
        if params:
            parts.append(details("Parameters", "\n".join(f"{k}={v}" for k, v in params)))
            parts.append("")
        if suite.get("Err"):
            parts.append(f"> **Suite error:** {suite['Err']}\n")
        cases = suite.get("Results") or []
        parts.append("\n\n".join(
            render_case(c, alloc, None if previous is None else previous.get((suite["Name"], c["CaseName"]), {}))
            for c in cases) if cases else "_No test cases were executed._")
        sections.append("\n".join(parts))
    return "\n\n".join(sections)


# Parts of a query that hvperf derives from the run itself: the PVC it created
# and a range window sized to the run's duration, e.g. [918s] or, in Go's
# duration format, [1m25s]. A window with zero seconds, such as [5m0s] or [5m],
# is a suite parameter and stays as it is. A run-sized window that happens to
# be a whole minute is then not matched, which only drops one comparison.
# In a subquery such as [334s:30s], only the range is run-sized; the
# resolution after the colon is a suite parameter and stays.
RUN_SPECIFIC = [
    (re.compile(r"\bpvc=(['\"])[^'\"]*\1"), "pvc=<run>"),
    (re.compile(r"\[(?:\d+h)?(?:\d+m)?(?!0s[\]:])\d+s(?=[\]:])"), "[<run>"),
]


def query_key(query):
    """Query text with run-specific parts replaced, so the same query matches
    across runs. Windows like [5m] are suite parameters and stay as they are."""
    for rx, repl in RUN_SPECIFIC:
        query = rx.sub(repl, query or "")
    return query


def index_previous(results):
    """Map (suite, case) to {query_key(query) or ("k8s", resource, subject)
    or "fio" or "perfdash" or "network": result}."""
    out = {}
    for suite in results:
        for case in suite.get("Results") or []:
            entry = out.setdefault((suite["Name"], case["CaseName"]), {})
            for m in case.get("MetricResults") or []:
                entry[query_key(m.get("Query"))] = m
            for k in case.get("K8sResourceResults") or []:
                entry[("k8s", k.get("Resource"), k.get("Subject"))] = k.get("Data") or {}
            if fio_index(case.get("CmdResults") or []):
                entry["fio"] = fio_index(case.get("CmdResults") or [])
            if perfdash_index(case.get("CmdResults") or []):
                entry["perfdash"] = perfdash_index(case.get("CmdResults") or [])
            if network_index(case.get("CmdResults") or []):
                entry["network"] = network_index(case.get("CmdResults") or [])
    return out


def anchor(heading, seen):
    """GitHub's anchor for a heading: lower case, punctuation dropped, spaces
    to hyphens, and -1, -2, ... for repeats."""
    slug = re.sub(r"[^\w\- ]", "", heading.strip().lower()).replace(" ", "-")
    n = seen.get(slug, 0)
    seen[slug] = n + 1
    return f"{slug}-{n}" if n else slug


def render_toc(markdown):
    """Bulleted links to every ## and ### heading outside code fences, except
    the Contents heading itself."""
    lines, seen, fenced = [], {}, False
    for line in markdown.splitlines():
        if line.startswith("```"):
            fenced = not fenced
        m = None if fenced else re.match(r"(#{2,3}) (.+)", line)
        if m and m.group(2).strip() != "Contents":
            indent = "  " * (len(m.group(1)) - 2)
            lines.append(f"{indent}- [{m.group(2).strip()}](#{anchor(m.group(2), seen)})")
    return "\n".join(lines)


def render(results, cluster, template, now=None, previous=None, previous_name=None):
    """previous: the previous run's results, to add Previous and Change columns."""
    now = now or datetime.now(timezone.utc)
    run_ids = sorted({s.get("RunID", "") for s in results if s.get("RunID")})
    body = string.Template(template).safe_substitute(
        cluster=cluster,
        timestamp=now.strftime("%Y-%m-%dT%H:%M:%SZ"),
        run_id=", ".join(run_ids) or "-",
        summary=render_summary(results),
        failures=render_failures(results),
        suites=render_suites(results, allocatable(results),
                             None if previous is None else index_previous(previous)),
        comparison="" if previous is None else
        f"Compared with the previous run: `{previous_name or '-'}` (Run ID "
        f"{', '.join(sorted({s.get('RunID', '') for s in previous if s.get('RunID')})) or '-'}).\n\n",
        toc="$toc",
    )
    return body.replace("$toc", render_toc(body), 1)


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("results", help="path to `hvperf run -o json` output, or - for stdin")
    parser.add_argument("--cluster", required=True, help="cluster name for the report header")
    parser.add_argument("--template", default=DEFAULT_TEMPLATE, type=Path)
    parser.add_argument("--previous", type=Path,
                        help="previous run's `hvperf run -o json` output, to add Previous and Change columns")
    args = parser.parse_args()

    raw = sys.stdin.read() if args.results == "-" else Path(args.results).read_text()
    results = load_results(raw)
    if args.previous and not args.previous.is_file():
        sys.exit(f"--previous: {args.previous} is not a file")
    previous = load_results(args.previous.read_text()) if args.previous else None
    name = args.previous.parent.name if args.previous else None
    sys.stdout.write(render(results, args.cluster, args.template.read_text(), previous=previous, previous_name=name))


def load_results(raw):
    results = json.loads(raw)
    if not isinstance(results, list):
        sys.exit("expected a JSON array of suite results from `hvperf run -o json`")
    return results


if __name__ == "__main__":
    main()
