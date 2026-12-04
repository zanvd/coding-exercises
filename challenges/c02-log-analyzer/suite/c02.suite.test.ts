import { expect, test } from "vitest";

import { type Request, parseLine, readRequests, summarize } from "./c02.ts";

const T0 = Date.UTC(2026, 9, 21, 14, 0, 0);
const VALID = "2026-10-21T14:03:07Z GET /api/users 200 120ms";

function request({ seconds = 0, path = "/", status = 200, ms = 1, method = "GET" } = {}): Request {
  return { ts: new Date(T0 + seconds * 1000), method, path, status, ms };
}

test.each(["GET", "POST", "PUT", "PATCH", "DELETE"])("parseLine accepts %s", (method) => {
  expect(parseLine(`2026-10-21T14:03:07Z ${method} /x 200 1ms`)?.method).toBe(method);
});

test.each([
  // Field count.
  "2026-10-21T14:03:07Z GET /api/users 200",
  "2026-10-21T14:03:07Z GET /api/users 200 120ms extra",
  "2026-10-21T14:03:07Z GET /api/users 200 120 ms",
  "   ",
  // Methods are an exact, upper-case set.
  "2026-10-21T14:03:07Z get /api/users 200 120ms",
  "2026-10-21T14:03:07Z HEAD /api/users 200 120ms",
  "2026-10-21T14:03:07Z OPTIONS /api/users 200 120ms",
  // Timestamps.
  "2026-02-29T14:03:07Z GET /api/users 200 120ms",
  "2026-10-21T25:03:07Z GET /api/users 200 120ms",
  "2026-10-21T14:60:07Z GET /api/users 200 120ms",
  "yesterday GET /api/users 200 120ms",
  // Only the exact YYYY-MM-DDTHH:MM:SSZ shape is accepted.
  "2026-10-21t14:03:07z GET /api/users 200 120ms",
  "2026-1-21T14:03:07Z GET /api/users 200 120ms",
  "2026-10-21T4:03:07Z GET /api/users 200 120ms",
  "2026-10-21T14:03:07 GET /api/users 200 120ms",
  "2026-10-21T14:03:07+00:00 GET /api/users 200 120ms",
  "2026-10-21T14:03:07.5Z GET /api/users 200 120ms",
  "2026-10-21 GET /api/users 200 120ms",
  // Numbers use ASCII digits only.
  "٢٠٢٦-10-21T14:03:07Z GET /api/users 200 120ms",
  "2026-10-21T14:03:07Z GET /api/users ٢٠٠ 120ms",
  "2026-10-21T14:03:07Z GET /api/users 200 ١٢٠ms",
  "2026-10-21T14:03:07Z GET /api/users +200 120ms",
  // Status range and format.
  "2026-10-21T14:03:07Z GET /api/users 99 120ms",
  "2026-10-21T14:03:07Z GET /api/users 600 120ms",
  "2026-10-21T14:03:07Z GET /api/users -200 120ms",
  "2026-10-21T14:03:07Z GET /api/users 2xx 120ms",
  // Durations.
  "2026-10-21T14:03:07Z GET /api/users 200 -5ms",
  "2026-10-21T14:03:07Z GET /api/users 200 5",
  "2026-10-21T14:03:07Z GET /api/users 200 5.5ms",
  "2026-10-21T14:03:07Z GET /api/users 200 ms",
  "2026-10-21T14:03:07Z GET /api/users 200 5s",
  "2026-10-21T14:03:07Z GET /api/users 200 5msms",
])("parseLine(%j) is null", (line) => {
  expect(parseLine(line)).toBeNull();
});

test.each([
  ["100", "0ms"],
  ["599", "7ms"],
  ["302", "1234567ms"],
])("parseLine accepts status %s and duration %s", (status, ms) => {
  const parsed = parseLine(`2026-10-21T14:03:07Z GET /x ${status} ${ms}`);
  expect(parsed).not.toBeNull();
  expect(parsed?.status).toBe(Number(status));
  expect(parsed?.ms).toBe(Number(ms.slice(0, -2)));
});

test("the timestamp is UTC", () => {
  const parsed = parseLine("2024-02-29T23:59:59Z GET /x 200 1ms");
  expect(parsed?.ts).toEqual(new Date(Date.UTC(2024, 1, 29, 23, 59, 59)));
  expect(parsed?.ts.toISOString()).toBe("2024-02-29T23:59:59.000Z");
});

test.each([
  ["/api/users?", "/api/users"],
  ["/a?b=1?c=2", "/a"],
  ["/search?q=a%20b&page=2", "/search"],
  ["/", "/"],
])("parseLine drops the query string of %j", (raw, path) => {
  expect(parseLine(`2026-10-21T14:03:07Z GET ${raw} 200 1ms`)?.path).toBe(path);
});

test("parseLine never throws", () => {
  const rng = mulberry32(2);
  const fields = [...VALID.split(" "), "", "?", "ms", "0", "-1", "9".repeat(30), "2026-99-99T99:99:99Z", "\x00"];
  for (let round = 0; round < 2000; round++) {
    const count = randInt(rng, 0, 7);
    const line = Array.from({ length: count }, () => fields[randInt(rng, 0, fields.length - 1)]).join(" ");
    expect(() => parseLine(line), JSON.stringify(line)).not.toThrow();
  }
});

test("readRequests does not read ahead", () => {
  function* source() {
    yield VALID + "\n";
    yield "garbage\n";
    yield VALID + "\n";
    // Stands in for the rest of a huge file: reaching it means reading ahead.
    throw new Error("readRequests read ahead of what was asked for");
  }

  const it = readRequests(source());
  expect(it.next().value?.ms).toBe(120);
  expect(it.next().value?.ms).toBe(120);
});

test("readRequests accepts lines without newlines", () => {
  expect([...readRequests([VALID, "bad", VALID])]).toHaveLength(2);
});

test("summarize with no requests returns every key", () => {
  expect(summarize([])).toEqual({
    total: 0,
    byStatusClass: {},
    errorRate: 0,
    p95Ms: null,
    slowest: [],
    busiestMinute: null,
  });
});

test.each([
  [[42], 42],
  [descending(10), 10], // ceil(9.5) = 10
  [descending(20), 19], // ceil(19) = 19
  [descending(21), 20], // ceil(19.95) = 20
  [descending(100), 95],
  [[5, 1, 5, 1], 5],
])("p95 of %j is %i by nearest rank", (durations, p95) => {
  const requests = (function* () {
    for (const [i, ms] of durations.entries()) {
      yield request({ seconds: i, ms });
    }
  })();
  expect(summarize(requests).p95Ms).toBe(p95);
});

test("slowest ties keep input order", () => {
  const requests = [
    request({ seconds: 1, path: "/z", ms: 50 }),
    request({ seconds: 2, path: "/a", ms: 50 }),
    request({ seconds: 3, path: "/m", ms: 50 }),
    request({ seconds: 4, path: "/b", ms: 10 }),
  ];
  expect(summarize(requests.values(), { slowest: 3 }).slowest).toEqual(["/z", "/a", "/m"]);
});

test("slowest keeps repeated paths", () => {
  const requests = [
    request({ seconds: 1, path: "/x", ms: 9 }),
    request({ seconds: 2, path: "/y", ms: 1 }),
    request({ seconds: 3, path: "/x", ms: 8 }),
  ];
  expect(summarize(requests, { slowest: 2 }).slowest).toEqual(["/x", "/x"]);
});

test("slowest count variants", () => {
  const requests = [request({ seconds: 1, path: "/a", ms: 1 }), request({ seconds: 2, path: "/b", ms: 3 })];
  expect(summarize(requests, { slowest: 10 }).slowest).toEqual(["/b", "/a"]);
  expect(summarize(requests, { slowest: 0 }).slowest).toEqual([]);
  expect(summarize(requests).slowest).toEqual(["/b", "/a"]);
});

test("a busiest-minute tie goes to the earlier minute", () => {
  // The later minute appears first in the input.
  const requests = [125, 130, 5, 10].map((seconds) => request({ seconds }));
  expect(summarize(requests).busiestMinute).toEqual(["2026-10-21T14:00", 2]);
});

test("the busiest minute is zero-padded", () => {
  const ts = new Date(Date.UTC(2026, 0, 2, 3, 4, 5));
  expect(summarize([{ ts, method: "GET", path: "/", status: 200, ms: 1 }]).busiestMinute).toEqual([
    "2026-01-02T03:04",
    1,
  ]);
});

test("status classes and error rate", () => {
  const statuses = [101, 199, 204, 301, 404, 404, 500, 503, 599];
  const summary = summarize(statuses.map((status, i) => request({ seconds: i, status })));
  expect(summary.byStatusClass).toEqual({ "1xx": 2, "2xx": 1, "3xx": 1, "4xx": 2, "5xx": 3 });
  expect(summary.errorRate).toBe(0.333); // 4xx is not an error
});

test.each([
  [[500, 200, 200], 0.333],
  [[500, 500, 200], 0.667],
  [[404, 200], 0],
  [[500], 1],
])("error rate of %j is %d", (statuses, rate) => {
  const summary = summarize(statuses.map((status, i) => request({ seconds: i, status })));
  expect(summary.errorRate).toBe(rate);
});

/** Returns n down to 1. */
function descending(n: number): number[] {
  return Array.from({ length: n }, (_, i) => n - i);
}

/** Returns a seeded random number generator, so a failure can be reproduced. */
function mulberry32(seed: number): () => number {
  return () => {
    seed = (seed + 0x6d2b79f5) | 0;
    let t = Math.imul(seed ^ (seed >>> 15), seed | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 2 ** 32;
  };
}

/** Returns a random integer from lo to hi, both included. */
function randInt(rng: () => number, lo: number, hi: number): number {
  return lo + Math.floor(rng() * (hi - lo + 1));
}
