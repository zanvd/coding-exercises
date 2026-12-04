---
id: a14
title: Course order
tier: 3
skills: [graphs, topological-sort]
time: "O(V + E)"
space: "O(V + E)"
---

# A14 — Course order

**Tier:** 3 — Advanced
**Skills:** graphs, topological sort
**Target:** O(V + E) time, O(V + E) space

## Task

There are `n` courses numbered `0..n-1`. Each pair `(course, prereq)` means `prereq` must
come first. Return any valid order, or `[]` if none exists. The last test is a
100,000-course chain.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `a14.py` | `course_order(n: int, prereqs: list[tuple[int, int]]) -> list[int]` |
| Go | `a14.go` | `func CourseOrder(n int, prereqs [][2]int) []int` (`prereqs` is a list of `{course, prereq}` pairs; `nil` when there is a cycle) |
| PHP | `A14.php` | `A14::courseOrder(int $n, array $prereqs): array` (`prereqs` is a list of `[course, prereq]` pairs) |
| TypeScript | `a14.ts` | `courseOrder(n: number, prereqs: ReadonlyArray<readonly [number, number]>): number[]` |

## Rules and edge cases

- The result is a permutation of `0..n-1` in which every `prereq` appears before its
  course.
- Any valid order is accepted; there is no required tie-breaking or traversal order.
- If the prerequisites contain a cycle, return `[]`.
- A self-loop such as `(0, 0)` is a cycle and returns `[]`.
- When there are no prerequisites, any permutation is valid, including `0, 1, 2, …`.
- A chain of 100,000 courses must be handled. An iterative algorithm is required in
  practice: a recursive depth-first search over that chain overflows the call stack (for
  example Python's recursion limit of about 1,000).

## Examples

| Input | Result |
| --- | --- |
| `n=2, prereqs=[(1, 0)]` | `[0, 1]` |
| `n=4, prereqs=[(1, 0), (2, 0), (3, 1), (3, 2)]` | any valid order, e.g. `[0, 1, 2, 3]` |
| `n=2, prereqs=[(1, 0), (0, 1)]` | `[]` |
| `n=3, prereqs=[]` | any permutation, e.g. `[0, 1, 2]` |
| `n=1, prereqs=[(0, 0)]` | `[]` |
| `n=3, prereqs=[(1, 0), (2, 1), (1, 2)]` | `[]` |

The examples come from the course's assertion block and are illustrative, not the full
test set. The hidden suite in `suite/` checks more. The course's own checker is kept in
the test file as a helper that checks an order against the prerequisites.

## Complexity

Target: `O(V + E)` time. Write one sentence explaining why your solution meets it.
