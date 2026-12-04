"""Suite tests for C2 — Log analyzer (challenges/c02-log-analyzer)."""

import random
from datetime import datetime, timedelta, timezone

import pytest

from c02 import Request, parse_line, read_requests, summarize

T0 = datetime(2026, 10, 21, 14, 0, 0, tzinfo=timezone.utc)
VALID = "2026-10-21T14:03:07Z GET /api/users 200 120ms"


def request(seconds=0, path="/", status=200, ms=1, method="GET"):
    ts = T0 + timedelta(seconds=seconds)
    return Request(ts=ts, method=method, path=path, status=status, ms=ms)


@pytest.mark.parametrize("method", ["GET", "POST", "PUT", "PATCH", "DELETE"])
def test_parse_line_accepts_every_method(method):
    parsed = parse_line(f"2026-10-21T14:03:07Z {method} /x 200 1ms")
    assert parsed is not None and parsed.method == method


@pytest.mark.parametrize(
    "line",
    [
        # Field count.
        "2026-10-21T14:03:07Z GET /api/users 200",
        "2026-10-21T14:03:07Z GET /api/users 200 120ms extra",
        "2026-10-21T14:03:07Z GET /api/users 200 120 ms",
        "   ",
        # Methods are an exact, upper-case set.
        "2026-10-21T14:03:07Z get /api/users 200 120ms",
        "2026-10-21T14:03:07Z HEAD /api/users 200 120ms",
        "2026-10-21T14:03:07Z OPTIONS /api/users 200 120ms",
        # Timestamps.
        "2026-02-29T14:03:07Z GET /api/users 200 120ms",
        "2026-10-21T25:03:07Z GET /api/users 200 120ms",
        "2026-10-21T14:60:07Z GET /api/users 200 120ms",
        "yesterday GET /api/users 200 120ms",
        # Only the exact YYYY-MM-DDTHH:MM:SSZ shape is accepted.
        "2026-10-21t14:03:07z GET /api/users 200 120ms",
        "2026-1-21T14:03:07Z GET /api/users 200 120ms",
        "2026-10-21T4:03:07Z GET /api/users 200 120ms",
        "2026-10-21T14:03:07 GET /api/users 200 120ms",
        "2026-10-21T14:03:07+00:00 GET /api/users 200 120ms",
        "2026-10-21T14:03:07.5Z GET /api/users 200 120ms",
        "2026-10-21 GET /api/users 200 120ms",
        # Numbers use ASCII digits only.
        "٢٠٢٦-10-21T14:03:07Z GET /api/users 200 120ms",
        "2026-10-21T14:03:07Z GET /api/users ٢٠٠ 120ms",
        "2026-10-21T14:03:07Z GET /api/users 200 ١٢٠ms",
        "2026-10-21T14:03:07Z GET /api/users +200 120ms",
        # Status range and format.
        "2026-10-21T14:03:07Z GET /api/users 99 120ms",
        "2026-10-21T14:03:07Z GET /api/users 600 120ms",
        "2026-10-21T14:03:07Z GET /api/users -200 120ms",
        "2026-10-21T14:03:07Z GET /api/users 2xx 120ms",
        # Durations.
        "2026-10-21T14:03:07Z GET /api/users 200 -5ms",
        "2026-10-21T14:03:07Z GET /api/users 200 5",
        "2026-10-21T14:03:07Z GET /api/users 200 5.5ms",
        "2026-10-21T14:03:07Z GET /api/users 200 ms",
        "2026-10-21T14:03:07Z GET /api/users 200 5s",
        "2026-10-21T14:03:07Z GET /api/users 200 5msms",
    ],
)
def test_parse_line_rejects_malformed(line):
    assert parse_line(line) is None


@pytest.mark.parametrize(
    ("status", "ms"),
    [("100", "0ms"), ("599", "7ms"), ("302", "1234567ms")],
)
def test_parse_line_boundaries(status, ms):
    parsed = parse_line(f"2026-10-21T14:03:07Z GET /x {status} {ms}")
    assert parsed is not None
    assert parsed.status == int(status) and parsed.ms == int(ms[:-2])
    assert type(parsed.status) is int and type(parsed.ms) is int


def test_parse_line_timestamp_is_utc():
    parsed = parse_line("2024-02-29T23:59:59Z GET /x 200 1ms")
    assert parsed.ts == datetime(2024, 2, 29, 23, 59, 59, tzinfo=timezone.utc)
    assert parsed.ts.utcoffset() == timedelta(0)


@pytest.mark.parametrize(
    ("raw", "path"),
    [
        ("/api/users?", "/api/users"),
        ("/a?b=1?c=2", "/a"),
        ("/search?q=a%20b&page=2", "/search"),
        ("/", "/"),
    ],
)
def test_parse_line_drops_query_strings(raw, path):
    assert parse_line(f"2026-10-21T14:03:07Z GET {raw} 200 1ms").path == path


def test_parse_line_never_raises():
    rng = random.Random(2)
    fields = VALID.split() + ["", "?", "ms", "0", "-1", "9" * 30, "2026-99-99T99:99:99Z", "\x00"]
    for _ in range(2000):
        line = " ".join(rng.choice(fields) for _ in range(rng.randint(0, 7)))
        parse_line(line)


def test_read_requests_does_not_read_ahead():
    def source():
        yield VALID + "\n"
        yield "garbage\n"
        yield VALID + "\n"
        # Stands in for the rest of a huge file: reaching it means reading ahead.
        raise AssertionError("read_requests read ahead of what was asked for")

    it = read_requests(source())
    assert next(it).ms == 120
    assert next(it).ms == 120


def test_read_requests_accepts_lines_without_newlines():
    assert len(list(read_requests([VALID, "bad", VALID]))) == 2


def test_summarize_empty_returns_every_key():
    assert summarize([]) == {
        "total": 0,
        "by_status_class": {},
        "error_rate": 0.0,
        "p95_ms": None,
        "slowest": [],
        "busiest_minute": None,
    }


@pytest.mark.parametrize(
    ("durations", "p95"),
    [
        ([42], 42),
        (list(range(10, 0, -1)), 10),  # ceil(9.5) = 10
        (list(range(20, 0, -1)), 19),  # ceil(19) = 19
        (list(range(21, 0, -1)), 20),  # ceil(19.95) = 20
        (list(range(100, 0, -1)), 95),
        ([5, 1, 5, 1], 5),
    ],
)
def test_p95_is_nearest_rank(durations, p95):
    requests = (request(seconds=i, ms=ms) for i, ms in enumerate(durations))
    assert summarize(requests)["p95_ms"] == p95


def test_slowest_ties_keep_input_order():
    requests = [
        request(1, "/z", ms=50),
        request(2, "/a", ms=50),
        request(3, "/m", ms=50),
        request(4, "/b", ms=10),
    ]
    assert summarize(iter(requests), slowest=3)["slowest"] == ["/z", "/a", "/m"]


def test_slowest_keeps_repeated_paths():
    requests = [request(1, "/x", ms=9), request(2, "/y", ms=1), request(3, "/x", ms=8)]
    assert summarize(requests, slowest=2)["slowest"] == ["/x", "/x"]


def test_slowest_count_variants():
    requests = [request(1, "/a", ms=1), request(2, "/b", ms=3)]
    assert summarize(requests, slowest=10)["slowest"] == ["/b", "/a"]
    assert summarize(requests, slowest=0)["slowest"] == []
    assert summarize(requests)["slowest"] == ["/b", "/a"]


def test_busiest_minute_tie_goes_to_the_earlier_minute():
    # The later minute appears first in the input.
    requests = [request(125), request(130), request(5), request(10)]
    assert summarize(requests)["busiest_minute"] == ("2026-10-21T14:00", 2)


def test_busiest_minute_is_zero_padded():
    ts = datetime(2026, 1, 2, 3, 4, 5, tzinfo=timezone.utc)
    requests = [Request(ts=ts, method="GET", path="/", status=200, ms=1)]
    assert summarize(requests)["busiest_minute"] == ("2026-01-02T03:04", 1)


def test_status_classes_and_error_rate():
    statuses = [101, 199, 204, 301, 404, 404, 500, 503, 599]
    summary = summarize(request(i, status=s) for i, s in enumerate(statuses))
    assert summary["by_status_class"] == {"1xx": 2, "2xx": 1, "3xx": 1, "4xx": 2, "5xx": 3}
    assert summary["error_rate"] == 0.333  # 4xx is not an error


@pytest.mark.parametrize(
    ("statuses", "rate"),
    [([500, 200, 200], 0.333), ([500, 500, 200], 0.667), ([404, 200], 0.0), ([500], 1.0)],
)
def test_error_rate_rounding(statuses, rate):
    summary = summarize(request(i, status=s) for i, s in enumerate(statuses))
    assert summary["error_rate"] == rate
    assert isinstance(summary["error_rate"], float)

