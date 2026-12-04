// Package a15 is A15 — LRU cache.
//
// Implement a fixed-capacity least-recently-used cache twice: LRUCache with a map plus a
// hand-written doubly linked list, and ListLRUCache with the standard library's
// container/list.
package a15

// LRUCache is a least-recently-used cache of at most capacity entries, built on a map and
// a doubly linked list you write yourself. Add the fields it needs.
type LRUCache[K comparable, V any] struct{}

// NewLRUCache returns an empty LRUCache that holds at most capacity entries.
func NewLRUCache[K comparable, V any](capacity int) *LRUCache[K, V] {
	panic("implement NewLRUCache")
}

// Get returns the value for key and true, or the zero value and false if key is missing.
// A hit counts as a use.
func (c *LRUCache[K, V]) Get(key K) (V, bool) {
	panic("implement LRUCache.Get")
}

// Put inserts or updates key. An update counts as a use.
func (c *LRUCache[K, V]) Put(key K, value V) {
	panic("implement LRUCache.Put")
}

// Len returns the number of stored entries.
func (c *LRUCache[K, V]) Len() int {
	panic("implement LRUCache.Len")
}

// ListLRUCache is the same cache built on container/list. Add the fields it needs.
type ListLRUCache[K comparable, V any] struct{}

// NewListLRUCache returns an empty ListLRUCache that holds at most capacity entries.
func NewListLRUCache[K comparable, V any](capacity int) *ListLRUCache[K, V] {
	panic("implement NewListLRUCache")
}

// Get returns the value for key and true, or the zero value and false if key is missing.
// A hit counts as a use.
func (c *ListLRUCache[K, V]) Get(key K) (V, bool) {
	panic("implement ListLRUCache.Get")
}

// Put inserts or updates key. An update counts as a use.
func (c *ListLRUCache[K, V]) Put(key K, value V) {
	panic("implement ListLRUCache.Put")
}

// Len returns the number of stored entries.
func (c *ListLRUCache[K, V]) Len() int {
	panic("implement ListLRUCache.Len")
}
