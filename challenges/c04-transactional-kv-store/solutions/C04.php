<?php

declare(strict_types=1);

namespace Exercises\C04;

/** Thrown when rollback or commit is called with no open transaction. */
final class NoTransaction extends \RuntimeException
{
}

/** A key-value store with O(1) counts and nested undo-log transactions. */
final class KVStore
{
    /** @var array<string, string> */
    private array $values = [];

    /** @var array<string, int> how many keys hold each value; values no key holds are removed */
    private array $counts = [];

    /** @var list<list<array{string, ?string}>> per open transaction, each change's key and previous value */
    private array $transactions = [];

    public function set(string $key, string $value): void
    {
        $this->record($key);
        $this->remove($key);
        $this->put($key, $value);
    }

    public function get(string $key): ?string
    {
        return $this->values[$key] ?? null;
    }

    public function delete(string $key): bool
    {
        if (!isset($this->values[$key])) {
            return false;
        }
        $this->record($key);
        $this->remove($key);
        return true;
    }

    public function count(string $value): int
    {
        return $this->counts[$value] ?? 0;
    }

    public function begin(): void
    {
        $this->transactions[] = [];
    }

    public function rollback(): void
    {
        $changes = array_pop($this->transactions) ?? throw new NoTransaction('no transaction to roll back');
        foreach (array_reverse($changes) as [$key, $old]) {
            $this->remove($key);
            if ($old !== null) {
                $this->put($key, $old);
            }
        }
    }

    public function commit(): void
    {
        if ($this->transactions === []) {
            throw new NoTransaction('no transaction to commit');
        }
        $this->transactions = [];
    }

    /** Remembers the current value of $key in the innermost open transaction, if there is one. */
    private function record(string $key): void
    {
        if ($this->transactions !== []) {
            $this->transactions[array_key_last($this->transactions)][] = [$key, $this->values[$key] ?? null];
        }
    }

    private function put(string $key, string $value): void
    {
        $this->values[$key] = $value;
        $this->counts[$value] = ($this->counts[$value] ?? 0) + 1;
    }

    /** Removes $key and its value's count, if the key exists. */
    private function remove(string $key): void
    {
        if (!isset($this->values[$key])) {
            return;
        }
        $value = $this->values[$key];
        unset($this->values[$key]);
        if (--$this->counts[$value] === 0) {
            unset($this->counts[$value]);
        }
    }
}

/** C4 — Transactional key-value store: reference solution. */
final class C04
{
    private const array ARITY = [
        'SET' => 2,
        'GET' => 1,
        'DELETE' => 1,
        'COUNT' => 1,
        'BEGIN' => 0,
        'ROLLBACK' => 0,
        'COMMIT' => 0,
    ];

    /**
     * Executes one command per line on a fresh store and returns the output lines.
     *
     * @return list<string>
     */
    public static function run(string $script): array
    {
        $store = new KVStore();
        $output = [];
        // Not \R: without the u flag it also matches the byte 0x85, which occurs inside UTF-8 characters.
        foreach (preg_split('/\r\n?|\n/', $script) as $line) {
            $parts = preg_split('/\s+/', $line, -1, PREG_SPLIT_NO_EMPTY);
            if ($parts === []) {
                continue;
            }

            $name = array_shift($parts);
            $command = strtoupper($name);
            if (!isset(self::ARITY[$command])) {
                $output[] = "ERROR unknown command $name";
                continue;
            }
            if (count($parts) !== self::ARITY[$command]) {
                $output[] = "ERROR wrong number of arguments for $command";
                continue;
            }

            try {
                match ($command) {
                    'SET' => $store->set($parts[0], $parts[1]),
                    'GET' => $output[] = $store->get($parts[0]) ?? 'NULL',
                    'DELETE' => $store->delete($parts[0]),
                    'COUNT' => $output[] = (string) $store->count($parts[0]),
                    'BEGIN' => $store->begin(),
                    'ROLLBACK' => $store->rollback(),
                    'COMMIT' => $store->commit(),
                };
            } catch (NoTransaction) {
                $output[] = 'NO TRANSACTION';
            }
        }
        return $output;
    }
}
