<?php

declare(strict_types=1);

namespace Exercises\C01;

require_once __DIR__ . '/C01.php';

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Suite tests for C1 — Text stats CLI (challenges/c01-text-stats-cli). */
final class C01SuiteTest extends TestCase
{
    private const string SAMPLE = "The cat sat.\nThe cat ran away!\nThe end";
    private const string REPORT = "lines: 3\nwords: 9\nunique: 6\navg_word_length: 3.11\ntop:\n  the: 3\n  cat: 2\n";

    private string $dir;

    protected function setUp(): void
    {
        $this->dir = sys_get_temp_dir() . '/c01-' . bin2hex(random_bytes(6));
        mkdir($this->dir);
    }

    protected function tearDown(): void
    {
        array_map(unlink(...), glob($this->dir . '/*'));
        rmdir($this->dir);
    }

    /** @return iterable<array{string, list<string>}> */
    public static function tokenizeCases(): iterable
    {
        yield ['Hello WORLD hello', ['hello', 'world', 'hello']];
        yield ["rock'n'roll o'clock", ["rock'n'roll", "o'clock"]];
        yield ["'''hi'''", ['hi']];
        yield ["' '' '''", []];
        // Underscores and hyphens separate words.
        yield ['snake_case kebab-case', ['snake', 'case', 'kebab', 'case']];
        yield ["tabs\tand\nnewlines\r\nhere", ['tabs', 'and', 'newlines', 'here']];
        yield ['route66 4x4', ['route66', '4x4']];
        // Only ASCII letters and digits make up words.
        yield ['naïve Café', ['na', 've', 'caf']];
        yield ['x²', ['x']];
        yield ['...!?', []];
    }

    /** @param list<string> $expected */
    #[DataProvider('tokenizeCases')]
    public function testTokenizeEdgeCases(string $text, array $expected): void
    {
        self::assertSame($expected, C01::tokenize($text));
    }

    /** @return iterable<array{string, int}> */
    public static function lineCases(): iterable
    {
        yield ['one line', 1];
        // A trailing newline doesn't start another line.
        yield ["a\nb\n", 2];
        yield ["\n\n", 2];
        yield ["a\r\nb", 2];
        yield ["a\rb", 2];
    }

    #[DataProvider('lineCases')]
    public function testLineCountMatchesSplitlines(string $text, int $lines): void
    {
        self::assertSame($lines, C01::stats($text)['lines']);
    }

    public function testTopDefaultsToFive(): void
    {
        $text = 'a a a a a a b b b b b c c c c d d d e e f g';
        self::assertSame([['a', 6], ['b', 5], ['c', 4], ['d', 3], ['e', 2]], C01::stats($text)['top']);
    }

    public function testTopLongerThanUniqueAndZero(): void
    {
        self::assertSame([['b', 2], ['a', 1]], C01::stats('b a b', top: 10)['top']);
        self::assertSame([], C01::stats('b a b', top: 0)['top']);
    }

    public function testNumericWordsStayStrings(): void
    {
        self::assertSame([['10', 2], ['9', 1]], C01::stats('9 10 10')['top']);
    }

    public function testAverageIsARoundedFloat(): void
    {
        self::assertSame(1.67, C01::stats('a bb bb')['avg_word_length']);
        self::assertSame(2.0, C01::stats('ab cd')['avg_word_length']);
    }

    public function testWordsAreCountedCaseInsensitively(): void
    {
        $result = C01::stats('Cat cat CAT dog');
        self::assertSame(4, $result['words']);
        self::assertSame(2, $result['unique']);
        self::assertSame(['cat', 3], $result['top'][0]);
    }

    public function testTextWithoutWords(): void
    {
        self::assertSame([
            'lines' => 2,
            'words' => 0,
            'unique' => 0,
            'avg_word_length' => 0.0,
            'top' => [],
        ], C01::stats("!!! ...\n---"));
    }

    public function testCliJsonIsExactlyJsonEncode(): void
    {
        [$code, $out] = $this->runMain([$this->write('sample.txt', self::SAMPLE), '--json']);
        self::assertSame(0, $code);
        self::assertSame(json_encode(C01::stats(self::SAMPLE), JSON_PRESERVE_ZERO_FRACTION) . "\n", $out);
    }

    public function testCliJsonKeepsTheFractionOfAWholeAverage(): void
    {
        [, $out] = $this->runMain([$this->write('words.txt', 'ab cd'), '--json']);
        self::assertStringContainsString('"avg_word_length":2.0', $out);
    }

    public function testCliOptionsBeforeThePath(): void
    {
        [$code, $out] = $this->runMain(['--top', '1', '--json', $this->write('sample.txt', self::SAMPLE)]);
        self::assertSame(0, $code);
        self::assertSame([['the', 3]], json_decode($out, true, flags: JSON_THROW_ON_ERROR)['top']);
    }

    public function testCliDefaultTopIsFive(): void
    {
        [$code, $out] = $this->runMain([$this->write('words.txt', 'a b c d e f g'), '--json']);
        self::assertSame(0, $code);
        self::assertCount(5, json_decode($out, true, flags: JSON_THROW_ON_ERROR)['top']);
    }

    public function testCliEmptyFileReport(): void
    {
        [$code, $out] = $this->runMain([$this->write('empty.txt', '')]);
        self::assertSame(0, $code);
        self::assertSame("lines: 0\nwords: 0\nunique: 0\navg_word_length: 0.0\ntop:\n", $out);
    }

    public function testCliStdinPlainReport(): void
    {
        [$code, $out] = $this->runMain(['-', '--top', '2'], stdin: self::SAMPLE);
        self::assertSame(0, $code);
        self::assertSame(self::REPORT, $out);
    }

    public function testCliMissingFileMessage(): void
    {
        $missing = $this->dir . '/nope.txt';
        [$code, $out, $err] = $this->runMain([$missing]);
        self::assertSame(1, $code);
        self::assertSame('', $out);
        self::assertSame("error: $missing not found\n", $err);
    }

    public function testRunsAsAScript(): void
    {
        [$code, $out] = $this->runScript([$this->write('sample.txt', self::SAMPLE), '--top', '2']);
        self::assertSame(0, $code);
        self::assertSame(self::REPORT, $out);
    }

    public function testScriptReadsStdin(): void
    {
        [$code, $out] = $this->runScript(['-', '--json'], stdin: "hello hello world\n");
        self::assertSame(0, $code);
        self::assertSame(2, json_decode($out, true, flags: JSON_THROW_ON_ERROR)['unique']);
    }

    public function testScriptExitStatusForMissingFile(): void
    {
        $missing = $this->dir . '/nope.txt';
        [$code, $out, $err] = $this->runScript([$missing]);
        self::assertSame(1, $code);
        self::assertSame('', $out);
        self::assertSame("error: $missing not found\n", $err);
    }

    private function write(string $name, string $contents): string
    {
        $path = $this->dir . '/' . $name;
        file_put_contents($path, $contents);
        return $path;
    }

    /**
     * Calls C01::main with in-memory streams and returns its exit code, stdout and stderr.
     *
     * @param list<string> $args
     * @return array{int, string, string}
     */
    private function runMain(array $args, string $stdin = ''): array
    {
        [$in, $out, $err] = [fopen('php://memory', 'w+'), fopen('php://memory', 'w+'), fopen('php://memory', 'w+')];
        fwrite($in, $stdin);
        rewind($in);
        $code = C01::main($args, $in, $out, $err);
        rewind($out);
        rewind($err);
        return [$code, stream_get_contents($out), stream_get_contents($err)];
    }

    /**
     * Runs C01.php as a script in a new PHP process and returns its exit status, stdout and stderr.
     *
     * @param list<string> $args
     * @return array{int, string, string}
     */
    private function runScript(array $args, string $stdin = ''): array
    {
        $process = proc_open(
            [PHP_BINARY, __DIR__ . '/C01.php', ...$args],
            [['pipe', 'r'], ['pipe', 'w'], ['pipe', 'w']],
            $pipes,
        );
        fwrite($pipes[0], $stdin);
        fclose($pipes[0]);
        $out = stream_get_contents($pipes[1]);
        $err = stream_get_contents($pipes[2]);
        fclose($pipes[1]);
        fclose($pipes[2]);
        return [proc_close($process), $out, $err];
    }
}
