/**
 * C2 — Log analyzer.
 *
 * Parse HTTP access-log lines into Request objects and summarize them.
 */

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

/** Parses one log line, returning null for any malformed line. */
export function parseLine(line: string): Request | null {
  throw new Error("implement parseLine");
}

/** Yields valid requests lazily, skipping malformed lines. */
export function* readRequests(lines: Iterable<string>): Generator<Request> {
  throw new Error("implement readRequests");
}

/** Returns totals, status classes, error rate, p95, slowest paths and busiest minute. */
export function summarize(requests: Iterable<Request>, { slowest = 3 }: { slowest?: number } = {}): Summary {
  throw new Error("implement summarize");
}
