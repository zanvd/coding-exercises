# A13 — Cheapest route

## Approach

Run Dijkstra's algorithm from `start` with a binary heap keyed by distance. Settle nodes
in increasing distance order, recording each node's predecessor when a cheaper path is
found. Stop when `goal` is settled, then walk the predecessor chain backwards and reverse
it to obtain the route.

## Why it is correct

Dijkstra settles a node only when its shortest distance is final: because all edge costs
are non-negative, no later path through an unsettled node can be cheaper than the current
heap minimum. Recording the predecessor on every improvement therefore captures an edge
on a cheapest path to that node. Walking predecessors from the settled goal reaches
`start` and yields a path whose edge costs sum to the recorded distance. If the heap
empties without settling the goal, no path exists, so an infinite cost with an empty route is correct.

## Complexity

- Time: O((V + E) log V) — each edge can cause one heap push, and each pop/push is
  O(log V); nodes may be popped once more after stale entries.
- Space: O(V) — distances, predecessors, visited set and heap are each linear in the
  number of nodes (the heap may hold O(E) entries in the worst case).

## Alternatives considered

- Breadth-first search: only correct when all edge costs are equal.
- Bellman–Ford: O(V × E), correct even with negative edges, but the task guarantees
  non-negative costs and asks for the faster bound.
- Floyd–Warshall: computes all pairs at O(V³), far more work than one source and one goal.

## Language notes

### Python

`heapq` is a min-heap, so distances need no negation. Skipping a popped node that is
already settled avoids reprocessing stale heap entries; the `visited` set makes that
check explicit. Route reconstruction uses `previous[node]` only for settled nodes.

### Go

`container/heap` is not a heap type but a set of functions over `heap.Interface`, so the
solution defines `minHeap` with `Len`, `Less` and `Swap`, plus `Push` and `Pop` on a
pointer receiver. Call `heap.Push(h, x)` and `heap.Pop(h)`, not the methods directly: `Pop`
only removes the last element, and `heap.Pop` moves the minimum there first. Both take and
return `any`, so a pop needs a type assertion back to `entry`.

There is no decrease-key, so a cheaper path pushes a second entry for the node. A popped
entry whose cost is above `distances[node]` is stale and skipped, which replaces the
`visited` set. An infinite cost has no `int` form, so an unreachable goal is reported as
`ok == false` with a nil path. Reading `graph[node]` for a node with no entry gives a nil
map, and ranging over it does nothing, so no existence check is needed. Map iteration
order is random, which is allowed since any cheapest route is valid.

### PHP

The graph is an `array<string, array<string, int>>`, and an array key that is a decimal
integer string, such as `"7"`, is stored as the int `7`. `foreach ($edges as $neighbour =>
$weight)` then gives an int, which breaks the `string` types and `===` comparisons, so the
solution casts every neighbour back with `(string)`. Without it a graph of numeric node
names returns `[7, 8]` instead of `["7", "8"]`.

PHP has no plain min-queue. `SplPriorityQueue` is a max-heap with no
defined order between equal priorities, so the solution uses `SplMinHeap` with `[cost,
node]` pairs, which PHP compares element by element, cost first. Arrays are values, so
`$graph` can't be mutated by the callee, and `INF` is a float constant that `===` compares
as expected. Following `$previous` back from the goal in a loop and calling
`array_reverse` keeps the route rebuild iterative, safe for a 100,000-node chain.

### TypeScript

JavaScript has no built-in priority queue, so the solution carries a small binary min-heap
of `[cost, node]` entries. It pushes a new entry for every improvement instead of
decreasing a key, which is why a popped node that is already settled is skipped.

The graph is a `Map<string, Map<string, number>>`, typed `ReadonlyMap` in the signature so
the function can't mutate it. A plain object would work for lookups too, but a node named
`constructor` or `__proto__` would then find inherited properties. A `Map` has no such
keys, and iterating it with `for (const [neighbour, weight] of ...)` is the idiom for the
edges. `graph.get(node) ?? []` covers a node that only appears as a neighbour, as the
empty iterable has no edges. The unreachable goal is `Infinity`, the same value as
Python's `math.inf`, and the result is a `[number, string[]]` tuple. Compare tuples in
tests with `toEqual`, not `toBe`.
