"""C2 — Log analyzer: reference solution."""

import math
import re
from collections import Counter
from dataclasses import dataclass
from datetime import datetime, timezone
from typing import Iterable, Iterator

_METHODS = {"GET", "POST", "PUT", "PATCH", "DELETE"}
_TIMESTAMP = re.compile(r"[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z")
_STATUS = re.compile(r"[0-9]+")
_DURATION = re.compile(r"[0-9]+ms")


@dataclass(frozen=True)
class Request:
    ts: datetime
    method: str
    path: str
    status: int
    ms: int


def parse_line(line: str) -> Request | None:
    """Parse one log line, returning None for any malformed line."""
    fields = line.split()
    if len(fields) != 5:
        return None

    timestamp, method, path, status_text, duration_text = fields
    if method not in _METHODS:
        return None
    # strptime alone is too lenient: it ignores case, accepts one-digit fields and
    # non-ASCII digits, so the shape is checked first.
    if not _TIMESTAMP.fullmatch(timestamp):
        return None
    if not _STATUS.fullmatch(status_text) or not _DURATION.fullmatch(duration_text):
        return None

    try:
        ts = datetime.strptime(timestamp, "%Y-%m-%dT%H:%M:%SZ").replace(
            tzinfo=timezone.utc
        )
        status = int(status_text)
        ms = int(duration_text[:-2])
    except (TypeError, ValueError):
        return None

    if not 100 <= status <= 599:
        return None

    return Request(
        ts=ts,
        method=method,
        path=path.split("?", 1)[0],
        status=status,
        ms=ms,
    )


def read_requests(lines: Iterable[str]) -> Iterator[Request]:
    """Yield valid requests lazily, skipping malformed lines."""
    for line in lines:
        request = parse_line(line)
        if request is not None:
            yield request


def summarize(requests: Iterable[Request], *, slowest: int = 3) -> dict:
    """Return totals, status classes, error rate, p95, slowest paths and busiest minute."""
    total = 0
    status_classes: Counter[str] = Counter()
    durations: list[int] = []
    slow: list[tuple[int, int, str]] = []
    minutes: Counter[str] = Counter()

    for index, request in enumerate(requests):
        total += 1
        status_classes[f"{request.status // 100}xx"] += 1
        durations.append(request.ms)
        slow.append((request.ms, index, request.path))
        minutes[request.ts.strftime("%Y-%m-%dT%H:%M")] += 1

    error_rate = round(status_classes.get("5xx", 0) / total, 3) if total else 0.0
    if total == 0:
        return {
            "total": 0,
            "by_status_class": {},
            "error_rate": 0.0,
            "p95_ms": None,
            "slowest": [],
            "busiest_minute": None,
        }

    durations.sort()
    p95 = durations[math.ceil(0.95 * total) - 1]
    slow.sort(key=lambda item: (-item[0], item[1]))
    busiest = min(minutes.items(), key=lambda item: (-item[1], item[0]))[0]

    return {
        "total": total,
        "by_status_class": dict(status_classes),
        "error_rate": error_rate,
        "p95_ms": p95,
        "slowest": [path for _, _, path in slow[:slowest]],
        "busiest_minute": (busiest, minutes[busiest]),
    }
