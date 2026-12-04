<?php

declare(strict_types=1);

namespace Exercises\C01;

/**
 * C1 — Text stats CLI.
 *
 * Tokenize text and report word statistics. The file is loaded by the tests and also runs
 * as a script: php C01.php PATH [--top N] [--json]
 */
final class C01
{
    /**
     * Lowercases the text and returns the words made of letters, digits and apostrophes.
     *
     * @return list<string>
     */
    public static function tokenize(string $text): array
    {
        throw new \LogicException('implement tokenize');
    }

    /**
     * Returns line, word, uniqueness and top-word statistics for $text.
     *
     * @return array{lines: int, words: int, unique: int, avg_word_length: float, top: list<array{string, int}>}
     */
    public static function stats(string $text, int $top = 5): array
    {
        throw new \LogicException('implement stats');
    }

    /**
     * Runs the CLI with $args (the arguments after the script name) and returns its exit code.
     *
     * @param list<string> $args
     * @param resource $stdin
     * @param resource $stdout
     * @param resource $stderr
     */
    public static function main(array $args, $stdin = STDIN, $stdout = STDOUT, $stderr = STDERR): int
    {
        throw new \LogicException('implement main');
    }
}

// Run as a script: the exit status is main's return value.
if (get_included_files()[0] === __FILE__) {
    exit(C01::main(array_slice($_SERVER['argv'], 1)));
}
