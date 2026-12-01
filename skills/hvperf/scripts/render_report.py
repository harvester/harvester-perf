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
            m, alloc, (previous or {}).get(m.get("Query")), previous is not None))
        for w in m.get("Warnings") or []:
            parts.append(f"\n> Warning: {w}")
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


def index_previous(results):
    """Map (suite, case) to {query text or ("k8s", resource, subject): result}."""
    out = {}
    for suite in results:
        for case in suite.get("Results") or []:
            entry = out.setdefault((suite["Name"], case["CaseName"]), {})
            for m in case.get("MetricResults") or []:
                entry[m.get("Query")] = m
            for k in case.get("K8sResourceResults") or []:
                entry[("k8s", k.get("Resource"), k.get("Subject"))] = k.get("Data") or {}
    return out


def render(results, cluster, template, now=None, previous=None, previous_name=None):
    """previous: the previous run's results, to add Previous and Change columns."""
    now = now or datetime.now(timezone.utc)
    run_ids = sorted({s.get("RunID", "") for s in results if s.get("RunID")})
    return string.Template(template).safe_substitute(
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
    )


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
