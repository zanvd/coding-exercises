<?php

declare(strict_types=1);

namespace Exercises\C05;

/** C5 — Sudoku solver: reference solution. */
final class C05
{
    private const int ALL_DIGITS = 0b11_1111_1110; // bits 1 to 9

    /**
     * Parses 81 cells (1-9, 0 or . for blanks) into a 9 × 9 grid of ints.
     *
     * @return list<list<int>>
     * @throws \InvalidArgumentException for any other character or a cell count other than 81
     */
    public static function parse(string $puzzle): array
    {
        $cells = preg_replace('/\s+/', '', $puzzle);
        if (strlen($cells) !== 81) {
            throw new \InvalidArgumentException('expected 81 cells, got ' . strlen($cells));
        }
        if (strspn($cells, '0123456789.') !== 81) {
            throw new \InvalidArgumentException('cells must be the digits 0-9 or .');
        }
        $values = array_map(static fn(string $cell): int => $cell === '.' ? 0 : (int) $cell, str_split($cells));
        return array_chunk($values, 9);
    }

    /**
     * Returns false if any row, column or 3 × 3 box repeats a digit.
     *
     * @param list<list<int>> $grid
     */
    public static function isValid(array $grid): bool
    {
        $rows = array_fill(0, 9, 0);
        $cols = array_fill(0, 9, 0);
        $boxes = array_fill(0, 9, 0);
        foreach ($grid as $row => $values) {
            foreach ($values as $col => $value) {
                if ($value === 0) {
                    continue;
                }
                $bit = 1 << $value;
                $box = self::box($row, $col);
                if (($rows[$row] | $cols[$col] | $boxes[$box]) & $bit) {
                    return false;
                }
                $rows[$row] |= $bit;
                $cols[$col] |= $bit;
                $boxes[$box] |= $bit;
            }
        }
        return true;
    }

    /**
     * Returns the solved grid, or null if the puzzle is invalid or unsolvable.
     *
     * $grid is passed by value, so filling it in here never changes the caller's array.
     *
     * @param list<list<int>> $grid
     * @return ?list<list<int>>
     */
    public static function solve(array $grid): ?array
    {
        if (!self::isValid($grid)) {
            return null;
        }
        $used = ['rows' => array_fill(0, 9, 0), 'cols' => array_fill(0, 9, 0), 'boxes' => array_fill(0, 9, 0)];
        $empties = [];
        foreach ($grid as $row => $values) {
            foreach ($values as $col => $value) {
                if ($value === 0) {
                    $empties[] = [$row, $col];
                } else {
                    self::mark($used, $row, $col, 1 << $value);
                }
            }
        }
        return self::fill($grid, $used, $empties) ? $grid : null;
    }

    /**
     * Renders a grid with dots for blanks, box bars and band separators.
     *
     * @param list<list<int>> $grid
     */
    public static function formatGrid(array $grid): string
    {
        $lines = [];
        foreach ($grid as $row => $values) {
            if ($row > 0 && $row % 3 === 0) {
                $lines[] = '------+-------+------';
            }
            $cells = array_map(static fn(int $value): string => $value === 0 ? '.' : (string) $value, $values);
            $boxes = array_map(static fn(array $box): string => implode(' ', $box), array_chunk($cells, 3));
            $lines[] = implode(' | ', $boxes);
        }
        return implode("\n", $lines);
    }

    /**
     * Fills the empty cells by backtracking, always trying the cell with the fewest candidates first.
     *
     * @param list<list<int>> $grid
     * @param array{rows: list<int>, cols: list<int>, boxes: list<int>} $used the digits in each unit, as bit masks
     * @param list<array{int, int}> $empties
     */
    private static function fill(array &$grid, array &$used, array $empties): bool
    {
        $best = null;
        $bestCount = 10;
        foreach ($empties as $index => [$row, $col]) {
            if ($grid[$row][$col] !== 0) {
                continue;
            }
            $count = substr_count(decbin(self::candidates($used, $row, $col)), '1');
            if ($count === 0) {
                return false;
            }
            if ($count < $bestCount) {
                [$best, $bestCount] = [$index, $count];
                if ($count === 1) {
                    break;
                }
            }
        }
        if ($best === null) {
            return true;
        }

        [$row, $col] = $empties[$best];
        $candidates = self::candidates($used, $row, $col);
        for ($digit = 1; $digit <= 9; $digit++) {
            $bit = 1 << $digit;
            if (($candidates & $bit) === 0) {
                continue;
            }
            $grid[$row][$col] = $digit;
            self::mark($used, $row, $col, $bit);
            if (self::fill($grid, $used, $empties)) {
                return true;
            }
            $grid[$row][$col] = 0;
            self::mark($used, $row, $col, $bit); // XOR clears the bit again
        }
        return false;
    }

    /** @param array{rows: list<int>, cols: list<int>, boxes: list<int>} $used */
    private static function candidates(array $used, int $row, int $col): int
    {
        return self::ALL_DIGITS & ~($used['rows'][$row] | $used['cols'][$col] | $used['boxes'][self::box($row, $col)]);
    }

    /**
     * Toggles $bit in the row, column and box of a cell.
     *
     * @param array{rows: list<int>, cols: list<int>, boxes: list<int>} $used
     */
    private static function mark(array &$used, int $row, int $col, int $bit): void
    {
        $used['rows'][$row] ^= $bit;
        $used['cols'][$col] ^= $bit;
        $used['boxes'][self::box($row, $col)] ^= $bit;
    }

    private static function box(int $row, int $col): int
    {
        return intdiv($row, 3) * 3 + intdiv($col, 3);
    }
}
