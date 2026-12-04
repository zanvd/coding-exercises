<?php

declare(strict_types=1);

namespace Exercises\C01;

/** C1 — Text stats CLI: reference solution. */
final class C01
{
    private const string USAGE = 'usage: C01.php PATH [--top N] [--json]';

    /**
     * Lowercases the text and returns the words made of letters, digits and apostrophes.
     *
     * @return list<string>
     */
    public static function tokenize(string $text): array
    {
        preg_match_all("/[a-z0-9']+/", strtolower($text), $matches);
        $words = array_map(static fn(string $word): string => trim($word, "'"), $matches[0]);
        return array_values(array_filter($words, static fn(string $word): bool => $word !== ''));
    }

    /**
     * Returns line, word, uniqueness and top-word statistics for $text.
     *
     * @return array{lines: int, words: int, unique: int, avg_word_length: float, top: list<array{string, int}>}
     */
    public static function stats(string $text, int $top = 5): array
    {
        $words = self::tokenize($text);
        $ranked = [];
        foreach (array_count_values($words) as $word => $count) {
            $ranked[] = [(string) $word, $count]; // a numeric word such as "2" comes back as an int key
        }
        usort($ranked, static fn(array $a, array $b): int => $b[1] <=> $a[1] ?: strcmp($a[0], $b[0]));
        $average = $words === [] ? 0.0 : round(array_sum(array_map(strlen(...), $words)) / count($words), 2);

        return [
            'lines' => self::countLines($text),
            'words' => count($words),
            'unique' => count($ranked),
            'avg_word_length' => $average,
            'top' => array_slice($ranked, 0, $top),
        ];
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
        $path = null;
        $top = 5;
        $json = false;
        for ($i = 0; $i < count($args); $i++) {
            $arg = $args[$i];
            if ($arg === '--json') {
                $json = true;
            } elseif ($arg === '--top' || str_starts_with($arg, '--top=')) {
                $value = $arg === '--top' ? $args[++$i] ?? null : substr($arg, strlen('--top='));
                $top = filter_var($value, FILTER_VALIDATE_INT);
                if ($top === false) {
                    return self::usageError($stderr, 'argument --top: expected an integer');
                }
            } elseif ($path === null && ($arg === '-' || !str_starts_with($arg, '-'))) {
                $path = $arg;
            } else {
                return self::usageError($stderr, "unrecognized argument: $arg");
            }
        }
        if ($path === null) {
            return self::usageError($stderr, 'the PATH argument is required');
        }

        if ($path === '-') {
            $text = stream_get_contents($stdin);
        } elseif (is_file($path)) {
            $text = file_get_contents($path);
        } else {
            fwrite($stderr, "error: $path not found\n");
            return 1;
        }

        $result = self::stats($text, $top);
        if ($json) {
            fwrite($stdout, json_encode($result, JSON_PRESERVE_ZERO_FRACTION | JSON_THROW_ON_ERROR) . "\n");
            return 0;
        }

        $report = "lines: {$result['lines']}\n"
            . "words: {$result['words']}\n"
            . "unique: {$result['unique']}\n"
            // json_encode keeps the ".0" of a whole number, which a string conversion drops.
            . 'avg_word_length: ' . json_encode($result['avg_word_length'], JSON_PRESERVE_ZERO_FRACTION) . "\n"
            . "top:\n";
        foreach ($result['top'] as [$word, $count]) {
            $report .= "  $word: $count\n";
        }
        fwrite($stdout, $report);
        return 0;
    }

    /**
     * Counts lines the way Python's str.splitlines() does: a final line break doesn't start another line.
     * The breaks are \r\n, \n, \r, \v, \f, \x1c-\x1e, and U+0085, U+2028 and U+2029 written as UTF-8 bytes,
     * so the pattern works on any bytes.
     */
    private static function countLines(string $text): int
    {
        $lines = preg_split('/\r\n|[\n\r\x0b\x0c\x1c-\x1e]|\xc2\x85|\xe2\x80[\xa8\xa9]/', $text);
        return count($lines) - (end($lines) === '' ? 1 : 0);
    }

    /** @param resource $stderr */
    private static function usageError($stderr, string $message): int
    {
        fwrite($stderr, self::USAGE . "\nerror: $message\n");
        return 2;
    }
}

// Run as a script: the exit status is main's return value.
if (get_included_files()[0] === __FILE__) {
    exit(C01::main(array_slice($_SERVER['argv'], 1)));
}
