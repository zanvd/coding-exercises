"""C2 — Log analyzer.

Parse HTTP access-log lines into Request objects and summarize them.
"""

from dataclasses import dataclass
from datetime import datetime
from typing import Iterable, Iterator


@dataclass(frozen=True)
class Request:
    ts: datetime
    method: str
    path: str
    status: int
    ms: int


def parse_line(line: str) -> Request | None:
    """Parse one log line, returning None for any malformed line."""
    raise NotImplementedError("implement parse_line")


def read_requests(lines: Iterable[str]) -> Iterator[Request]:
    """Yield valid requests lazily, skipping malformed lines."""
    raise NotImplementedError("implement read_requests")


def summarize(requests: Iterable[Request], *, slowest: int = 3) -> dict:
    """Return totals, status classes, error rate, p95, slowest paths and busiest minute."""
    raise NotImplementedError("implement summarize")
