# A15 — LRU cache

## Approach

Both classes keep a hash map from key to an entry and maintain recency order. The
library-backed class uses an insertion-ordered map: a hit moves the key to the end and
eviction removes the oldest key.

`LRUCache` builds the same structure by hand. Each node has `key`, `value`, `prev` and
`next`; two sentinel nodes bracket the list, with the most recently used node directly
after `head` and the least recently used directly before `tail`. A hash map maps each
key to its node. `get` and `put` unlink a node and relink it at the front; eviction
removes `tail.prev` from the list and the hash map.

## Why it is correct

The recency list is ordered from most to least recently used, and every `get` hit or
`put` update moves the affected node to the front, so the ordering always reflects the
true use order. A new key is inserted at the front; if the size then exceeds capacity,
the node at the back is exactly the least recently used entry, so removing it implements
the required eviction. The hash map guarantees unique keys and O(1) node lookup, so the
list operations never need a search.

## Complexity

- Time: O(1) average per operation — hash lookup plus a constant number of pointer
  updates; eviction is O(1).
- Space: O(capacity) — one hash-map entry and one node per stored key, plus two
  sentinels.

## Alternatives considered

- Keeping a list of keys in recency order: a hit or eviction at the front is O(1), but
  moving an arbitrary key is O(n) without a linked list.
- A function-memoization cache from the standard library: implements caching for a function, not an addressable cache with
  `get`/`put`/`len`, so it cannot satisfy the contract.
- Timestamp-based eviction: needs ordering or a scan to find the minimum timestamp,
  breaking the O(1) bound.

## Language notes

### Python

`OrderedDict` already provides the linked-list behaviour, so the comparison class is only
a few lines; writing the manual version shows what `move_to_end`/`popitem` do internally.
`__slots__` on the manual node reduces per-entry overhead, which matters for a cache that
can hold thousands of entries. The sentinels remove the empty-list and single-element
special cases from `_unlink`.

### Go

The cache is generic, `LRUCache[K comparable, V any]`, and is built with
`NewLRUCache[K, V](capacity)`, Go's constructor convention. Methods use a pointer receiver
so that every caller shares one cache. `-1` can't signal a miss for an arbitrary `V`, so
`Get` returns `(V, bool)` as a map lookup does: `(zero, false)` on a miss. A stored zero
value such as `0` or `""` is therefore distinguishable from a miss. Go has no `__len__`,
so the size is the `Len()` method.

Go has no `OrderedDict`. `ListLRUCache` uses `container/list`, the standard library's
doubly linked list, with a `map[K]*list.Element` beside it, so it plays the same role. The
list holds `any` values, so each `Value` is stored as an `*entry[K, V]` and type-asserted
on the way out. The entry keeps the key as well, because eviction takes the element off the
back of the list and needs its key to delete the map entry. Both variants keep the front of
the list as the most recently used entry.

### PHP

PHP has no `OrderedDict`, but an array already keeps its keys in insertion order, so
`ArrayLRUCache` is that array. A use is `unset($this->data[$key])` followed by assigning
the key again, which puts it at the end, and `array_key_first` finds the oldest key to
evict. Both are O(1) on average. The first element of an array with holes is found by
skipping the holes, but PHP rebuilds the table once they pile up, so the cost stays small.

Array keys can only be `int|string`, and `"1"` and `1` are the same key. The hand-written
`LRUCache` shares that limit, because its lookup table is an array too. The nodes point to
each other in both directions, which makes reference cycles that PHP frees with its cycle
collector instead of right when the cache goes out of scope. `Node` is a class in the
exercise's namespace, and `$this->nodes[$key] ?? null` tells a miss from a stored value,
since the array holds nodes and never `null`. The cache implements `\Countable`, so
`count($cache)` plays the part of Python's `len(cache)`.

### TypeScript

The size is a getter, `get size()`, which is how JavaScript collections expose it and the
counterpart of Python's `__len__`. The classes are generic in the key and the value type,
and `get` returns `V | -1`, so a caller has to narrow before using the value. A `Map`
compares keys by SameValueZero: primitives by value (and `NaN` equals `NaN`), objects and
arrays by reference. A tuple such as `[1, 2]` is therefore a different key each time it is
written out, unlike a Python tuple.

`get` returns `-1` for a miss, so a cached `undefined`, `null` or `0` has to be told apart
by looking the key up first (`map.get(key) === undefined` can't distinguish a miss from a
stored `undefined`, so the code checks `has`, or the node). The manual variant's sentinel
nodes hold no entry, so their key and value are cast from `undefined` once, which keeps
every real node's fields non-optional.

JavaScript has no `OrderedDict`, but a `Map` iterates in insertion order, and deleting a
key then setting it again moves it to the end. The first key, from
`map.keys().next().value`, is therefore the least recently used one. That is why the
second variant is called `MapLRUCache`.
