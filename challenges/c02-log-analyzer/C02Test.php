<?php

declare(strict_types=1);

namespace Exercises\C02;

require_once __DIR__ . '/C02.php';

use PHPUnit\Framework\TestCase;

/** Tests for C2 — Log analyzer (challenges/c02-log-analyzer). */
final class C02Test extends TestCase
{
    private const string LOG = <<<'LOG'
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

        LOG;

    public function testParseLineValid(): void
    {
        $ts = new \DateTimeImmutable('2026-10-21 14:03:59', new \DateTimeZone('UTC'));
        self::assertEquals(
            new Request($ts, 'GET', '/api/users', 404, 15),
            C02::parseLine('2026-10-21T14:03:59Z GET /api/users?id=7 404 15ms'),
        );
    }

    public function testParseLineRejectsMalformed(): void
    {
        self::assertNull(C02::parseLine('this line is garbage'));
        self::assertNull(C02::parseLine(''));
        self::assertNull(C02::parseLine('2026-10-21T14:05:00Z FETCH /api/users 200 10ms')); // unknown method
        self::assertNull(C02::parseLine('2026-10-21T14:05:09Z GET /api/users 200 abcms')); // bad duration
        self::assertNull(C02::parseLine('2026-13-45T14:05:09Z GET /api/users 200 5ms')); // impossible date
        self::assertNull(C02::parseLine('2026-10-21T14:05:09Z GET /api/users 999 5ms')); // bad status
    }

    public function testReadRequestsIsLazyAndSkipsBadLines(): void
    {
        $requests = C02::readRequests(self::fileLines(self::LOG)); // lines keep their "\n"
        self::assertInstanceOf(\Generator::class, $requests); // a generator, not an array
        $first = $requests->current();
        self::assertSame('/api/users', $first->path);
        self::assertSame(120, $first->ms);
        $rest = 0;
        for ($requests->next(); $requests->valid(); $requests->next()) {
            $rest++;
        }
        self::assertSame(8, $rest); // 9 valid lines in total
    }

    public function testSummarize(): void
    {
        $summary = C02::summarize(C02::readRequests(self::fileLines(self::LOG)), slowest: 3);
        self::assertSame(9, $summary['total']);
        $classes = $summary['by_status_class'];
        ksort($classes); // any order will do
        self::assertSame(['2xx' => 6, '4xx' => 1, '5xx' => 2], $classes);
        self::assertSame(0.222, $summary['error_rate']);
        self::assertSame(1200, $summary['p95_ms']);
        self::assertSame(['/api/report', '/api/orders/9', '/api/orders'], $summary['slowest']);
        self::assertSame(['2026-10-21T14:04', 4], $summary['busiest_minute']);
    }

    public function testSummarizeEmpty(): void
    {
        $summary = C02::summarize(new \EmptyIterator());
        self::assertSame(0, $summary['total']);
        self::assertNull($summary['p95_ms']);
        self::assertNull($summary['busiest_minute']);
    }

    /**
     * Reads $text back from a stream line by line, as from a file.
     *
     * @return \Generator<int, string>
     */
    private static function fileLines(string $text): \Generator
    {
        $stream = fopen('php://memory', 'w+');
        fwrite($stream, $text);
        rewind($stream);
        while (($line = fgets($stream)) !== false) {
            yield $line;
        }
        fclose($stream);
    }
}
