// Package a15 is A15 — LRU cache: reference solution, both required variants.
package a15

import "container/list"

// node is a doubly linked list node used by LRUCache.
type node[K comparable, V any] struct {
	key        K
	value      V
	prev, next *node[K, V]
}

// LRUCache is a capacity-limited LRU cache: a map plus a hand-written doubly linked list,
// O(1) per operation. The list runs from head (most recently used) to tail (least).
type LRUCache[K comparable, V any] struct {
	capacity   int
	nodes      map[K]*node[K, V]
	head, tail *node[K, V] // sentinels
}

// NewLRUCache returns an empty LRUCache that holds at most capacity entries.
func NewLRUCache[K comparable, V any](capacity int) *LRUCache[K, V] {
	c := &LRUCache[K, V]{
		capacity: capacity,
		nodes:    make(map[K]*node[K, V], capacity),
		head:     &node[K, V]{},
		tail:     &node[K, V]{},
	}
	c.head.next = c.tail
	c.tail.prev = c.head
	return c
}

func (c *LRUCache[K, V]) unlink(n *node[K, V]) {
	n.prev.next = n.next
	n.next.prev = n.prev
}

func (c *LRUCache[K, V]) pushFront(n *node[K, V]) {
	n.prev = c.head
	n.next = c.head.next
	c.head.next.prev = n
	c.head.next = n
}

// Get returns the value for key and true, or the zero value and false if key is missing.
// A hit counts as a use.
func (c *LRUCache[K, V]) Get(key K) (V, bool) {
	n, ok := c.nodes[key]
	if !ok {
		var zero V
		return zero, false
	}
	c.unlink(n)
	c.pushFront(n)
	return n.value, true
}

// Put inserts or updates key. An update counts as a use.
func (c *LRUCache[K, V]) Put(key K, value V) {
	if n, ok := c.nodes[key]; ok {
		n.value = value
		c.unlink(n)
		c.pushFront(n)
		return
	}

	n := &node[K, V]{key: key, value: value}
	c.nodes[key] = n
	c.pushFront(n)
	if len(c.nodes) > c.capacity {
		lru := c.tail.prev
		c.unlink(lru)
		delete(c.nodes, lru.key)
	}
}

// Len returns the number of stored entries.
func (c *LRUCache[K, V]) Len() int {
	return len(c.nodes)
}

// entry is what ListLRUCache stores in each list element.
type entry[K comparable, V any] struct {
	key   K
	value V
}

// ListLRUCache is the same cache built on container/list, for comparison. The front of
// the list is the most recently used entry.
type ListLRUCache[K comparable, V any] struct {
	capacity int
	elements map[K]*list.Element
	order    *list.List
}

// NewListLRUCache returns an empty ListLRUCache that holds at most capacity entries.
func NewListLRUCache[K comparable, V any](capacity int) *ListLRUCache[K, V] {
	return &ListLRUCache[K, V]{
		capacity: capacity,
		elements: make(map[K]*list.Element, capacity),
		order:    list.New(),
	}
}

// Get returns the value for key and true, or the zero value and false if key is missing.
// A hit counts as a use.
func (c *ListLRUCache[K, V]) Get(key K) (V, bool) {
	e, ok := c.elements[key]
	if !ok {
		var zero V
		return zero, false
	}
	c.order.MoveToFront(e)
	return e.Value.(*entry[K, V]).value, true
}

// Put inserts or updates key. An update counts as a use.
func (c *ListLRUCache[K, V]) Put(key K, value V) {
	if e, ok := c.elements[key]; ok {
		e.Value.(*entry[K, V]).value = value
		c.order.MoveToFront(e)
		return
	}

	c.elements[key] = c.order.PushFront(&entry[K, V]{key, value})
	if c.order.Len() > c.capacity {
		lru := c.order.Back()
		c.order.Remove(lru)
		delete(c.elements, lru.Value.(*entry[K, V]).key)
	}
}

// Len returns the number of stored entries.
func (c *ListLRUCache[K, V]) Len() int {
	return c.order.Len()
}
