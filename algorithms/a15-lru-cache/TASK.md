---
id: a15
title: LRU cache
tier: 3
skills: [design, hash-map, linked-list]
time: "O(1) per get/put"
---

# A15 — LRU cache

**Tier:** 3 — Advanced
**Skills:** design, hash map, linked list
**Target:** O(1) time per `get` / `put`

## Task

Build a fixed-capacity cache with `get(key)` (returns the value, or a miss marker if
missing; the Contract table gives each language's), the cache's size and `put(key, value)`. Both must be O(1). When full, evict the
least-recently *used* key; a `get` or an update counts as a use. Do it twice: first with
the language's library ordered map or list, then with a plain hash map plus a doubly linked
list you write yourself.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `a15.py` | `LRUCache(capacity)` with `get(key)`, `put(key, value)`, `__len__()`; also `OrderedDictLRUCache(capacity)` with the same API |
| Go | `a15.go` | `NewLRUCache[K comparable, V any](capacity int) *LRUCache[K, V]` with `Get(key K) (V, bool)`, `Put(key K, value V)`, `Len() int`; also `NewListLRUCache` returning a `*ListLRUCache[K, V]` (built on `container/list`) with the same API |
| PHP | `A15.php` | `new LRUCache(int $capacity)` with `get(int\|string $key): mixed`, `put(int\|string $key, mixed $value): void`, `count(): int`; also `ArrayLRUCache(int $capacity)` with the same API |
| TypeScript | `a15.ts` | `LRUCache<K, V>` (constructor `capacity: number`) with `get(key: K): V \| -1`, `put(key: K, value: V): void` and a `size` getter; also `MapLRUCache<K, V>` with the same API |

Rules for the two classes:

- `LRUCache` is the required implementation: a plain hash map from key to node plus a
  doubly linked list you write yourself. The tests exercise `LRUCache`.
- The second class (`OrderedDictLRUCache` in Python) is the same cache built on a library
  ordered map or list. It must
  behave identically; the hidden suite may compare the two.
- Both classes are part of the contract; do not leave one unimplemented.

## Rules and edge cases

- The capacity is a positive integer fixed at construction.
- `get` of a missing key returns the miss marker (`-1` in Python) and does not change the eviction order.
- A `get` of a present key marks it as most recently used.
- `put` of an existing key updates the value and marks it as most recently used; it does
  not increase the size.
- `put` of a new key at capacity evicts the least recently used key first.
- The size (`len(cache)` in Python) reports the number of stored entries, which is at most the capacity.
- A capacity-1 cache keeps only the most recent key.
- A timed test performs 200,000 operations on a capacity-1000 cache and requires the
  whole loop to finish in under 1 second.

## Examples

| Operation | Result |
| --- | --- |
| `c = LRUCache(2)`; `c.put(1, 1)`; `c.put(2, 2)` | — |
| `c.get(1)` | `1` (1 is now most recently used) |
| `c.put(3, 3)` | evicts 2 |
| `c.get(2)` | `-1` |
| `c.put(4, 4)` | evicts 1 |
| `c.get(1)` | `-1` |
| `c.get(3)`, `c.get(4)` | `3`, `4` |
| `c.put(3, 30)`; `c.put(5, 5)` | update counts as use; 5 evicts 4 |
| `c.get(4)`, `c.get(3)`, `c.get(5)` | `-1`, `30`, `5` |
| `len(c)` | `2` |

The examples come from the course's assertion block and are illustrative, not the full
test set. The hidden suite in `suite/` checks more.

## Complexity

Target: `O(1)` average time per operation for both classes. Write one sentence explaining
why your solution meets it.
