/** A14 — Course order: reference solution. */

/**
 * Returns any valid topological order, or [] when no order exists.
 *
 * Kahn's algorithm, iterative so long chains are safe: O(V + E) time and space.
 */
export function courseOrder(n: number, prereqs: ReadonlyArray<readonly [number, number]>): number[] {
  const dependants: number[][] = Array.from({ length: n }, () => []);
  const inDegree = new Array<number>(n).fill(0);
  // A repeated pair adds its edge and its in-degree twice, and both are undone when the prerequisite is taken.
  for (const [course, prereq] of prereqs) {
    dependants[prereq].push(course);
    inDegree[course]++;
  }

  // The order doubles as the queue: courses before `next` are taken, the rest are waiting.
  const order: number[] = [];
  for (let course = 0; course < n; course++) {
    if (inDegree[course] === 0) {
      order.push(course);
    }
  }
  for (let next = 0; next < order.length; next++) {
    for (const dependant of dependants[order[next]]) {
      if (--inDegree[dependant] === 0) {
        order.push(dependant);
      }
    }
  }

  return order.length === n ? order : [];
}
