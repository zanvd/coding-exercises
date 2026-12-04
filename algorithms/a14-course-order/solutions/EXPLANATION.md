# A14 — Course order

## Approach

Build the prerequisite graph as `prereq -> course` edges and compute each course's
in-degree. Queue every course with in-degree zero, repeatedly emit a queued course and
decrement the in-degree of its dependants, enqueuing any that reach zero. If the emitted
count is less than `n`, the remaining courses form a cycle and the answer is `[]`.
Duplicate prerequisite pairs are collapsed with a set so they cannot inflate in-degrees.

## Why it is correct

Kahn's algorithm emits a course only after all of its prerequisites have been emitted, so
the emitted sequence always satisfies every prerequisite edge. If the graph is acyclic,
every remaining subgraph has a source, so the queue never runs dry before all courses are
emitted. If a cycle remains, no course in the cycle can ever reach in-degree zero, so the
emitted count is smaller than `n` and returning `[]` is correct.

## Complexity

- Time: O(V + E) — building the graph and in-degrees, then visiting each course and edge
  once.
- Space: O(V + E) — adjacency lists, in-degree array, queue and output.

## Alternatives considered

- Recursive DFS with a three-colour cycle check: also O(V + E), but a 100,000-course chain
  exceeds typical recursion limits.
- Repeatedly scanning for courses whose prerequisites are all placed: O(V² + E), too slow
  for the large chain and unnecessary.

## Language notes

### Python

`collections.deque` gives O(1) pops from the front. Using a `set` for the prerequisite
pairs makes the in-degree counts robust against repeated lines without changing the
asymptotics. An integer count per course is enough; the emitted `order` list also acts as
the output.

### Go

The prerequisites are `[][2]int`, an array of two ints per pair, which is a comparable
value type with no per-pair allocation. Duplicate pairs need no deduplication: each copy
adds one to the in-degree and one entry to the dependants list, so each copy is also
decremented once. Collapsing them with a `map[[2]int]struct{}` would only add hashing work.

The output slice doubles as the queue. The loop reads `order[head]` and appends newly ready
courses to the end, so no separate queue is needed, and it is preallocated with capacity
`n`. Reslicing a `queue = queue[1:]` would work too, but the index makes the fixed size
explicit. A cycle returns `nil`; callers should check `len(order) == 0`, which also covers
`n == 0`. Go stacks grow on demand, so a recursive DFS would not overflow on the
100,000-course chain as it does in Python, but it is slower and allocates.

### PHP

The edges are a list of `[course, prereq]` arrays, unpacked in the `foreach` header with
`[$course, $prereq]`. `array_fill(0, $n, [])` gives `$n` empty adjacency lists, and it
also works for `$n = 0`, while `range(0, $n - 1)` would give `[0, -1]` there. The result
array doubles as the queue: an index walks over it while newly ready courses are appended,
so there is no `SplQueue` and nothing is shifted. `array_shift` would be O(n) per call and
make the loop quadratic.

A repeated pair is added to the adjacency list twice and counted in the in-degree twice,
and it is removed twice when its prerequisite is placed, so deduplicating is not needed.
The loop is iterative, since a recursive search over a 100,000-course chain would exhaust
the stack.

### TypeScript

`Array.prototype.shift` is O(n) on a large array in some engines, and a queue built on it
would make the long chains quadratic. The returned `order` array is the queue itself: courses
are appended as they become ready, and an index `next` marks the front, so no separate
queue and no deduplication are needed. A repeated pair adds its edge and its in-degree
twice, and taking the prerequisite undoes both, so the counts stay consistent. A deque
isn't needed because nothing is removed from the front.

Everything is iterative, since a recursive search over a 100,000-course chain would
overflow the call stack long before it finished, as JavaScript's limit is around ten
thousand frames. `Array.from({ length: n }, () => [])` builds `n` distinct adjacency
arrays, whereas `new Array(n).fill([])` would share one array between all courses.
`prereqs` is typed `ReadonlyArray<readonly [number, number]>`, so the function can't
mutate it and callers may pass tuple literals.
