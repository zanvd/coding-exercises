<?php

declare(strict_types=1);

namespace Exercises\C01;

require_once __DIR__ . '/C01.php';

use PHPUnit\Framework\TestCase;

/** Tests for C1 — Text stats CLI (challenges/c01-text-stats-cli). */
final class C01Test extends TestCase
{
    private const string SAMPLE = "The cat sat.\nThe cat ran away!\nThe end";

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

    public function testTokenize(): void
    {
        self::assertSame(["don't", 'stop', "it's", '2', 'am'], C01::tokenize("Don't stop—it's 2 AM!"));
        self::assertSame(['quoted', 'words'], C01::tokenize("'quoted' words''"));
        self::assertSame([], C01::tokenize(''));
    }

    public function testStats(): void
    {
        self::assertSame([
            'lines' => 3,
            'words' => 9,
            'unique' => 6,
            'avg_word_length' => 3.11,
            'top' => [['the', 3], ['cat', 2]],
        ], C01::stats(self::SAMPLE, top: 2));
    }

    public function testStatsEmpty(): void
    {
        self::assertSame([
            'lines' => 0,
            'words' => 0,
            'unique' => 0,
            'avg_word_length' => 0.0,
            'top' => [],
        ], C01::stats(''));
    }

    public function testTiesAreAlphabetical(): void
    {
        self::assertSame([['a', 2], ['b', 2]], C01::stats('b a b a c', top: 2)['top']);
    }

    public function testCliTextReport(): void
    {
        $file = $this->write('sample.txt', self::SAMPLE);
        [$code, $out] = $this->runMain([$file, '--top', '2']);
        self::assertSame(0, $code);
        self::assertSame("lines: 3\nwords: 9\nunique: 6\navg_word_length: 3.11\ntop:\n  the: 3\n  cat: 2\n", $out);
    }

    public function testCliJson(): void
    {
        $file = $this->write('sample.txt', self::SAMPLE);
        [$code, $out] = $this->runMain([$file, '--json', '--top', '1']);
        self::assertSame(0, $code);
        self::assertSame([['the', 3]], json_decode($out, true, flags: JSON_THROW_ON_ERROR)['top']);
    }

    public function testCliStdin(): void
    {
        [$code, $out] = $this->runMain(['-', '--json'], stdin: "hello hello world\n");
        self::assertSame(0, $code);
        self::assertSame(3, json_decode($out, true, flags: JSON_THROW_ON_ERROR)['words']);
    }

    public function testCliMissingFile(): void
    {
        [$code, $out, $err] = $this->runMain([$this->dir . '/nope.txt']);
        self::assertSame(1, $code);
        self::assertSame('', $out);
        self::assertStringContainsString('not found', $err);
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
}
