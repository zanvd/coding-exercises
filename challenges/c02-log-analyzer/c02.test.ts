import { expect, test } from "vitest";

import { parseLine, readRequests, summarize } from "./c02.ts";

const LOG = `2026-10-21T14:03:07Z GET /api/users 200 120ms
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
`;

/** Splits text into lines that keep their "\n", as a file's lines do. */
function fileLines(text: string): string[] {
  return text.split(/(?<=\n)/);
}

test("parseLine of a valid line", () => {
  expect(parseLine("2026-10-21T14:03:59Z GET /api/users?id=7 404 15ms")).toEqual({
    ts: new Date(Date.UTC(2026, 9, 21, 14, 3, 59)),
    method: "GET",
    path: "/api/users",
    status: 404,
    ms: 15,
  });
});

test.each([
  ["this line is garbage"],
  [""],
  ["2026-10-21T14:05:00Z FETCH /api/users 200 10ms"], // unknown method
  ["2026-10-21T14:05:09Z GET /api/users 200 abcms"], // bad duration
  ["2026-13-45T14:05:09Z GET /api/users 200 5ms"], // impossible date
  ["2026-10-21T14:05:09Z GET /api/users 999 5ms"], // bad status
])("parseLine(%j) is null", (line) => {
  expect(parseLine(line)).toBeNull();
});

test("readRequests is lazy and skips bad lines", () => {
  const it = readRequests(fileLines(LOG));
  expect(it[Symbol.iterator]()).toBe(it); // an iterator, not an array
  const first = it.next();
  expect(first.done).toBe(false);
  expect(first.value).toMatchObject({ path: "/api/users", ms: 120 });
  expect([...it]).toHaveLength(8); // 9 valid lines in total
});

test("summarize", () => {
  const s = summarize(readRequests(fileLines(LOG)), { slowest: 3 }); // a generator over file lines
  expect(s.total).toBe(9);
  expect(s.byStatusClass).toEqual({ "2xx": 6, "4xx": 1, "5xx": 2 });
  expect(s.errorRate).toBe(0.222);
  expect(s.p95Ms).toBe(1200);
  expect(s.slowest).toEqual(["/api/report", "/api/orders/9", "/api/orders"]);
  expect(s.busiestMinute).toEqual(["2026-10-21T14:04", 4]);
});

test("summarize with no requests", () => {
  const s = summarize([].values());
  expect(s.total).toBe(0);
  expect(s.p95Ms).toBeNull();
  expect(s.busiestMinute).toBeNull();
});
