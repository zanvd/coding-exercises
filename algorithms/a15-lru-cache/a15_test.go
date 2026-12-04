package a15

import (
	"math/rand/v2"
	"testing"
	"time"
)

const timeLimit = time.Second

// expectGet fails the test unless c.Get(key) returns want and found.
func expectGet[K comparable, V comparable](t *testing.T, c *LRUCache[K, V], key K, want V, found bool) {
	t.Helper()
	if got, ok := c.Get(key); got != want || ok != found {
		t.Errorf("Get(%v) = (%v, %v), want (%v, %v)", key, got, ok, want, found)
	}
}

func TestEvictionAndUseOrder(t *testing.T) {
	c := NewLRUCache[int, int](2)
	c.Put(1, 1)
	c.Put(2, 2)
	expectGet(t, c, 1, 1, true) // 1 is now most recently used
	c.Put(3, 3)                 // evicts 2
	expectGet(t, c, 2, 0, false)
	c.Put(4, 4) // evicts 1
	expectGet(t, c, 1, 0, false)
	expectGet(t, c, 3, 3, true)
	expectGet(t, c, 4, 4, true)
	c.Put(3, 30) // an update counts as a use
	c.Put(5, 5)  // evicts 4
	expectGet(t, c, 4, 0, false)
	expectGet(t, c, 3, 30, true)
	expectGet(t, c, 5, 5, true)
	if got := c.Len(); got != 2 {
		t.Errorf("Len() = %d, want 2", got)
	}
}

func TestCapacityOne(t *testing.T) {
	one := NewLRUCache[string, int](1)
	one.Put("a", 1)
	one.Put("b", 2)
	expectGet(t, one, "a", 0, false)
	expectGet(t, one, "b", 2, true)
}

func TestManyOperationsAreFast(t *testing.T) {
	rng := rand.New(rand.NewPCG(0, 0))
	big := NewLRUCache[int, int](1000)
	started := time.Now()
	for i := range 200_000 {
		k := rng.IntN(5000)
		if i%2 == 1 {
			big.Put(k, i)
		} else {
			big.Get(k)
		}
	}
	elapsed := time.Since(started)
	if got := big.Len(); got != 1000 {
		t.Errorf("Len() = %d, want 1000", got)
	}
	if elapsed >= timeLimit {
		t.Errorf("took %v - aim for O(1) per operation", elapsed)
	}
}
