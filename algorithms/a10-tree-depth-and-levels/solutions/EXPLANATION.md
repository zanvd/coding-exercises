# A10 — Tree depth & levels

## Approach

`max_depth` recurses: an empty tree has depth 0 and any other node contributes one plus
the larger of its children's depths. `level_order` uses a queue, but processes the queue's
length at the start of each round so that one round corresponds to exactly one level.

## Why it is correct

The depth recurrence counts the nodes on the longest path: every root-to-leaf path is one
node plus a path in exactly one child, so the maximum is one plus the maximum child
depth. For `level_order`, all nodes at depth d are enqueued while processing depth d-1;
using the queue length before the round ensures the items enqueued during the round are
not consumed until the next iteration, so each inner list is exactly one level, in
left-to-right order.

## Complexity

- Time: O(n) for each function — every node is visited exactly once.
- Space: O(n) worst case — the recursion stack for a skewed tree, or the queue holding
  the widest level.

## Alternatives considered

- Computing both answers in one traversal: possible, but the two functions have separate
  contracts and the tests call them independently.
- An explicit stack for depth: avoids recursion limits but is less readable; the task
  caps trees at 500 levels, and recursion is the natural expression of the recurrence.
- A recursive level-order that passes a depth argument and appends into a result list:
  correct, but it hides the level grouping compared with the queue-based version.

## Language notes

### Python

`collections.deque` gives O(1) `popleft`, unlike list `pop(0)`. The given `build_tree`
uses the same structure, so the test inputs and the implementation share one convention
for missing children.

### Go

`TreeNode` holds pointers, so a missing child is a `nil` pointer, and `MaxDepth(nil)` and
`LevelOrder(nil)` need no special type. `BuildTree` takes `[]any` so tests can write `nil`
for a missing child next to ints; it type-asserts each value with `values[i].(int)`.
The queue is a slice: each round walks the current level and collects the children into a
fresh slice, so no `popleft` and no length snapshot are needed, and the level slice is
sized up front with `make([]int, 0, len(queue))`. `LevelOrder(nil)` returns an empty
slice; a nil `[][]int` would also be a correct empty result, and the tests treat the two
as equal.

### PHP

`TreeNode` is a class with promoted constructor properties, and `?TreeNode` is the type of
a child that may be missing. Objects are handles: the functions get the node itself, not
a copy, so nothing is copied, and the functions must not modify the tree. `assertEquals` in
the tests compares two trees property by property, where `assertSame` would only accept
the same object.

`levelOrder` needs no queue class. It keeps two arrays, the current level and the next
one, and swaps them after each round, so a level's length is just `count($current)`. An
`SplQueue` is the closer match to the queue in the description, and `array_shift` on a
plain array is O(n) per call, which makes the loop O(n²). The `$values[$i] !== null` checks
in `buildTree` are strict because `0` is a value, and `0 == null` is true in PHP.

### TypeScript

Missing children are `null`, not `undefined`, so `TreeNode` declares `left` and `right` as
`TreeNode | null` and the checks are `!== null`. The level-by-level traversal doesn't need a
queue: an array holding the current level is mapped to its values, and the next level is
built from the children of its nodes. There is no O(1) `popleft` on an array (`shift()` may
move every element), so the code avoids it; `buildTree` walks an index into its queue
instead. Test comparisons use `toEqual`, which compares class
instances by their fields, like the Python dataclass's `==`.
