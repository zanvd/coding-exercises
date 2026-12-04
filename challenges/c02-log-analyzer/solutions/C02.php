<?php

declare(strict_types=1);

namespace Exercises\C02;

/** One parsed log line. $ts is in UTC. */
final readonly class Request
{
    public function __construct(
        public \DateTimeImmutable $ts,
        public string $method,
        public string $path,
        public int $status,
        public int $ms,
    ) {
    }
}

/** C2 — Log analyzer: reference solution. */
final class C02
{
    private const array METHODS = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE'];
    private const string TIMESTAMP = '/^([0-9]{4})-([0-9]{2})-([0-9]{2})T([0-9]{2}):([0-9]{2}):([0-9]{2})Z$/D';

    /** Parses one log line, returning null for any malformed line. */
    public static function parseLine(string $line): ?Request
    {
        $fields = preg_split('/\s+/', $line, -1, PREG_SPLIT_NO_EMPTY);
        if (count($fields) !== 5) {
            return null;
        }

        [$timestamp, $method, $path, $statusText, $durationText] = $fields;
        if (!in_array($method, self::METHODS, true)) {
            return null;
        }
        $ts = self::parseTimestamp($timestamp);
        $status = self::parseNumber($statusText);
        $ms = str_ends_with($durationText, 'ms') ? self::parseNumber(substr($durationText, 0, -2)) : null;
        if ($ts === null || $status === null || $status < 100 || $status > 599 || $ms === null) {
            return null;
        }

        return new Request($ts, $method, explode('?', $path, 2)[0], $status, $ms);
    }

    /**
     * Yields the valid requests lazily, skipping malformed lines.
     *
     * @param iterable<string> $lines
     * @return \Generator<int, Request>
     */
    public static function readRequests(iterable $lines): \Generator
    {
        foreach ($lines as $line) {
            $request = self::parseLine($line);
            if ($request !== null) {
                yield $request;
            }
        }
    }

    /**
     * Returns totals, status classes, error rate, p95, slowest paths and busiest minute.
     *
     * @param iterable<Request> $requests
     * @return array{
     *     total: int,
     *     by_status_class: array<string, int>,
     *     error_rate: float,
     *     p95_ms: ?int,
     *     slowest: list<string>,
     *     busiest_minute: ?array{string, int},
     * }
     */
    public static function summarize(iterable $requests, int $slowest = 3): array
    {
        $classes = [];
        $durations = [];
        $slow = [];
        $minutes = [];
        foreach ($requests as $request) {
            $class = intdiv($request->status, 100) . 'xx';
            $classes[$class] = ($classes[$class] ?? 0) + 1;
            $durations[] = $request->ms;
            $slow[] = $request;
            $minute = $request->ts->format('Y-m-d\TH:i');
            $minutes[$minute] = ($minutes[$minute] ?? 0) + 1;
        }

        $total = count($durations);
        if ($total === 0) {
            return [
                'total' => 0,
                'by_status_class' => [],
                'error_rate' => 0.0,
                'p95_ms' => null,
                'slowest' => [],
                'busiest_minute' => null,
            ];
        }

        sort($durations);
        // usort is stable, so requests with the same duration keep their input order.
        usort($slow, static fn(Request $a, Request $b): int => $b->ms <=> $a->ms);
        // The minutes sort as strings in time order, and array_search finds the first one with the highest
        // count, so a tie goes to the earlier minute.
        ksort($minutes, SORT_STRING);
        $peak = max($minutes);

        return [
            'total' => $total,
            'by_status_class' => $classes,
            'error_rate' => round(($classes['5xx'] ?? 0) / $total, 3),
            'p95_ms' => $durations[(int) ceil(0.95 * $total) - 1],
            'slowest' => array_map(static fn(Request $r): string => $r->path, array_slice($slow, 0, $slowest)),
            'busiest_minute' => [array_search($peak, $minutes, true), $peak],
        ];
    }

    /** Parses an exact YYYY-MM-DDTHH:MM:SSZ timestamp that names a real UTC date and time. */
    private static function parseTimestamp(string $text): ?\DateTimeImmutable
    {
        if (preg_match(self::TIMESTAMP, $text, $m) !== 1) {
            return null;
        }
        [, $year, $month, $day, $hour, $minute, $second] = array_map(intval(...), $m);
        if (!checkdate($month, $day, $year) || $hour > 23 || $minute > 59 || $second > 59) {
            return null;
        }
        return new \DateTimeImmutable($text)->setTimezone(new \DateTimeZone('UTC'));
    }

    /** Returns the value of a string of ASCII digits, or null for anything else or a value too big for an int. */
    private static function parseNumber(string $digits): ?int
    {
        if (preg_match('/^[0-9]+$/D', $digits) !== 1) {
            return null;
        }
        $number = +$digits; // a numeric string that doesn't fit in an int becomes a float
        return is_int($number) ? $number : null;
    }
}
