//go:build suite

package a15

import (
	"go/ast"
	"go/parser"
	"go/token"
	"math/rand/v2"
	"strconv"
	"testing"
	"time"
)

const suiteTimeLimit = time.Second

// cache is the API both implementations share, with untyped keys and values.
type cache interface {
	Get(key any) (any, bool)
	Put(key, value any)
	Len() int
}

var implementations = []struct {
	name string
	new  func(capacity int) cache
}{
	{"LRUCache", func(capacity int) cache { return NewLRUCache[any, any](capacity) }},
	{"ListLRUCache", func(capacity int) cache { return NewListLRUCache[any, any](capacity) }},
}

// forBoth runs the test once per implementation.
func forBoth(t *testing.T, test func(t *testing.T, newCache func(capacity int) cache)) {
	for _, impl := range implementations {
		t.Run(impl.name, func(t *testing.T) { test(t, impl.new) })
	}
}

func suiteGet(t *testing.T, c cache, key, want any, found bool) {
	t.Helper()
	if got, ok := c.Get(key); got != want || ok != found {
		t.Errorf("Get(%v) = (%v, %v), want (%v, %v)", key, got, ok, want, found)
	}
}

func suiteLen(t *testing.T, c cache, want int) {
	t.Helper()
	if got := c.Len(); got != want {
		t.Errorf("Len() = %d, want %d", got, want)
	}
}

// model is a plain slice, least recently used first: slow but obviously right.
type model struct {
	capacity int
	items    []struct{ key, value any }
}

func (m *model) Get(key any) (any, bool) {
	for i, item := range m.items {
		if item.key == key {
			m.items = append(append(m.items[:i:i], m.items[i+1:]...), item)
			return item.value, true
		}
	}
	return nil, false
}

func (m *model) Put(key, value any) {
	for i, item := range m.items {
		if item.key == key {
			m.items = append(m.items[:i:i], m.items[i+1:]...)
			break
		}
	}
	m.items = append(m.items, struct{ key, value any }{key, value})
	if len(m.items) > m.capacity {
		m.items = m.items[1:]
	}
}

func (m *model) Len() int { return len(m.items) }

func TestSuiteStartsEmpty(t *testing.T) {
	forBoth(t, func(t *testing.T, newCache func(int) cache) {
		c := newCache(3)
		suiteLen(t, c, 0)
		suiteGet(t, c, "missing", nil, false)
	})
}

func TestSuiteMissDoesNotChangeOrderOrSize(t *testing.T) {
	forBoth(t, func(t *testing.T, newCache func(int) cache) {
		c := newCache(2)
		c.Put(1, 1)
		c.Put(2, 2)
		suiteGet(t, c, 99, nil, false)
		suiteLen(t, c, 2)
		c.Put(3, 3) // 1 is still the least recently used
		suiteGet(t, c, 1, nil, false)
		suiteGet(t, c, 2, 2, true)
	})
}

func TestSuiteUpdateDoesNotGrowOrEvict(t *testing.T) {
	forBoth(t, func(t *testing.T, newCache func(int) cache) {
		c := newCache(2)
		c.Put(1, 1)
		c.Put(2, 2)
		c.Put(1, 10)
		suiteLen(t, c, 2)
		suiteGet(t, c, 2, 2, true)
		suiteGet(t, c, 1, 10, true)
	})
}

func TestSuiteRepeatedUpdateOfOneKey(t *testing.T) {
	forBoth(t, func(t *testing.T, newCache func(int) cache) {
		c := newCache(3)
		for value := range 10 {
			c.Put("a", value)
		}
		suiteLen(t, c, 1)
		suiteGet(t, c, "a", 9, true)
	})
}

func TestSuiteZeroValuesAreStored(t *testing.T) {
	forBoth(t, func(t *testing.T, newCache func(int) cache) {
		c := newCache(3)
		c.Put("zero", 0)
		c.Put("empty", "")
		c.Put("nil", nil)
		suiteGet(t, c, "zero", 0, true)
		suiteGet(t, c, "empty", "", true)
		suiteGet(t, c, "nil", nil, true)
	})
}

func TestSuiteAnyComparableKey(t *testing.T) {
	forBoth(t, func(t *testing.T, newCache func(int) cache) {
		c := newCache(3)
		c.Put([2]int{1, 2}, "array")
		c.Put("1", "string")
		c.Put(1, "int")
		suiteGet(t, c, [2]int{1, 2}, "array", true)
		suiteGet(t, c, "1", "string", true)
		suiteGet(t, c, 1, "int", true)
	})
}

func TestSuiteCapacityOneUpdateThenInsert(t *testing.T) {
	forBoth(t, func(t *testing.T, newCache func(int) cache) {
		c := newCache(1)
		c.Put("a", 1)
		c.Put("a", 2)
		suiteGet(t, c, "a", 2, true)
		c.Put("b", 3)
		suiteGet(t, c, "a", nil, false)
		suiteGet(t, c, "b", 3, true)
		suiteLen(t, c, 1)
	})
}

func TestSuiteInstancesAreIndependent(t *testing.T) {
	forBoth(t, func(t *testing.T, newCache func(int) cache) {
		first, second := newCache(2), newCache(2)
		first.Put("a", 1)
		suiteGet(t, second, "a", nil, false)
		suiteLen(t, second, 0)
	})
}

func TestSuiteRandomOperationsMatchModel(t *testing.T) {
	forBoth(t, func(t *testing.T, newCache func(int) cache) {
		rng := rand.New(rand.NewPCG(15, 0))
		for _, capacity := range []int{1, 2, 3, 5, 8} {
			c, m := newCache(capacity), &model{capacity: capacity}
			for step := range 2000 {
				key := rng.IntN(capacity * 2)
				if rng.Float64() < 0.5 {
					c.Put(key, step)
					m.Put(key, step)
				} else {
					got, gotOK := c.Get(key)
					want, wantOK := m.Get(key)
					if got != want || gotOK != wantOK {
						t.Fatalf("capacity %d, step %d: Get(%d) = (%v, %v), want (%v, %v)",
							capacity, step, key, got, gotOK, want, wantOK)
					}
				}
				if c.Len() != m.Len() {
					t.Fatalf("capacity %d, step %d: Len() = %d, want %d", capacity, step, c.Len(), m.Len())
				}
			}
		}
	})
}

// lruCacheRecv reports whether the receiver type expression is LRUCache or *LRUCache,
// with or without type arguments.
func lruCacheRecv(expr ast.Expr) bool {
	for {
		switch e := expr.(type) {
		case *ast.StarExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.IndexListExpr:
			expr = e.X
		case *ast.Ident:
			return e.Name == "LRUCache"
		default:
			return false
		}
	}
}

func TestSuiteLRUCacheUsesItsOwnLinkedList(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "a15.go", nil, 0)
	if err != nil {
		t.Fatalf("parse a15.go: %v", err)
	}
	// ListLRUCache legitimately uses container/list, so only LRUCache's own declaration,
	// constructor and methods are checked.
	listName := ""
	for _, spec := range file.Imports {
		if path, _ := strconv.Unquote(spec.Path.Value); path == "container/list" {
			listName = "list"
			if spec.Name != nil {
				listName = spec.Name.Name
			}
		}
	}
	if listName == "" {
		return
	}
	for _, decl := range file.Decls {
		var owned bool
		switch d := decl.(type) {
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok && ts.Name.Name == "LRUCache" {
					owned = true
				}
			}
		case *ast.FuncDecl:
			owned = d.Name.Name == "NewLRUCache" || (d.Recv != nil && lruCacheRecv(d.Recv.List[0].Type))
		}
		if !owned {
			continue
		}
		ast.Inspect(decl, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == listName {
					t.Errorf("LRUCache must use a map and your own linked list, not container/list (%s.%s)", id.Name, sel.Sel.Name)
				}
			}
			return true
		})
	}
}

func TestSuiteLargeCapacityIsFast(t *testing.T) {
	// Moving keys around in a plain slice costs O(capacity) per operation.
	forBoth(t, func(t *testing.T, newCache func(int) cache) {
		rng := rand.New(rand.NewPCG(150, 0))
		keys := make([]int, 300_000)
		for i := range keys {
			keys[i] = rng.IntN(100_000)
		}
		c := newCache(50_000)
		started := time.Now()
		for i, key := range keys {
			if i%2 == 1 {
				c.Put(key, i)
			} else {
				c.Get(key)
			}
		}
		elapsed := time.Since(started)
		suiteLen(t, c, 50_000)
		if elapsed >= suiteTimeLimit {
			t.Errorf("took %v - aim for O(1) per operation", elapsed)
		}
	})
}
