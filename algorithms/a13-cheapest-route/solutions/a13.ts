/** A13 — Cheapest route: reference solution. */

/**
 * Returns the cheapest cost and route from start to goal.
 *
 * Dijkstra with predecessor links: O((V + E) log V) time, O(V) space.
 */
export function shortestPath(
  graph: ReadonlyMap<string, ReadonlyMap<string, number>>,
  start: string,
  goal: string,
): [number, string[]] {
  if (start === goal) {
    return [0, [start]];
  }

  const distances = new Map<string, number>([[start, 0]]);
  const previous = new Map<string, string>();
  const visited = new Set<string>();
  const heap = new MinHeap();
  heap.push(0, start);

  while (heap.size > 0) {
    const [cost, node] = heap.pop();
    if (node === goal) {
      break;
    }
    if (visited.has(node)) {
      continue;
    }
    visited.add(node);
    for (const [neighbour, weight] of graph.get(node) ?? []) {
      const candidate = cost + weight;
      if (candidate < (distances.get(neighbour) ?? Infinity)) {
        distances.set(neighbour, candidate);
        previous.set(neighbour, node);
        heap.push(candidate, neighbour);
      }
    }
  }

  const total = distances.get(goal);
  if (total === undefined) {
    return [Infinity, []];
  }

  const route = [goal];
  while (route[route.length - 1] !== start) {
    route.push(previous.get(route[route.length - 1])!);
  }
  return [total, route.reverse()];
}

/** Binary min-heap of [cost, node] entries, JavaScript has no built-in priority queue. */
class MinHeap {
  private readonly items: [number, string][] = [];

  get size(): number {
    return this.items.length;
  }

  push(cost: number, node: string): void {
    const items = this.items;
    let i = items.push([cost, node]) - 1;
    while (i > 0) {
      const parent = (i - 1) >> 1;
      if (items[parent][0] <= items[i][0]) {
        break;
      }
      [items[parent], items[i]] = [items[i], items[parent]];
      i = parent;
    }
  }

  /** Removes and returns the entry with the lowest cost. The heap must not be empty. */
  pop(): [number, string] {
    const items = this.items;
    const top = items[0];
    const last = items.pop()!;
    if (items.length > 0) {
      items[0] = last;
      let i = 0;
      for (;;) {
        const left = 2 * i + 1;
        const right = left + 1;
        let smallest = i;
        if (left < items.length && items[left][0] < items[smallest][0]) {
          smallest = left;
        }
        if (right < items.length && items[right][0] < items[smallest][0]) {
          smallest = right;
        }
        if (smallest === i) {
          break;
        }
        [items[smallest], items[i]] = [items[i], items[smallest]];
        i = smallest;
      }
    }
    return top;
  }
}
