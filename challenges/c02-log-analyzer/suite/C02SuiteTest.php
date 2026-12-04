<?php

declare(strict_types=1);

namespace Exercises\C02;

require_once __DIR__ . '/C02.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use Random\Engine\Mt19937;
use Random\Randomizer;

/** Suite tests for C2 — Log analyzer (challenges/c02-log-analyzer). */
final class C02SuiteTest extends TestCase
{
    private const string VALID = '2026-10-21T14:03:07Z GET /api/users 200 120ms';

    private static function request(int $seconds = 0, string $path = '/', int $status = 200, int $ms = 1): Request
    {
        $ts = new \DateTimeImmutable('2026-10-21 14:00:00', new \DateTimeZone('UTC'))->modify("+$seconds seconds");
        return new Request($ts, 'GET', $path, $status, $ms);
    }

    /** @return iterable<array{string}> */
    public static function methods(): iterable
    {
        foreach (['GET', 'POST', 'PUT', 'PATCH', 'DELETE'] as $method) {
            yield [$method];
        }
    }

    #[DataProvider('methods')]
    public function testParseLineAcceptsEveryMethod(string $method): void
    {
        self::assertSame($method, C02::parseLine("2026-10-21T14:03:07Z $method /x 200 1ms")?->method);
    }

    /** @return iterable<array{string}> */
    public static function malformedLines(): iterable
    {
        // Field count.
        yield ['2026-10-21T14:03:07Z GET /api/users 200'];
        yield ['2026-10-21T14:03:07Z GET /api/users 200 120ms extra'];
        yield ['2026-10-21T14:03:07Z GET /api/users 200 120 ms'];
        yield ['   '];
        // Methods are an exact, upper-case set.
        yield ['2026-10-21T14:03:07Z get /api/users 200 120ms'];
        yield ['2026-10-21T14:03:07Z HEAD /api/users 200 120ms'];
        yield ['2026-10-21T14:03:07Z OPTIONS /api/users 200 120ms'];
        // Timestamps.
        yield ['2026-02-29T14:03:07Z GET /api/users 200 120ms'];
        yield ['2026-10-21T25:03:07Z GET /api/users 200 120ms'];
        yield ['2026-10-21T14:60:07Z GET /api/users 200 120ms'];
        yield ['yesterday GET /api/users 200 120ms'];
        // Only the exact YYYY-MM-DDTHH:MM:SSZ shape is accepted.
        yield ['2026-10-21t14:03:07z GET /api/users 200 120ms'];
        yield ['2026-1-21T14:03:07Z GET /api/users 200 120ms'];
        yield ['2026-10-21T4:03:07Z GET /api/users 200 120ms'];
        yield ['2026-10-21T14:03:07 GET /api/users 200 120ms'];
        yield ['2026-10-21T14:03:07+00:00 GET /api/users 200 120ms'];
        yield ['2026-10-21T14:03:07.5Z GET /api/users 200 120ms'];
        yield ['2026-10-21 GET /api/users 200 120ms'];
        // Numbers use ASCII digits only.
        yield ['٢٠٢٦-10-21T14:03:07Z GET /api/users 200 120ms'];
        yield ['2026-10-21T14:03:07Z GET /api/users ٢٠٠ 120ms'];
        yield ['2026-10-21T14:03:07Z GET /api/users 200 ١٢٠ms'];
        yield ['2026-10-21T14:03:07Z GET /api/users +200 120ms'];
        // Status range and format.
        yield ['2026-10-21T14:03:07Z GET /api/users 99 120ms'];
        yield ['2026-10-21T14:03:07Z GET /api/users 600 120ms'];
        yield ['2026-10-21T14:03:07Z GET /api/users -200 120ms'];
        yield ['2026-10-21T14:03:07Z GET /api/users 2xx 120ms'];
        // Durations.
        yield ['2026-10-21T14:03:07Z GET /api/users 200 -5ms'];
        yield ['2026-10-21T14:03:07Z GET /api/users 200 5'];
        yield ['2026-10-21T14:03:07Z GET /api/users 200 5.5ms'];
        yield ['2026-10-21T14:03:07Z GET /api/users 200 ms'];
        yield ['2026-10-21T14:03:07Z GET /api/users 200 5s'];
        yield ['2026-10-21T14:03:07Z GET /api/users 200 5msms'];
        // PHP only: a duration too big for an int.
        yield ['2026-10-21T14:03:07Z GET /api/users 200 99999999999999999999ms'];
    }

    #[DataProvider('malformedLines')]
    public function testParseLineRejectsMalformed(string $line): void
    {
        self::assertNull(C02::parseLine($line));
    }

    /** @return iterable<array{string, string}> */
    public static function boundaries(): iterable
    {
        yield ['100', '0ms'];
        yield ['599', '7ms'];
        yield ['302', '1234567ms'];
    }

    #[DataProvider('boundaries')]
    public function testParseLineBoundaries(string $status, string $ms): void
    {
        $parsed = C02::parseLine("2026-10-21T14:03:07Z GET /x $status $ms");
        self::assertNotNull($parsed);
        self::assertSame((int) $status, $parsed->status);
        self::assertSame((int) substr($ms, 0, -2), $parsed->ms);
    }

    public function testParseLineTimestampIsUtc(): void
    {
        $parsed = C02::parseLine('2024-02-29T23:59:59Z GET /x 200 1ms');
        self::assertNotNull($parsed);
        self::assertSame('2024-02-29 23:59:59', $parsed->ts->format('Y-m-d H:i:s'));
        self::assertSame(0, $parsed->ts->getOffset());
    }

    /** @return iterable<array{string, string}> */
    public static function queryStrings(): iterable
    {
        yield ['/api/users?', '/api/users'];
        yield ['/a?b=1?c=2', '/a'];
        yield ['/search?q=a%20b&page=2', '/search'];
        yield ['/', '/'];
    }

    #[DataProvider('queryStrings')]
    public function testParseLineDropsQueryStrings(string $raw, string $path): void
    {
        self::assertSame($path, C02::parseLine("2026-10-21T14:03:07Z GET $raw 200 1ms")?->path);
    }

    public function testParseLineNeverThrows(): void
    {
        $rng = new Randomizer(new Mt19937(2));
        $fields = explode(' ', self::VALID);
        array_push($fields, '', '?', 'ms', '0', '-1', str_repeat('9', 30), '2026-99-99T99:99:99Z', "\0");
        for ($round = 0; $round < 2000; $round++) {
            $parts = [];
            for ($n = $rng->getInt(0, 7); $n > 0; $n--) {
                $parts[] = $fields[$rng->getInt(0, count($fields) - 1)];
            }
            $result = C02::parseLine(implode(' ', $parts));
            self::assertTrue($result === null || $result instanceof Request);
        }
    }

    public function testReadRequestsDoesNotReadAhead(): void
    {
        $source = (static function (): \Generator {
            yield self::VALID . "\n";
            yield "garbage\n";
            yield self::VALID . "\n";
            // Stands in for the rest of a huge file: reaching it means reading ahead.
            throw new \LogicException('readRequests read ahead of what was asked for');
        })();

        $requests = C02::readRequests($source);
        self::assertSame(120, $requests->current()->ms);
        $requests->next();
        self::assertSame(120, $requests->current()->ms);
    }

    public function testReadRequestsAcceptsLinesWithoutNewlines(): void
    {
        self::assertCount(2, iterator_to_array(C02::readRequests([self::VALID, 'bad', self::VALID]), false));
    }

    public function testSummarizeEmptyReturnsEveryKey(): void
    {
        self::assertSame([
            'total' => 0,
            'by_status_class' => [],
            'error_rate' => 0.0,
            'p95_ms' => null,
            'slowest' => [],
            'busiest_minute' => null,
        ], C02::summarize([]));
    }

    /** @return iterable<array{list<int>, int}> */
    public static function p95Cases(): iterable
    {
        yield [[42], 42];
        yield [range(10, 1), 10]; // ceil(9.5) = 10
        yield [range(20, 1), 19]; // ceil(19) = 19
        yield [range(21, 1), 20]; // ceil(19.95) = 20
        yield [range(100, 1), 95];
        yield [[5, 1, 5, 1], 5];
    }

    /** @param list<int> $durations */
    #[DataProvider('p95Cases')]
    public function testP95IsNearestRank(array $durations, int $p95): void
    {
        $requests = (static function () use ($durations): \Generator {
            foreach ($durations as $i => $ms) {
                yield self::request($i, ms: $ms);
            }
        })();
        self::assertSame($p95, C02::summarize($requests)['p95_ms']);
    }

    public function testSlowestTiesKeepInputOrder(): void
    {
        $requests = [
            self::request(1, '/z', ms: 50),
            self::request(2, '/a', ms: 50),
            self::request(3, '/m', ms: 50),
            self::request(4, '/b', ms: 10),
        ];
        self::assertSame(['/z', '/a', '/m'], C02::summarize(new \ArrayIterator($requests), slowest: 3)['slowest']);
    }

    public function testSlowestKeepsRepeatedPaths(): void
    {
        $requests = [self::request(1, '/x', ms: 9), self::request(2, '/y', ms: 1), self::request(3, '/x', ms: 8)];
        self::assertSame(['/x', '/x'], C02::summarize($requests, slowest: 2)['slowest']);
    }

    public function testSlowestCountVariants(): void
    {
        $requests = [self::request(1, '/a', ms: 1), self::request(2, '/b', ms: 3)];
        self::assertSame(['/b', '/a'], C02::summarize($requests, slowest: 10)['slowest']);
        self::assertSame([], C02::summarize($requests, slowest: 0)['slowest']);
        self::assertSame(['/b', '/a'], C02::summarize($requests)['slowest']);
    }

    public function testBusiestMinuteTieGoesToTheEarlierMinute(): void
    {
        // The later minute appears first in the input.
        $requests = [self::request(125), self::request(130), self::request(5), self::request(10)];
        self::assertSame(['2026-10-21T14:00', 2], C02::summarize($requests)['busiest_minute']);
    }

    public function testBusiestMinuteIsZeroPadded(): void
    {
        $ts = new \DateTimeImmutable('2026-01-02 03:04:05', new \DateTimeZone('UTC'));
        $requests = [new Request($ts, 'GET', '/', 200, 1)];
        self::assertSame(['2026-01-02T03:04', 1], C02::summarize($requests)['busiest_minute']);
    }

    public function testStatusClassesAndErrorRate(): void
    {
        $statuses = [101, 199, 204, 301, 404, 404, 500, 503, 599];
        $summary = C02::summarize(array_map(static fn(int $s): Request => self::request(status: $s), $statuses));
        $classes = $summary['by_status_class'];
        ksort($classes);
        self::assertSame(['1xx' => 2, '2xx' => 1, '3xx' => 1, '4xx' => 2, '5xx' => 3], $classes);
        self::assertSame(0.333, $summary['error_rate']); // 4xx is not an error
    }

    /** @return iterable<array{list<int>, float}> */
    public static function errorRates(): iterable
    {
        yield [[500, 200, 200], 0.333];
        yield [[500, 500, 200], 0.667];
        yield [[404, 200], 0.0];
        yield [[500], 1.0];
    }

    /** @param list<int> $statuses */
    #[DataProvider('errorRates')]
    public function testErrorRateRounding(array $statuses, float $rate): void
    {
        $summary = C02::summarize(array_map(static fn(int $s): Request => self::request(status: $s), $statuses));
        self::assertSame($rate, $summary['error_rate']); // assertSame also checks that it's a float
    }
}
