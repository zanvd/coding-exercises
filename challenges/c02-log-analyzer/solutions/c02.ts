/** C2 — Log analyzer: reference solution. */

/** One parsed log line. */
export interface Request {
  readonly ts: Date;
  readonly method: string;
  readonly path: string;
  readonly status: number;
  readonly ms: number;
}

/** What summarize() returns. */
export interface Summary {
  total: number;
  byStatusClass: Record<string, number>;
  errorRate: number;
  p95Ms: number | null;
  slowest: string[];
  busiestMinute: [string, number] | null;
}

const METHODS = new Set(["GET", "POST", "PUT", "PATCH", "DELETE"]);
const TIMESTAMP = /^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$/;
const STATUS = /^[0-9]+$/;
const DURATION = /^[0-9]+ms$/;

/** Parses one log line, returning null for any malformed line. */
export function parseLine(line: string): Request | null {
  const fields = line.split(/\s+/).filter((field) => field !== "");
  if (fields.length !== 5) {
    return null;
  }

  const [timestamp, method, path, statusText, durationText] = fields;
  if (!METHODS.has(method) || !TIMESTAMP.test(timestamp)) {
    return null;
  }
  if (!STATUS.test(statusText) || !DURATION.test(durationText)) {
    return null;
  }

  // Date rolls an impossible date such as February 30 over into the next month, so the timestamp must survive a
  // round trip.
  const ts = new Date(timestamp);
  if (Number.isNaN(ts.getTime()) || ts.toISOString() !== timestamp.replace("Z", ".000Z")) {
    return null;
  }

  const status = Number(statusText);
  if (status < 100 || status > 599) {
    return null;
  }

  return { ts, method, path: path.split("?", 1)[0], status, ms: Number(durationText.slice(0, -2)) };
}

/** Yields valid requests lazily, skipping malformed lines. */
export function* readRequests(lines: Iterable<string>): Generator<Request> {
  for (const line of lines) {
    const request = parseLine(line);
    if (request !== null) {
      yield request;
    }
  }
}

/** Returns totals, status classes, error rate, p95, slowest paths and busiest minute. */
export function summarize(requests: Iterable<Request>, { slowest = 3 }: { slowest?: number } = {}): Summary {
  const byStatusClass: Record<string, number> = {};
  const durations: number[] = [];
  const slow: { ms: number; path: string }[] = [];
  const minutes = new Map<string, number>();

  for (const request of requests) {
    const statusClass = `${Math.floor(request.status / 100)}xx`;
    byStatusClass[statusClass] = (byStatusClass[statusClass] ?? 0) + 1;
    durations.push(request.ms);
    slow.push({ ms: request.ms, path: request.path });
    const minute = request.ts.toISOString().slice(0, 16);
    minutes.set(minute, (minutes.get(minute) ?? 0) + 1);
  }

  const total = durations.length;
  if (total === 0) {
    return { total: 0, byStatusClass: {}, errorRate: 0, p95Ms: null, slowest: [], busiestMinute: null };
  }

  durations.sort((a, b) => a - b);
  // Array.prototype.sort is stable, so equal durations keep their input order.
  slow.sort((a, b) => b.ms - a.ms);
  let busiest: [string, number] = ["", 0];
  for (const [minute, count] of minutes) {
    if (count > busiest[1] || (count === busiest[1] && minute < busiest[0])) {
      busiest = [minute, count];
    }
  }

  return {
    total,
    byStatusClass,
    errorRate: Number(((byStatusClass["5xx"] ?? 0) / total).toFixed(3)),
    p95Ms: durations[Math.ceil(0.95 * total) - 1],
    slowest: slow.slice(0, slowest).map((request) => request.path),
    busiestMinute: busiest,
  };
}
