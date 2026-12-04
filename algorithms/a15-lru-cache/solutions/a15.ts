/** A15 — LRU cache: reference solution, both required variants. */

/** Doubly linked list node used by the manual LRUCache. */
class ListNode<K, V> {
  prev: ListNode<K, V> = this;
  next: ListNode<K, V> = this;

  constructor(
    readonly key: K,
    public value: V,
  ) {}
}

/** Capacity-limited LRU cache: Map + hand-written doubly linked list, O(1) ops. */
export class LRUCache<K, V> {
  private readonly nodes = new Map<K, ListNode<K, V>>();
  // Sentinels around the list, most recently used first, so unlinking never has to check for the ends. They never
  // hold an entry, so their key and value are never read.
  private readonly head = new ListNode<K, V>(undefined as K, undefined as V);
  private readonly tail = new ListNode<K, V>(undefined as K, undefined as V);

  constructor(private readonly capacity: number) {
    this.head.next = this.tail;
    this.tail.prev = this.head;
  }

  /** Returns the value for key, or -1; a hit counts as a use. */
  get(key: K): V | -1 {
    const node = this.nodes.get(key);
    if (node === undefined) {
      return -1;
    }
    this.unlink(node);
    this.pushFront(node);
    return node.value;
  }

  /** Inserts or updates key; an update counts as a use. */
  put(key: K, value: V): void {
    const existing = this.nodes.get(key);
    if (existing !== undefined) {
      existing.value = value;
      this.unlink(existing);
      this.pushFront(existing);
      return;
    }

    const node = new ListNode(key, value);
    this.nodes.set(key, node);
    this.pushFront(node);
    if (this.nodes.size > this.capacity) {
      const lru = this.tail.prev;
      this.unlink(lru);
      this.nodes.delete(lru.key);
    }
  }

  /** The number of stored entries. */
  get size(): number {
    return this.nodes.size;
  }

  private unlink(node: ListNode<K, V>): void {
    node.prev.next = node.next;
    node.next.prev = node.prev;
  }

  private pushFront(node: ListNode<K, V>): void {
    node.prev = this.head;
    node.next = this.head.next;
    this.head.next.prev = node;
    this.head.next = node;
  }
}

/** Same cache built on a Map's insertion order, for comparison. */
export class MapLRUCache<K, V> {
  // The first key is the least recently used, the last one the most recently used.
  private readonly data = new Map<K, V>();

  constructor(private readonly capacity: number) {}

  /** Returns the value for key, or -1; a hit counts as a use. */
  get(key: K): V | -1 {
    if (!this.data.has(key)) {
      return -1;
    }
    const value = this.data.get(key) as V;
    this.data.delete(key);
    this.data.set(key, value);
    return value;
  }

  /** Inserts or updates key; an update counts as a use. */
  put(key: K, value: V): void {
    // Deleting first moves an existing key to the end when it is set again.
    this.data.delete(key);
    this.data.set(key, value);
    if (this.data.size > this.capacity) {
      this.data.delete(this.data.keys().next().value as K);
    }
  }

  /** The number of stored entries. */
  get size(): number {
    return this.data.size;
  }
}
