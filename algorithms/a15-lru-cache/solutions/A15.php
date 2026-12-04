<?php

declare(strict_types=1);

namespace Exercises\A15;

/** Doubly linked list node used by the manual LRUCache. */
final class Node
{
    public ?Node $prev = null;
    public ?Node $next = null;

    public function __construct(public int|string|null $key = null, public mixed $value = null)
    {
    }
}

/** A15 — LRU cache: reference solution. Capacity-limited, array + hand-written doubly linked list, O(1) ops. */
final class LRUCache implements \Countable
{
    /** @var array<int|string, Node> */
    private array $nodes = [];
    private readonly Node $head;
    private readonly Node $tail;

    public function __construct(private readonly int $capacity)
    {
        $this->head = new Node();
        $this->tail = new Node();
        $this->head->next = $this->tail;
        $this->tail->prev = $this->head;
    }

    /** Returns the value for $key, or -1; a hit counts as a use. */
    public function get(int|string $key): mixed
    {
        $node = $this->nodes[$key] ?? null;
        if ($node === null) {
            return -1;
        }
        $this->unlink($node);
        $this->pushFront($node);
        return $node->value;
    }

    /** Inserts or updates $key; an update counts as a use. */
    public function put(int|string $key, mixed $value): void
    {
        $node = $this->nodes[$key] ?? null;
        if ($node !== null) {
            $node->value = $value;
            $this->unlink($node);
            $this->pushFront($node);
            return;
        }

        $node = new Node($key, $value);
        $this->nodes[$key] = $node;
        $this->pushFront($node);
        if (count($this->nodes) > $this->capacity) {
            $lru = $this->tail->prev;
            $this->unlink($lru);
            unset($this->nodes[$lru->key]);
        }
    }

    public function count(): int
    {
        return count($this->nodes);
    }

    private function unlink(Node $node): void
    {
        $node->prev->next = $node->next;
        $node->next->prev = $node->prev;
    }

    private function pushFront(Node $node): void
    {
        $node->prev = $this->head;
        $node->next = $this->head->next;
        $this->head->next->prev = $node;
        $this->head->next = $node;
    }
}

/** Same cache built on a plain array, which keeps its keys in insertion order, for comparison. */
final class ArrayLRUCache implements \Countable
{
    /** @var array<int|string, mixed> least recently used first */
    private array $data = [];

    public function __construct(private readonly int $capacity)
    {
    }

    /** Returns the value for $key, or -1; a hit counts as a use. */
    public function get(int|string $key): mixed
    {
        if (!array_key_exists($key, $this->data)) {
            return -1;
        }
        $value = $this->data[$key];
        // Removing the key and adding it again moves it to the end.
        unset($this->data[$key]);
        $this->data[$key] = $value;
        return $value;
    }

    /** Inserts or updates $key; an update counts as a use. */
    public function put(int|string $key, mixed $value): void
    {
        unset($this->data[$key]);
        $this->data[$key] = $value;
        if (count($this->data) > $this->capacity) {
            unset($this->data[array_key_first($this->data)]);
        }
    }

    public function count(): int
    {
        return count($this->data);
    }
}
