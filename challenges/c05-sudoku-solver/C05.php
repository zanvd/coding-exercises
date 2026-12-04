<?php

declare(strict_types=1);

namespace Exercises\C05;

/**
 * C5 — Sudoku solver.
 *
 * Parse, validate, solve and format 9 × 9 Sudoku puzzles. A grid is a list of nine rows, each a
 * list of nine ints, with 0 for a blank.
 */
final class C05
{
    /**
     * Parses 81 cells (1-9, 0 or . for blanks) into a 9 × 9 grid of ints.
     *
     * @return list<list<int>>
     * @throws \InvalidArgumentException for any other character or a cell count other than 81
     */
    public static function parse(string $puzzle): array
    {
        throw new \LogicException('implement parse');
    }

    /**
     * Returns false if any row, column or 3 × 3 box repeats a digit.
     *
     * @param list<list<int>> $grid
     */
    public static function isValid(array $grid): bool
    {
        throw new \LogicException('implement isValid');
    }

    /**
     * Returns the solved grid, or null if the puzzle is invalid or unsolvable.
     *
     * @param list<list<int>> $grid
     * @return ?list<list<int>>
     */
    public static function solve(array $grid): ?array
    {
        throw new \LogicException('implement solve');
    }

    /**
     * Renders a grid with dots for blanks, box bars and band separators.
     *
     * @param list<list<int>> $grid
     */
    public static function formatGrid(array $grid): string
    {
        throw new \LogicException('implement formatGrid');
    }
}
