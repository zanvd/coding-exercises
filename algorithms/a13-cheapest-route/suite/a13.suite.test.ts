import { expect, test } from "vitest";

import { shortestPath } from "./a13.ts";

const TIME_LIMIT = 1.0;

type Graph = Map<string, Map<string, number>>;

/** Builds a graph from nested object literals. */
function graphOf(edges: Record<string, Record<string, number>>): Graph {
  return new Map(Object.entries(edges).map(([node, out]) => [node, new Map(Object.entries(out))]));
}

/** Returns the cost of walking path along the graph's edges. */
function routeCost(graph: Graph, path: string[]): number {
  let total = 0;
  for (let i = 1; i < path.length; i++) {
    total += graph.get(path[i - 1])!.get(path[i])!;
  }
  return total;
}

/** Returns a deterministic generator of numbers in [0, 1) (mulberry32). */
function seededRandom(seed: number): () => number {
  return () => {
    seed = (seed + 0x6d2b79f5) | 0;
    let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 2 ** 32;
  };
}

test.each([
  // The cheapest first edge doesn't lead to the cheapest route.
  [{ S: { A: 1, B: 2 }, A: { G: 10 }, B: { G: 1 } }, [3, ["S", "B", "G"]]],
  // Fewest edges isn't cheapest.
  [{ S: { G: 10, A: 1 }, A: { B: 1 }, B: { G: 1 } }, [3, ["S", "A", "B", "G"]]],
  // A node first reached expensively must be relaxed when a cheaper way appears.
  [{ S: { A: 5, B: 1 }, B: { A: 1 }, A: { G: 1 } }, [3, ["S", "B", "A", "G"]]],
  // Stop when the goal is settled, not when it's first discovered.
  [{ S: { G: 10, A: 1 }, A: { G: 1 } }, [2, ["S", "A", "G"]]],
  // Zero-cost edges.
  [{ S: { A: 0 }, A: { G: 0 } }, [0, ["S", "A", "G"]]],
  // Cycles don't loop forever.
  [{ S: { A: 1 }, A: { S: 1, G: 5 } }, [6, ["S", "A", "G"]]],
])("edge case %j", (edges, expected) => {
  expect(shortestPath(graphOf(edges), "S", "G")).toEqual(expected);
});

test.each([
  // Edges are directed.
  [{ A: { B: 1 } }, "B", "A"],
  // The start has no outgoing edges.
  [{ A: { B: 1 } }, "C", "A"],
  // The goal isn't in the graph at all.
  [{ A: { B: 1 } }, "A", "Z"],
  [{}, "A", "B"],
])("unreachable %j from %j to %j", (edges, start, goal) => {
  expect(shortestPath(graphOf(edges), start, goal)).toEqual([Infinity, []]);
});

test("start equals goal outside the graph", () => {
  expect(shortestPath(new Map(), "X", "X")).toEqual([0, ["X"]]);
});

test("ties return any cheapest route", () => {
  const graph = graphOf({ S: { A: 2, B: 1 }, A: { G: 1 }, B: { G: 2 } });
  const [cost, path] = shortestPath(graph, "S", "G");
  expect(cost).toBe(3);
  expect([
    ["S", "A", "G"],
    ["S", "B", "G"],
  ]).toContainEqual(path);
});

test("does not mutate the input", () => {
  const graph = graphOf({ A: { B: 4, C: 2 }, B: { D: 5 }, C: { B: 1, D: 8 } });
  const before = structuredClone(graph);
  shortestPath(graph, "A", "D");
  shortestPath(graph, "A", "Z");
  expect(graph, "the graph was mutated").toEqual(before);
});

/** Returns the cheapest cost from start to every reachable node, by relaxing every edge repeatedly. */
function bellmanFord(graph: Graph, start: string): Map<string, number> {
  const costs = new Map([[start, 0]]);
  for (let round = 0; round <= graph.size; round++) {
    for (const [node, edges] of graph) {
      const cost = costs.get(node);
      if (cost === undefined) {
        continue;
      }
      for (const [neighbour, weight] of edges) {
        if (cost + weight < (costs.get(neighbour) ?? Infinity)) {
          costs.set(neighbour, cost + weight);
        }
      }
    }
  }
  return costs;
}

test("random graphs match Bellman-Ford", () => {
  const random = seededRandom(13);
  const randint = (low: number, high: number) => low + Math.floor(random() * (high - low + 1));
  for (let n = 0; n < 100; n++) {
    const nodes = Array.from({ length: randint(3, 9) }, (_, i) => `n${i}`);
    const graph: Graph = new Map();
    for (const node of nodes) {
      const edges = new Map<string, number>();
      for (let k = randint(0, 3); k > 0; k--) {
        edges.set(nodes[randint(0, nodes.length - 1)], randint(0, 9));
      }
      graph.set(node, edges);
    }
    const start = nodes[randint(0, nodes.length - 1)];
    const goal = nodes[randint(0, nodes.length - 1)];
    const expected = bellmanFord(graph, start).get(goal) ?? Infinity;
    const [cost, path] = shortestPath(graph, start, goal);
    expect(cost, `${start} -> ${goal}`).toBe(expected);
    if (expected === Infinity) {
      expect(path).toEqual([]);
    } else {
      expect(path[0]).toBe(start);
      expect(path[path.length - 1]).toBe(goal);
      expect(routeCost(graph, path)).toBe(cost);
    }
  }
});

test("large grid is fast", () => {
  const size = 200;
  const graph: Graph = new Map();
  for (let row = 0; row < size; row++) {
    for (let col = 0; col < size; col++) {
      const edges = new Map<string, number>();
      for (const [dr, dc] of [[1, 0], [-1, 0], [0, 1], [0, -1]]) {
        if (row + dr >= 0 && row + dr < size && col + dc >= 0 && col + dc < size) {
          edges.set(`${row + dr},${col + dc}`, 1);
        }
      }
      graph.set(`${row},${col}`, edges);
    }
  }
  const started = performance.now();
  const [cost, path] = shortestPath(graph, "0,0", `${size - 1},${size - 1}`);
  const elapsed = (performance.now() - started) / 1000;
  expect(cost).toBe(2 * (size - 1));
  expect(routeCost(graph, path)).toBe(cost);
  expect(elapsed, `took ${elapsed.toFixed(3)}s - use a priority queue`).toBeLessThan(TIME_LIMIT);
});

test("long chain is fast", () => {
  const n = 100_000;
  const graph: Graph = new Map();
  for (let i = 0; i < n; i++) {
    graph.set(String(i), new Map([[String(i + 1), 1]]));
  }
  const started = performance.now();
  const [cost, path] = shortestPath(graph, "0", String(n));
  const elapsed = (performance.now() - started) / 1000;
  expect(cost).toBe(n);
  expect(path).toEqual(Array.from({ length: n + 1 }, (_, i) => String(i)));
  expect(elapsed, `took ${elapsed.toFixed(3)}s - rebuild the route iteratively`).toBeLessThan(TIME_LIMIT);
});
