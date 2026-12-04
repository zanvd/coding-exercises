---
id: a13
title: Cheapest route
tier: 3
skills: [graphs, dijkstra, heaps]
time: "O((V + E) log V)"
space: "O(V)"
---

# A13 — Cheapest route

**Tier:** 3 — Advanced
**Skills:** graphs, Dijkstra, heaps
**Target:** O((V + E) log V) time, O(V) space

## Task

`graph` maps each node to its neighbors and the costs of the directed edges to them, all
non-negative. Return the total cost and the path of the cheapest route, or an infinite
cost and an empty path if `goal` is unreachable (the Contract table gives each
language's form). Nodes may appear only as neighbors, like `H` below.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `a13.py` | `shortest_path(graph: dict[str, dict[str, int]], start: str, goal: str) -> tuple[float, list[str]]` |
| Go | `a13.go` | `func ShortestPath(graph map[string]map[string]int, start, goal string) (cost int, path []string, ok bool)` (`ok` is false, with a nil path, when unreachable) |
| PHP | `A13.php` | `A13::shortestPath(array $graph, string $start, string $goal): array` (`array<string, array<string, int>>` in, `[cost, path]` out, `[INF, []]` when unreachable) |
| TypeScript | `a13.ts` | `shortestPath(graph: ReadonlyMap<string, ReadonlyMap<string, number>>, start: string, goal: string): [number, string[]]` |

## Rules and edge cases

- Edges are directed; a route may not traverse an edge backwards.
- Costs are non-negative integers, and so is the returned total of a reachable goal.
- The path includes both `start` and `goal`, in travel order.
- `start == goal` returns `(0, [start])`.
- A node with no outgoing edges is still a valid goal if it can be reached.
- A node may appear only as a neighbor and still be reachable, e.g. `H` in the example
  graph.
- If several routes tie for the lowest cost, any one of them is a valid answer. The unit
  tests use a graph where every expected route is unique.
- Unreachable goals return the infinite-cost, empty-path result, not an exception.

## Examples

Using this graph (the Python form; each language's test builds it with its own map type):

```python
graph = {
    "A": {"B": 4, "C": 2},
    "B": {"D": 5},
    "C": {"B": 1, "D": 8, "E": 10},
    "D": {"E": 2, "F": 6},
    "E": {"F": 2},
    "F": {"H": 3},
    "G": {"A": 1},
}
```

| Input | Result |
| --- | --- |
| `graph, "A", "F"` | `(12, ["A", "C", "B", "D", "E", "F"])` |
| `graph, "C", "E"` | `(8, ["C", "B", "D", "E"])` |
| `graph, "A", "H"` | `(15, ["A", "C", "B", "D", "E", "F", "H"])` |
| `graph, "A", "A"` | `(0, ["A"])` |
| `graph, "A", "G"` | infinite cost, `[]` |

The examples come from the course's assertion block and are illustrative, not the full
test set. The hidden suite in `suite/` checks more.

## Complexity

Target: `O((V + E) log V)` time using Dijkstra's algorithm. Write one sentence explaining
why your solution meets it.
