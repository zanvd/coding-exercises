<?php

declare(strict_types=1);

namespace Exercises\A13;

/**
 * A13 — Cheapest route.
 *
 * Find the cheapest directed route between two nodes with non-negative edge costs.
 * Return [cost, path], or [INF, []] when the goal is unreachable.
 */
final class A13
{
    /**
     * Returns the cheapest cost and the route from $start to $goal.
     *
     * $graph maps each node to its neighbours and the cost of the edge to each. Node names are
     * strings, even numeric ones such as "7", which PHP turns into int array keys: return them
     * as strings.
     *
     * @param array<string, array<string, int>> $graph
     * @return array{int|float, list<string>}
     */
    public static function shortestPath(array $graph, string $start, string $goal): array
    {
        throw new \LogicException('implement shortestPath');
    }
}
