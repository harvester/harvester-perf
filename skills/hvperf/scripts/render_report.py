#!/usr/bin/env python3
"""Render `hvperf run -o json` output as a markdown report skeleton.

Usage:
    render_report.py RESULTS_JSON --cluster NAME [--template FILE] > report.md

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


def render_samples(metric):
    samples = metric.get("Samples") or []
    if not samples:
        return "_No samples returned._"
    rows = []
    for s in samples:
        labels = ", ".join(f"{k}={v}" for k, v in sorted((s.get("metric") or {}).items()))
        value = (s.get("value") or [None, "-"])[1]
        rows.append([labels or "-", value])
    return table(["Labels", "Value"], rows)


def render_case(case):
    parts = [f"### {case['CaseName']}", "",
             f"Result: {STATE_ICON.get(case.get('State'), case.get('State'))} | Duration: {duration(case)}"]
    if case.get("State") == "SKIP" and case.get("Err"):
        parts.append(f"\nSkipped: {case['Err']}")
    for c in case.get("CapacityResults") or []:
        parts.append("\n" + table(["Resource", "Max healthy", "Stop reason", "Cleanup error"],
                                  [[c.get("Resource"), c.get("Max"), c.get("Err") or "-", c.get("CleanupErr") or "-"]]))
    for k in case.get("K8sResourceResults") or []:
        data = sorted((k.get("Data") or {}).items())
        parts.append(f"\n**{k.get('Resource')}/{k.get('Subject')}**\n\n" + table(["Attribute", "Value"], data))
    for m in case.get("MetricResults") or []:
        parts.append(f"\nQuery: `{m.get('Query')}`\n\n" + render_samples(m))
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


def render_suites(results):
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
        parts.append("\n\n".join(render_case(c) for c in cases) if cases else "_No test cases were executed._")
        sections.append("\n".join(parts))
    return "\n\n".join(sections)


def render(results, cluster, template, now=None):
    now = now or datetime.now(timezone.utc)
    run_ids = sorted({s.get("RunID", "") for s in results if s.get("RunID")})
    return string.Template(template).safe_substitute(
        cluster=cluster,
        timestamp=now.strftime("%Y-%m-%dT%H:%M:%SZ"),
        run_id=", ".join(run_ids) or "-",
        summary=render_summary(results),
        failures=render_failures(results),
        suites=render_suites(results),
    )


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("results", help="path to `hvperf run -o json` output, or - for stdin")
    parser.add_argument("--cluster", required=True, help="cluster name for the report header")
    parser.add_argument("--template", default=DEFAULT_TEMPLATE, type=Path)
    args = parser.parse_args()

    raw = sys.stdin.read() if args.results == "-" else Path(args.results).read_text()
    results = json.loads(raw)
    if not isinstance(results, list):
        sys.exit("expected a JSON array of suite results from `hvperf run -o json`")
    sys.stdout.write(render(results, args.cluster, args.template.read_text()))


if __name__ == "__main__":
    main()
