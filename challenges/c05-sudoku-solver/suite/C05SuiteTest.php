<?php

declare(strict_types=1);

namespace Exercises\C05;

require_once __DIR__ . '/C05.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Suite tests for C5 — Sudoku solver (challenges/c05-sudoku-solver). */
final class C05SuiteTest extends TestCase
{
    private const float TIME_LIMIT = 2.0;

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
    private const array EASY_FORMATTED = [
        '5 3 . | . 7 . | . . .',
        '6 . . | 1 9 5 | . . .',
        '. 9 8 | . . . | . 6 .',
        '------+-------+------',
        '8 . . | . 6 . | . . 3',
        '4 . . | 8 . 3 | . . 1',
        '7 . . | . 2 . | . . 6',
        '------+-------+------',
        '. 6 . | . . . | 2 8 .',
        '. . . | 4 1 9 | . . 5',
        '. . . | . 8 . | . 7 9',
    ];
    // Valid, but cell (4, 4) has no legal digit: its row holds 1-3, its column 4-6 and its box 7-9.
    // Filling cells in reading order only finds out after the first four rows. Padded with blanks to 81 cells.
    private const string DEAD_CENTRE = '....4........5........6.......7.9...123...........8...';

    /** @return iterable<string, array{string}> */
    public static function hardPuzzles(): iterable
    {
        yield 'hard' => ['8..........36......7..9.2...5...7.......457.....1...3...1....68..85...1..9....4..'];
        yield 'brute-force-trap' => [
            '..............3.85..1.2.......5.7.....4...1...9.......5......73..2.1........4...9',
        ];
        yield 'escargot' => ['1....7.9..3..2...8..96..5....53..9...1..8...26....4...3......1..4......7..7...3..'];
        yield 'sparse' => ['4.....8.5.3..........7......2.....6.....8.4......1.......6.3.7.5..2.....1.4......'];
        yield 'empty' => [str_repeat('.', 81)];
    }

    public function testParseIgnoresEveryKindOfWhitespace(): void
    {
        $expected = C05::parse(self::EASY);
        self::assertSame($expected, C05::parse(implode(' ', str_split(self::EASY))));
        self::assertSame($expected, C05::parse(str_replace("\n", "\t", self::EASY)));
        self::assertSame($expected, C05::parse(str_replace("\n", "\r\n", self::EASY)));
    }

    public function testParseMixesBlankMarkers(): void
    {
        $expected = array_fill(0, 9, array_fill(0, 9, 0));
        $expected[8][8] = 9;
        self::assertSame($expected, C05::parse(str_repeat('0.', 40) . '9'));
    }

    /** @return iterable<array{string}> */
    public static function badPuzzles(): iterable
    {
        yield [str_repeat('1', 80)];
        yield [str_repeat('1', 81) . 'x'];
        yield [str_repeat('-', 81)];
        yield [str_repeat('1', 80) . '*'];
        // Only the ASCII digits 1-9 are cell values.
        yield ['٥' . str_repeat('.', 80)];
        yield ['５' . str_repeat('.', 80)];
        yield [implode("\n", self::EASY_FORMATTED)]; // the formatted output isn't valid input
    }

    #[DataProvider('badPuzzles')]
    public function testParseRejects(string $bad): void
    {
        $this->expectException(\InvalidArgumentException::class);
        C05::parse($bad);
    }

    public function testIsValidBoxBoundaries(): void
    {
        $grid = C05::parse(str_repeat('0', 81));
        $grid[0][3] = 5; // top-middle box
        $grid[3][0] = 5; // middle-left box
        self::assertTrue(C05::isValid($grid));
        $grid[8][8] = 9;
        $grid[6][6] = 9; // same bottom-right box
        self::assertFalse(C05::isValid($grid));
    }

    public function testIsValidAcceptsAFullSolution(): void
    {
        self::assertTrue(C05::isValid(C05::solve(C05::parse(self::EASY))));
    }

    /** @return iterable<array{string}> */
    public static function invalidGivens(): iterable
    {
        yield ['5' . str_repeat('.', 26) . '5']; // column
        yield ['5' . str_repeat('.', 9) . '5']; // box
    }

    #[DataProvider('invalidGivens')]
    public function testSolveRejectsInvalidGivens(string $puzzle): void
    {
        self::assertNull(C05::solve(C05::parse(str_pad($puzzle, 81, '.'))));
    }

    public function testSolveReturnsTheSameGridForASolvedPuzzle(): void
    {
        $solved = C05::solve(C05::parse(self::EASY));
        self::assertSame($solved, C05::solve($solved));
    }

    public function testSolveOneBlank(): void
    {
        $puzzle = C05::solve(C05::parse(self::EASY));
        $puzzle[4][4] = 0;
        self::checkSolution($puzzle, C05::solve($puzzle));
    }

    public function testSolveDoesNotMutateOnFailure(): void
    {
        $puzzle = C05::parse(str_pad(self::DEAD_CENTRE, 81, '.'));
        $before = $puzzle;
        self::assertNull(C05::solve($puzzle));
        self::assertSame($before, $puzzle);
    }

    public function testFormatGridFullOutput(): void
    {
        $text = C05::formatGrid(C05::parse(self::EASY));
        self::assertSame(implode("\n", self::EASY_FORMATTED), $text); // no trailing spaces or newline
    }

    public function testFormatGridOfASolution(): void
    {
        $lines = explode("\n", C05::formatGrid(C05::solve(C05::parse(self::EASY))));
        self::assertSame('5 3 4 | 6 7 8 | 9 1 2', $lines[0]);
        self::assertStringNotContainsString('.', implode('', $lines));
    }

    #[DataProvider('hardPuzzles')]
    public function testHardPuzzlesAreFast(string $cells): void
    {
        $puzzle = C05::parse($cells);
        $started = hrtime(true);
        $solution = C05::solve($puzzle);
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::checkSolution($puzzle, $solution);
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.1fs - prune the search', $elapsed));
    }

    public function testDeadCellIsFoundFast(): void
    {
        $puzzle = C05::parse(str_pad(self::DEAD_CENTRE, 81, '.'));
        $started = hrtime(true);
        $result = C05::solve($puzzle);
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertNull($result);
        self::assertLessThan(
            self::TIME_LIMIT,
            $elapsed,
            sprintf('took %.1fs - fill the most constrained cell first', $elapsed),
        );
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
