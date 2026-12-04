<?php

declare(strict_types=1);

namespace Exercises\C04;

/** Thrown when rollback or commit is called with no open transaction. */
final class NoTransaction extends \RuntimeException
{
}

/** A key-value store with nested transactions. */
final class KVStore
{
    public function set(string $key, string $value): void
    {
        throw new \LogicException('implement KVStore::set');
    }

    public function get(string $key): ?string
    {
        throw new \LogicException('implement KVStore::get');
    }

    public function delete(string $key): bool
    {
        throw new \LogicException('implement KVStore::delete');
    }

    public function count(string $value): int
    {
        throw new \LogicException('implement KVStore::count');
    }

    public function begin(): void
    {
        throw new \LogicException('implement KVStore::begin');
    }

    public function rollback(): void
    {
        throw new \LogicException('implement KVStore::rollback');
    }

    public function commit(): void
    {
        throw new \LogicException('implement KVStore::commit');
    }
}

/**
 * C4 — Transactional key-value store.
 *
 * Implement KVStore above and a command-script runner.
 */
final class C04
{
    /**
     * Executes one command per line on a fresh store and returns the output lines.
     *
     * @return list<string>
     */
    public static function run(string $script): array
    {
        throw new \LogicException('implement run');
    }
}
