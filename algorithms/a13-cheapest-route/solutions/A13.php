<?php

declare(strict_types=1);

namespace Exercises\A13;

/** A13 — Cheapest route: reference solution. */
final class A13
{
    /**
     * Returns the cheapest cost and route from $start to $goal as [cost, path], or [INF, []].
     *
     * Dijkstra with predecessor links: O((V + E) log V) time, O(V) space.
     *
     * @param array<string, array<string, int>> $graph
     * @return array{int|float, list<string>}
     */
    public static function shortestPath(array $graph, string $start, string $goal): array
    {
        if ($start === $goal) {
            return [0, [$start]];
        }

        $distances = [$start => 0];
        $previous = [];
        $visited = [];
        $heap = new \SplMinHeap();
        $heap->insert([0, $start]);

        while (!$heap->isEmpty()) {
            [$cost, $node] = $heap->extract();
            if ($node === $goal) {
                break;
            }
            if (isset($visited[$node])) {
                continue;
            }
            $visited[$node] = true;
            foreach ($graph[$node] ?? [] as $neighbour => $weight) {
                // Numeric names come back from foreach as ints, so cast them to strings again.
                $neighbour = (string) $neighbour;
                $candidate = $cost + $weight;
                if ($candidate < ($distances[$neighbour] ?? INF)) {
                    $distances[$neighbour] = $candidate;
                    $previous[$neighbour] = $node;
                    $heap->insert([$candidate, $neighbour]);
                }
            }
        }

        if (!isset($distances[$goal])) {
            return [INF, []];
        }

        $route = [$goal];
        for ($node = $goal; $node !== $start; $node = $previous[$node]) {
            $route[] = $previous[$node];
        }
        return [$distances[$goal], array_reverse($route)];
    }
}
