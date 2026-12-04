<?php

declare(strict_types=1);

namespace Exercises\A15;

/**
 * A15 — LRU cache.
 *
 * Implement a fixed-capacity least-recently-used cache twice: LRUCache with an array plus a
 * hand-written doubly linked list, and ArrayLRUCache with nothing but an array, which keeps
 * its keys in insertion order. Keys are ints or strings, and PHP treats "1" and 1 as the
 * same key.
 */
final class LRUCache implements \Countable
{
    public function __construct(int $capacity)
    {
        throw new \LogicException('implement LRUCache');
    }

    /** Returns the value for $key, or -1; a hit counts as a use. */
    public function get(int|string $key): mixed
    {
        throw new \LogicException('implement LRUCache::get');
    }

    /** Inserts or updates $key; an update counts as a use. */
    public function put(int|string $key, mixed $value): void
    {
        throw new \LogicException('implement LRUCache::put');
    }

    public function count(): int
    {
        throw new \LogicException('implement LRUCache::count');
    }
}

final class ArrayLRUCache implements \Countable
{
    public function __construct(int $capacity)
    {
        throw new \LogicException('implement ArrayLRUCache');
    }

    /** Returns the value for $key, or -1; a hit counts as a use. */
    public function get(int|string $key): mixed
    {
        throw new \LogicException('implement ArrayLRUCache::get');
    }

    /** Inserts or updates $key; an update counts as a use. */
    public function put(int|string $key, mixed $value): void
    {
        throw new \LogicException('implement ArrayLRUCache::put');
    }

    public function count(): int
    {
        throw new \LogicException('implement ArrayLRUCache::count');
    }
}
