<?php

declare(strict_types=1);

namespace Exercises\A13;

require_once __DIR__ . '/A13.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Tests for A13 — Cheapest route (algorithms/a13-cheapest-route). */
final class A13Test extends TestCase
{
    private const array GRAPH = [
        'A' => ['B' => 4, 'C' => 2],
        'B' => ['D' => 5],
        'C' => ['B' => 1, 'D' => 8, 'E' => 10],
        'D' => ['E' => 2, 'F' => 6],
        'E' => ['F' => 2],
        'F' => ['H' => 3],
        'G' => ['A' => 1],
    ];

    /** @return iterable<array{string, string, array{int|float, list<string>}}> */
    public static function cases(): iterable
    {
        yield ['A', 'F', [12, ['A', 'C', 'B', 'D', 'E', 'F']]];
        yield ['C', 'E', [8, ['C', 'B', 'D', 'E']]];
        yield ['A', 'H', [15, ['A', 'C', 'B', 'D', 'E', 'F', 'H']]];
        yield ['A', 'A', [0, ['A']]];
        yield ['A', 'G', [INF, []]];
    }

    /** @param array{int|float, list<string>} $expected */
    #[DataProvider('cases')]
    public function testShortestPath(string $start, string $goal, array $expected): void
    {
        self::assertSame($expected, A13::shortestPath(self::GRAPH, $start, $goal));
    }
}
