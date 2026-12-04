<?php

declare(strict_types=1);

namespace Exercises\A09;

require_once __DIR__ . '/A09.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Suite tests for A9 — Count islands (algorithms/a09-count-islands). */
final class A09SuiteTest extends TestCase
{
    // Higher than Python's 1 s, since a PHP function call costs more.
    private const float TIME_LIMIT = 2.0;

    /**
     * One island that winds through every row, as long as a path can be.
     *
     * @return list<string>
     */
    private static function snake(int $size): array
    {
        $rows = [];
        for ($row = 0; $row < $size; $row++) {
            $rows[] = match (true) {
                $row % 2 === 0 => str_repeat('1', $size),
                $row % 4 === 1 => str_repeat('0', $size - 1) . '1',
                default => '1' . str_repeat('0', $size - 1),
            };
        }
        return $rows;
    }

    /** @return list<string> */
    private static function checkerboard(int $size): array
    {
        $even = substr(str_repeat('10', $size), 0, $size);
        $odd = substr(str_repeat('01', $size), 0, $size);
        $rows = [];
        for ($row = 0; $row < $size; $row++) {
            $rows[] = $row % 2 === 0 ? $even : $odd;
        }
        return $rows;
    }

    /** @return iterable<array{list<string>, int}> */
    public static function edgeCases(): iterable
    {
        yield [['0'], 0];
        yield [['000', '000'], 0];
        yield [['10101'], 3];
        yield [['1', '0', '1'], 2];
        yield [['111'], 1];
        yield [['1', '1', '1'], 1];
        // Edges don't wrap around to the other side.
        yield [['1001'], 2];
        yield [['1', '0', '0', '1'], 2];
        // Diagonal neighbours are separate islands.
        yield [['10', '01'], 2];
        yield [['01', '10'], 2];
        // Non-square grids, in both orientations.
        yield [['11', '00', '11', '00', '01'], 3];
        yield [['10001', '11011'], 2];
        // Water inside an island doesn't split it.
        yield [['111', '101', '111'], 1];
        yield [['11111', '10001', '10101', '10001', '11111'], 2];
    }

    /** @param list<string> $grid */
    #[DataProvider('edgeCases')]
    public function testEdgeCases(array $grid, int $expected): void
    {
        self::assertSame($expected, A09::numIslands($grid));
    }

    public function testDoesNotMutateInput(): void
    {
        $grid = ['11000', '11000', '00100', '00011'];
        A09::numIslands($grid);
        self::assertSame(['11000', '11000', '00100', '00011'], $grid, 'input was mutated');
    }

    public function testLongSnakeIsOneIsland(): void
    {
        self::assertSame(1, A09::numIslands(self::snake(300)));
    }

    public function testCheckerboardHasNoConnections(): void
    {
        self::assertSame(45_000, A09::numIslands(self::checkerboard(300)));
    }

    /** @return iterable<string, array{list<string>, int}> */
    public static function largeGrids(): iterable
    {
        yield 'snake' => [self::snake(300), 1];
        yield 'checkerboard' => [self::checkerboard(300), 45_000];
        yield 'full' => [array_fill(0, 300, str_repeat('1', 300)), 1];
    }

    /** @param list<string> $grid */
    #[DataProvider('largeGrids')]
    public function testLargeGridsAreFast(array $grid, int $expected): void
    {
        $started = hrtime(true);
        $result = A09::numIslands($grid);
        $elapsed = (hrtime(true) - $started) / 1e9;
        self::assertSame($expected, $result);
        self::assertLessThan(self::TIME_LIMIT, $elapsed, sprintf('took %.3fs - visit each cell once', $elapsed));
    }
}
