<?php

declare(strict_types=1);

namespace Exercises\A14;

/** A14 — Course order: reference solution. */
final class A14
{
    /**
     * Returns any valid topological order, or [] when no order exists.
     *
     * Kahn's algorithm, iterative so long chains are safe: O(V + E) time and space.
     *
     * @param list<array{int, int}> $prereqs [course, prereq] pairs
     * @return list<int>
     */
    public static function courseOrder(int $n, array $prereqs): array
    {
        $dependants = array_fill(0, $n, []);
        $inDegree = array_fill(0, $n, 0);
        foreach ($prereqs as [$course, $prereq]) {
            // A repeated pair is counted twice here and removed twice below, so it needs no special case.
            $dependants[$prereq][] = $course;
            $inDegree[$course]++;
        }

        // $order is also the queue: $i walks over the courses added so far while new ones are appended.
        $order = [];
        for ($course = 0; $course < $n; $course++) {
            if ($inDegree[$course] === 0) {
                $order[] = $course;
            }
        }
        for ($i = 0; $i < count($order); $i++) {
            foreach ($dependants[$order[$i]] as $dependant) {
                if (--$inDegree[$dependant] === 0) {
                    $order[] = $dependant;
                }
            }
        }

        return count($order) === $n ? $order : [];
    }
}
