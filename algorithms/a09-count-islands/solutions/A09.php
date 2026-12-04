<?php

declare(strict_types=1);

namespace Exercises\A09;

/** A9 — Count islands: reference solution. */
final class A09
{
    /**
     * Returns the number of four-directionally connected land masses.
     *
     * Iterative flood fill over a mutable copy: O(rows × cols) time and space.
     *
     * @param list<string> $grid equal-length strings of "1" (land) and "0" (water)
     */
    public static function numIslands(array $grid): int
    {
        if ($grid === []) {
            return 0;
        }

        $cells = array_map(str_split(...), $grid);
        $rows = count($cells);
        $cols = count($cells[0]);
        $islands = 0;

        for ($startRow = 0; $startRow < $rows; $startRow++) {
            for ($startCol = 0; $startCol < $cols; $startCol++) {
                if ($cells[$startRow][$startCol] !== '1') {
                    continue;
                }
                $islands++;
                $stack = [[$startRow, $startCol]];
                $cells[$startRow][$startCol] = '0';
                while ($stack !== []) {
                    [$row, $col] = array_pop($stack);
                    foreach ([[1, 0], [-1, 0], [0, 1], [0, -1]] as [$dr, $dc]) {
                        $nr = $row + $dr;
                        $nc = $col + $dc;
                        if ($nr >= 0 && $nr < $rows && $nc >= 0 && $nc < $cols && $cells[$nr][$nc] === '1') {
                            $cells[$nr][$nc] = '0';
                            $stack[] = [$nr, $nc];
                        }
                    }
                }
            }
        }

        return $islands;
    }
}
