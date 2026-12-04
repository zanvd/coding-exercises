<?php

declare(strict_types=1);

namespace Exercises\A13;

require_once __DIR__ . '/A13.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use Random\Engine\Mt19937;
use Random\Randomizer;

/** Suite tests for A13 — Cheapest route (algorithms/a13-cheapest-route). */
final class A13SuiteTest extends TestCase
{
    private const float TIME_LIMIT = 1.0;

    /**
     * @param array<string, array<string, int>> $graph
     * @param list<string> $path
     */
    private static function routeCost(array $graph, array $path): int
    {
        $cost = 0;
        for ($i = 1; $i < count($path); $i++) {
            $cost += $graph[$path[$i - 1]][$path[$i]];
        }
        return $cost;
    }

    /**
     * Costs from $start to every node it reaches.
     *
     * @param array<string, array<string, int>> $graph
     * @return array<string, int>
     */
    private static function bellmanFord(array $graph, string $start): array
    {
        $costs = [$start => 0];
        for ($round = 0; $round <= count($graph); $round++) {
            foreach ($graph as $node => $edges) {
                if (!isset($costs[$node])) {
                    continue;
                }
                foreach ($edges as $neighbour => $weight) {
                    if ($costs[$node] + $weight < ($costs[$neighbour] ?? INF)) {
                        $costs[$neighbour] = $costs[$node] + $weight;
                    }
                }
            }
        }
        return $costs;
    }

    /** @return iterable<array{array<string, array<string, int>>, array{int, list<string>}}> */
    public static function edgeCases(): iterable
    {
        // The cheapest first edge doesn't lead to the cheapest route.
        yield [['S' => ['A' => 1, 'B' => 2], 'A' => ['G' => 10], 'B' => ['G' => 1]], [3, ['S', 'B', 'G']]];
        // Fewest edges isn't cheapest.
        yield [['S' => ['G' => 10, 'A' => 1], 'A' => ['B' => 1], 'B' => ['G' => 1]], [3, ['S', 'A', 'B', 'G']]];
        // A node first reached expensively must be relaxed when a cheaper way appears.
        yield [['S' => ['A' => 5, 'B' => 1], 'B' => ['A' => 1], 'A' => ['G' => 1]], [3, ['S', 'B', 'A', 'G']]];
        // Stop when the goal is settled, not when it's first discovered.
        yield [['S' => ['G' => 10, 'A' => 1], 'A' => ['G' => 1]], [2, ['S', 'A', 'G']]];
        // Zero-cost edges.
        yield [['S' => ['A' => 0], 'A' => ['G' => 0]], [0, ['S', 'A', 'G']]];
        // Cycles don't loop forever.
        yield [['S' => ['A' => 1], 'A' => ['S' => 1, 'G' => 5]], [6, ['S', 'A', 'G']]];
    }

    /**
     * @param array<string, array<string, int>> $graph
     * @param array{int, list<string>} $expected
     */
    #[DataProvider('edgeCases')]
    public function testEdgeCases(array $graph, array $expected): void
    {
        self::assertSame($expected, A13::shortestPath($graph, 'S', 'G'));
    }

    /** @return iterable<array{array<string, array<string, int>>, string, string}> */
    public static function unreachable(): iterable
    {
        // Edges are directed.
        yield [['A' => ['B' => 1]], 'B', 'A'];
        // The start has no outgoing edges.
        yield [['A' => ['B' => 1]], 'C', 'A'];
        // The goal isn't in the graph at all.
        yield [['A' => ['B' => 1]], 'A', 'Z'];
        yield [[], 'A', 'B'];
    }

    /** @param array<string, array<string, int>> $graph */
    #[DataProvider('unreachable')]
    public function testUnreachable(array $graph, string $start, string $goal): void
    {
        self::assertSame([INF, []], A13::shortestPath($graph, $start, $goal));
    }

    public function testStartEqualsGoalOutsideTheGraph(): void
    {
        self::assertSame([0, ['X']], A13::shortestPath([], 'X', 'X'));
    }

    public function testTiesReturnAnyCheapestRoute(): void
    {
        $graph = ['S' => ['A' => 2, 'B' => 1], 'A' => ['G' => 1], 'B' => ['G' => 2]];
        [$cost, $path] = A13::shortestPath($graph, 'S', 'G');
        self::assertSame(3, $cost);
        self::assertContains($path, [['S', 'A', 'G'], ['S', 'B', 'G']]);
    }

    public function testDoesNotMutateInput(): void
    {
        // PHP arrays are values, so the callee can only change its own copy and this holds trivially. It stays as a
        // cheap snapshot check anyway.
        $graph = ['A' => ['B' => 4, 'C' => 2], 'B' => ['D' => 5], 'C' => ['B' => 1, 'D' => 8]];
        $before = $graph;
        A13::shortestPath($graph, 'A', 'D');
        A13::shortestPath($graph, 'A', 'Z');
        self::assertSame($before, $graph, 'the graph was mutated');
    }

    public function testNumericNodeNamesStayStrings(): void
    {
        // PHP turns the keys "1" and "2" into ints, but the route still holds the names as strings.
        $graph = ['1' => ['2' => 1, '3' => 5], '2' => ['3' => 1]];
        self::assertSame([2, ['1', '2', '3']], A13::shortestPath($graph, '1', '3'));
    }

    public function testRandomGraphsMatchBellmanFord(): void
    {
        $rng = new Randomizer(new Mt19937(13));
        for ($round = 0; $round < 100; $round++) {
            $nodes = [];
            for ($i = $rng->getInt(3, 9); $i > 0; $i--) {
                $nodes[] = 'n' . count($nodes);
            }
            $graph = [];
            foreach ($nodes as $node) {
                $graph[$node] = [];
                $count = $rng->getInt(0, min(3, count($nodes)));
                foreach (array_slice($rng->shuffleArray($nodes), 0, $count) as $other) {
                    $graph[$node][$other] = $rng->getInt(0, 9);
                }
            }
            $start = $nodes[$rng->getInt(0, count($nodes) - 1)];
            $goal = $nodes[$rng->getInt(0, count($nodes) - 1)];
            $expected = self::bellmanFord($graph, $start)[$goal] ?? INF;
            [$cost, $path] = A13::shortestPath($graph, $start, $goal);
            self::assertEquals($expected, $cost, "$start -> $goal in " . json_encode($graph));
            if ($expected === INF) {
                self::assertSame([], $path);
            } else {
                self::assertSame($start, $path[0]);
                self::assertSame($goal, $path[count($path) - 1]);
                self::assertSame($cost, self::routeCost($graph, $path));
            }
        }
    }

    public function testLargeGridIsFast(): void
    {
        $size = 200;
        $graph = [];
        for ($row = 0; $row < $size; $row++) {
            for ($col = 0; $col < $size; $col++) {
                $edges = [];
                foreach ([[1, 0], [-1, 0], [0, 1], [0, -1]] as [$dr, $dc]) {
                    $r = $row + $dr;
                    $c = $col + $dc;
                    if ($r >= 0 && $r < $size && $c >= 0 && $c < $size) {
                        $edges["$r,$c"] = 1;
                    }
                }
                $graph["$row,$col"] = $edges;
            }
        }
        $started = hrtime(true);
        [$cost, $path] = A13::shortestPath($graph, '0,0', ($size - 1) . ',' . ($size - 1));
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertSame(2 * ($size - 1), $cost);
        self::assertSame($cost, self::routeCost($graph, $path));
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - use a priority queue', $elapsed));
    }

    public function testLongChainIsFast(): void
    {
        $n = 100_000;
        $graph = [];
        for ($i = 0; $i < $n; $i++) {
            $graph[(string) $i] = [(string) ($i + 1) => 1];
        }
        $started = hrtime(true);
        [$cost, $path] = A13::shortestPath($graph, '0', (string) $n);
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertSame($n, $cost);
        self::assertSame(array_map('strval', range(0, $n)), $path);
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - rebuild the route iteratively', $elapsed));
    }
}
