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

/**
 * C2 — Log analyzer.
 *
 * Parse HTTP access-log lines into Request objects and summarize them.
 */
final class C02
{
    /** Parses one log line, returning null for any malformed line. */
    public static function parseLine(string $line): ?Request
    {
        throw new \LogicException('implement parseLine');
    }

    /**
     * Yields the valid requests lazily, skipping malformed lines.
     *
     * @param iterable<string> $lines
     * @return \Generator<int, Request>
     */
    public static function readRequests(iterable $lines): \Generator
    {
        throw new \LogicException('implement readRequests');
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
        throw new \LogicException('implement summarize');
    }
}
