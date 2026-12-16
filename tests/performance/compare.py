"""Compare two k6 summary exports and emit a Markdown report."""

import argparse
import json
import sys
from pathlib import Path

Row = tuple[str, str, str, bool]

# (k6 metric, statistic, label, percentage)
ROWS: list[Row] = [
    ("http_reqs", "count", "HTTP requests", False),
    ("http_req_failed", "rate", "Failed requests", True),
    ("checks", "rate", "Checks", True),
    ("http_req_duration", "avg", "Avg duration (ms)", False),
    ("http_req_duration", "p(95)", "P95 duration (ms)", False),
    ("http_req_duration{name:health}", "p(95)", "P95 health (ms)", False),
    ("http_req_duration{name:users_list}", "p(95)", "P95 users list (ms)", False),
]


def _value(summary: dict, metric: str, stat: str) -> float | None:
    try:
        return float(summary["metrics"][metric]["values"][stat])
    except (KeyError, TypeError, ValueError):
        return None


def _format(value: float | None, percentage: bool) -> str:
    if value is None:
        return "n/a"
    if percentage:
        return f"{value * 100:.2f}%"
    return f"{value:.2f}"


def _delta(baseline: float | None, current: float | None, percentage: bool) -> str:
    if baseline is None or current is None:
        return "n/a"
    change = current - baseline
    if percentage:
        return f"{change * 100:+.2f} pp"
    if baseline == 0:
        return "n/a"
    return f"{change:+.2f} ({change / baseline:+.1%})"


def build_report(baseline_path: Path, current_path: Path) -> str:
    baseline = json.loads(baseline_path.read_text())
    current = json.loads(current_path.read_text())
    lines = [
        "| Metric | Baseline | Current | Delta |",
        "| --- | --- | --- | --- |",
    ]
    for metric, stat, label, percentage in ROWS:
        base = _value(baseline, metric, stat)
        curr = _value(current, metric, stat)
        lines.append(
            f"| {label} "
            f"| {_format(base, percentage)} "
            f"| {_format(curr, percentage)} "
            f"| {_delta(base, curr, percentage)} |"
        )
    return "\n".join(lines) + "\n"


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("baseline", type=Path)
    parser.add_argument("current", type=Path)
    parser.add_argument("--output", type=Path, default=None)
    args = parser.parse_args()
    report = build_report(args.baseline, args.current)
    if args.output is not None:
        args.output.write_text(report)
    sys.stdout.write(report)


if __name__ == "__main__":
    main()
