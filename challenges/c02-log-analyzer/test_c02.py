"""Tests for C2 — Log analyzer (challenges/c02-log-analyzer)."""

import io
from datetime import datetime, timezone

from c02 import Request, parse_line, read_requests, summarize

LOG = """\
2026-10-21T14:03:07Z GET /api/users 200 120ms
2026-10-21T14:03:15Z POST /api/orders 201 340ms
2026-10-21T14:03:59Z GET /api/users?id=7 404 15ms
this line is garbage
2026-10-21T14:04:02Z GET /health 200 2ms
2026-10-21T14:04:30Z DELETE /api/orders/9 500 910ms
2026-10-21T14:04:31Z GET /api/users 200 95ms
2026-10-21T14:04:45Z PATCH /api/users/7 200 340ms
2026-10-21T14:05:00Z FETCH /api/users 200 10ms
2026-10-21T14:05:01Z GET /api/report 503 1200ms
2026-10-21T14:05:09Z GET /api/users 200 abcms

2026-10-21T14:05:30Z GET /api/users 200 80ms
"""


def test_parse_line_valid():
    assert parse_line("2026-10-21T14:03:59Z GET /api/users?id=7 404 15ms") == Request(
        ts=datetime(2026, 10, 21, 14, 3, 59, tzinfo=timezone.utc),
        method="GET",
        path="/api/users",
        status=404,
        ms=15,
    )


def test_parse_line_rejects_malformed():
    assert parse_line("this line is garbage") is None
    assert parse_line("") is None
    assert (
        parse_line("2026-10-21T14:05:00Z FETCH /api/users 200 10ms") is None
    )  # unknown method
    assert (
        parse_line("2026-10-21T14:05:09Z GET /api/users 200 abcms") is None
    )  # bad duration
    assert (
        parse_line("2026-13-45T14:05:09Z GET /api/users 200 5ms") is None
    )  # impossible date
    assert (
        parse_line("2026-10-21T14:05:09Z GET /api/users 999 5ms") is None
    )  # bad status


def test_read_requests_is_lazy_and_skips_bad_lines():
    lines = io.StringIO(LOG)  # file-like: lines keep their "\n"
    it = read_requests(lines)
    assert iter(it) is it  # an iterator, not a list
    first = next(it)
    assert first.path == "/api/users" and first.ms == 120
    assert sum(1 for _ in it) == 8  # 9 valid lines in total


def test_summarize():
    s = summarize(read_requests(io.StringIO(LOG)), slowest=3)  # generator over file lines
    assert s["total"] == 9
    assert s["by_status_class"] == {"2xx": 6, "4xx": 1, "5xx": 2}
    assert s["error_rate"] == 0.222
    assert s["p95_ms"] == 1200
    assert s["slowest"] == ["/api/report", "/api/orders/9", "/api/orders"]
    assert s["busiest_minute"] == ("2026-10-21T14:04", 4)


def test_summarize_empty():
    s = summarize(iter([]))
    assert s["total"] == 0
    assert s["p95_ms"] is None
    assert s["busiest_minute"] is None
