<?php

declare(strict_types=1);

namespace Exercises\C05;

require_once __DIR__ . '/C05.php';

use PHPUnit\Framework\TestCase;

/** Tests for C5 — Sudoku solver (challenges/c05-sudoku-solver). */
final class C05Test extends TestCase
{
    private const float TIME_LIMIT = 10.0;

    private const string EASY = <<<'GRID'
        53..7....
        6..195...
        .98....6.
        8...6...3
        4..8.3..1
        7...2...6
        .6....28.
        ...419..5
        ....8..79
        GRID;
    private const string HARD = '8..........36......7..9.2...5...7.......457.....1...3...1....68..85...1..9....4..';
    private const string BRUTE_FORCE_TRAP =
        '..............3.85..1.2.......5.7.....4...1...9.......5......73..2.1........4...9';
    // Cell (0, 8) has no legal digit. The puzzles are padded with blanks to 81 cells.
    private const string NO_SOLUTION = '12345678.' . '........9';
    private const string DUPLICATE = '55';

    public function testParse(): void
    {
        $grid = C05::parse(self::EASY);
        self::assertCount(9, $grid);
        foreach ($grid as $row) {
            self::assertCount(9, $row);
        }
        self::assertSame([5, 3, 0, 0, 7, 0, 0, 0, 0], $grid[0]);
        self::assertSame(array_fill(0, 9, array_fill(0, 9, 0)), C05::parse(str_repeat('0', 81)));
        foreach (['123', str_repeat('x', 81), str_repeat('1', 82)] as $bad) {
            try {
                C05::parse($bad);
                self::fail("parse('$bad') did not throw InvalidArgumentException");
            } catch (\InvalidArgumentException) {
            }
        }
    }

    public function testIsValid(): void
    {
        self::assertTrue(C05::isValid(C05::parse(self::EASY)));
        self::assertFalse(C05::isValid(C05::parse(str_pad(self::DUPLICATE, 81, '.')))); // two 5s in row 0
        self::assertFalse(C05::isValid(C05::parse(str_pad('5' . str_repeat('.', 26) . '5', 81, '.')))); // column 0
        self::assertFalse(C05::isValid(C05::parse(str_pad('5' . str_repeat('.', 9) . '5', 81, '.')))); // top-left box
    }

    public function testSolveEasyAndDoesNotMutate(): void
    {
        $puzzle = C05::parse(self::EASY);
        $before = $puzzle;
        $solution = C05::solve($puzzle);
        self::assertSame($before, $puzzle, 'solve() must not modify its input');
        self::checkSolution($puzzle, $solution);
        self::assertSame([5, 3, 4, 6, 7, 8, 9, 1, 2], $solution[0]);
    }

    public function testSolveHard(): void
    {
        $puzzle = C05::parse(self::HARD);
        self::checkSolution($puzzle, C05::solve($puzzle));
    }

    public function testSolveBruteForceTrapQuickly(): void
    {
        $puzzle = C05::parse(self::BRUTE_FORCE_TRAP);
        $started = hrtime(true);
        $solution = C05::solve($puzzle);
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::checkSolution($puzzle, $solution);
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.1fs - prune the search', $elapsed));
    }

    public function testUnsolvableAndInvalid(): void
    {
        self::assertNull(C05::solve(C05::parse(str_pad(self::NO_SOLUTION, 81, '.'))));
        self::assertNull(C05::solve(C05::parse(str_pad(self::DUPLICATE, 81, '.'))));
    }

    public function testFormatGrid(): void
    {
        $lines = explode("\n", C05::formatGrid(C05::parse(self::EASY)));
        self::assertCount(11, $lines);
        self::assertSame('5 3 . | . 7 . | . . .', $lines[0]);
        self::assertSame('------+-------+------', $lines[3]);
        self::assertSame('8 . . | . 6 . | . . 3', $lines[4]);
    }

    /**
     * @param list<list<int>> $puzzle
     * @param ?list<list<int>> $solution
     */
    private static function checkSolution(array $puzzle, ?array $solution): void
    {
        self::assertNotNull($solution);
        foreach ($solution as $row) {
            sort($row);
            self::assertSame(range(1, 9), $row);
        }
        self::assertTrue(C05::isValid($solution));
        for ($r = 0; $r < 9; $r++) {
            for ($c = 0; $c < 9; $c++) {
                if ($puzzle[$r][$c] !== 0) {
                    self::assertSame($puzzle[$r][$c], $solution[$r][$c], 'a given digit was changed');
                }
            }
        }
    }
}
