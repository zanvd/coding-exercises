/**
 * A15 — LRU cache.
 *
 * Implement a fixed-capacity least-recently-used cache twice: LRUCache with a Map from key
 * to a hand-written doubly linked list node, and MapLRUCache that relies on a Map
 * remembering the order its keys were inserted in.
 */

export class LRUCache<K, V> {
  constructor(capacity: number) {
    throw new Error("implement LRUCache");
  }

  /** Returns the value for key, or -1; a hit counts as a use. */
  get(key: K): V | -1 {
    throw new Error("implement LRUCache.get");
  }

  /** Inserts or updates key; an update counts as a use. */
  put(key: K, value: V): void {
    throw new Error("implement LRUCache.put");
  }

  /** The number of stored entries. */
  get size(): number {
    throw new Error("implement LRUCache.size");
  }
}

export class MapLRUCache<K, V> {
  constructor(capacity: number) {
    throw new Error("implement MapLRUCache");
  }

  /** Returns the value for key, or -1; a hit counts as a use. */
  get(key: K): V | -1 {
    throw new Error("implement MapLRUCache.get");
  }

  /** Inserts or updates key; an update counts as a use. */
  put(key: K, value: V): void {
    throw new Error("implement MapLRUCache.put");
  }

  /** The number of stored entries. */
  get size(): number {
    throw new Error("implement MapLRUCache.size");
  }
}
