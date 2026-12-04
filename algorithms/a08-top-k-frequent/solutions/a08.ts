/** A8 — Top-k frequent: reference solution. */

/** A value and how often it occurs. */
type Entry = { value: number; count: number };

/** Returns true if a ranks before b: higher count first, then smaller value. */
function ranksBefore(a: Entry, b: Entry): boolean {
  return a.count !== b.count ? a.count > b.count : a.value < b.value;
}

/**
 * Returns the k most frequent values, ties broken by smaller value.
 *
 * Count, then keep the best k in a bounded heap whose root is the worst of them: O(n log k) time, O(n) space.
 */
export function topKFrequent(nums: number[], k: number): number[] {
  const counts = new Map<number, number>();
  for (const value of nums) {
    counts.set(value, (counts.get(value) ?? 0) + 1);
  }

  // Binary heap in an array; the root, heap[0], ranks last of the entries kept.
  const heap: Entry[] = [];
  for (const [value, count] of counts) {
    const entry = { value, count };
    if (heap.length < k) {
      heap.push(entry);
      siftUp(heap, heap.length - 1);
    } else if (ranksBefore(entry, heap[0])) {
      heap[0] = entry;
      siftDown(heap, 0);
    }
  }

  return heap.sort((a, b) => (ranksBefore(a, b) ? -1 : 1)).map((entry) => entry.value);
}

/** Moves heap[i] up until its parent ranks no earlier than it. */
function siftUp(heap: Entry[], i: number): void {
  while (i > 0) {
    const parent = (i - 1) >> 1;
    if (!ranksBefore(heap[parent], heap[i])) {
      break;
    }
    [heap[parent], heap[i]] = [heap[i], heap[parent]];
    i = parent;
  }
}

/** Moves heap[i] down until both its children rank no later than it. */
function siftDown(heap: Entry[], i: number): void {
  for (;;) {
    let worst = i;
    for (const child of [2 * i + 1, 2 * i + 2]) {
      if (child < heap.length && ranksBefore(heap[worst], heap[child])) {
        worst = child;
      }
    }
    if (worst === i) {
      return;
    }
    [heap[worst], heap[i]] = [heap[i], heap[worst]];
    i = worst;
  }
}
