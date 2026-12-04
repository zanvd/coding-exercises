//go:build suite

package c04

import (
	"errors"
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"testing"
	"time"
)

// model keeps snapshots of a plain map: slow but obviously right.
type model struct {
	data  map[string]string
	saved []map[string]string
}

func (m *model) count(value string) int {
	n := 0
	for _, v := range m.data {
		if v == value {
			n++
		}
	}
	return n
}

func TestSuiteSettingTheSameValueDoesNotDoubleCount(t *testing.T) {
	db := NewKVStore()
	db.Set("a", "1")
	db.Set("a", "1")
	checkCount(t, db, "1", 1)
}

func TestSuiteCountOfUnknownValueAndAfterDelete(t *testing.T) {
	db := NewKVStore()
	checkCount(t, db, "never", 0)
	db.Set("a", "x")
	db.Delete("a")
	db.Delete("a")
	checkCount(t, db, "x", 0)
}

func TestSuiteEmptyStringIsAValue(t *testing.T) {
	db := NewKVStore()
	db.Set("a", "")
	checkGet(t, db, "a", "", true)
	checkCount(t, db, "", 1)
	if !db.Delete("a") {
		t.Error(`Delete("a") = false, want true`)
	}
}

func TestSuiteInstancesAreIndependent(t *testing.T) {
	first, second := NewKVStore(), NewKVStore()
	first.Set("a", "1")
	first.Begin()
	checkGet(t, second, "a", "", false)
	if err := second.Rollback(); !errors.Is(err, ErrNoTransaction) {
		t.Errorf("Rollback() on the second store = %v, want ErrNoTransaction", err)
	}
}

func TestSuiteRollbackAfterManyChangesToOneKey(t *testing.T) {
	db := NewKVStore()
	db.Set("a", "1")
	db.Begin()
	for _, value := range []string{"2", "3", "4"} {
		db.Set("a", value)
	}
	db.Delete("a")
	db.Set("a", "5")
	db.Rollback()
	checkGet(t, db, "a", "1", true)
	for value, want := range map[string]int{"1": 1, "2": 0, "3": 0, "4": 0, "5": 0} {
		checkCount(t, db, value, want)
	}
}

func TestSuiteInnerDeleteOfOuterCreation(t *testing.T) {
	db := NewKVStore()
	db.Begin()
	db.Set("new", "v")
	db.Begin()
	if !db.Delete("new") {
		t.Error(`Delete("new") = false, want true`)
	}
	checkCount(t, db, "v", 0)
	db.Rollback()
	checkGet(t, db, "new", "v", true)
	checkCount(t, db, "v", 1)
	db.Rollback()
	checkGet(t, db, "new", "", false)
	checkCount(t, db, "v", 0)
}

func TestSuiteDeleteOfMissingKeyInsideATransaction(t *testing.T) {
	db := NewKVStore()
	db.Begin()
	if db.Delete("ghost") {
		t.Error(`Delete("ghost") = true, want false`)
	}
	db.Rollback()
	checkGet(t, db, "ghost", "", false)
	checkCount(t, db, "ghost", 0)
}

func TestSuiteEmptyTransactionRollbackIsANoOp(t *testing.T) {
	db := NewKVStore()
	db.Set("a", "1")
	db.Begin()
	if err := db.Rollback(); err != nil {
		t.Errorf("Rollback() = %v, want nil", err)
	}
	checkGet(t, db, "a", "1", true)
	checkCount(t, db, "1", 1)
}

func TestSuiteInnerRollbackThenOuterCommit(t *testing.T) {
	db := NewKVStore()
	db.Begin()
	db.Set("outer", "1")
	db.Begin()
	db.Set("inner", "2")
	db.Rollback()
	db.Commit()
	checkGet(t, db, "outer", "1", true)
	checkGet(t, db, "inner", "", false)
}

func TestSuiteRollbackAfterCommitOnlyUndoesTheNewTransaction(t *testing.T) {
	db := NewKVStore()
	db.Begin()
	db.Set("a", "1")
	db.Commit()
	db.Begin()
	db.Set("a", "2")
	db.Set("b", "3")
	db.Rollback()
	checkGet(t, db, "a", "1", true)
	checkGet(t, db, "b", "", false)
	checkCount(t, db, "1", 1)
	checkCount(t, db, "2", 0)
}

func TestSuiteRandomOperationsMatchModel(t *testing.T) {
	rng := rand.New(rand.NewSource(4))
	ops := []string{"set", "set", "get", "delete", "count", "begin", "rollback", "commit"}
	keys, values := []string{"a", "b", "c", "d"}, []string{"x", "y", "z"}
	for range 50 {
		db, m := NewKVStore(), &model{data: map[string]string{}}
		for step := range 300 {
			op := ops[rng.Intn(len(ops))]
			key, value := keys[rng.Intn(len(keys))], values[rng.Intn(len(values))]
			switch op {
			case "set":
				db.Set(key, value)
				m.data[key] = value
			case "get":
				want, wantOK := m.data[key]
				if got, ok := db.Get(key); got != want || ok != wantOK {
					t.Fatalf("step %d: Get(%q) = (%q, %v), want (%q, %v)", step, key, got, ok, want, wantOK)
				}
			case "delete":
				_, want := m.data[key]
				delete(m.data, key)
				if got := db.Delete(key); got != want {
					t.Fatalf("step %d: Delete(%q) = %v, want %v", step, key, got, want)
				}
			case "count":
				if got, want := db.Count(value), m.count(value); got != want {
					t.Fatalf("step %d: Count(%q) = %d, want %d", step, value, got, want)
				}
			case "begin":
				db.Begin()
				m.saved = append(m.saved, maps.Clone(m.data))
			default:
				var err error
				if op == "rollback" {
					err = db.Rollback()
				} else {
					err = db.Commit()
				}
				if len(m.saved) == 0 {
					if !errors.Is(err, ErrNoTransaction) {
						t.Fatalf("step %d: %s returned %v, want ErrNoTransaction", step, op, err)
					}
				} else {
					if err != nil {
						t.Fatalf("step %d: %s returned %v, want nil", step, op, err)
					}
					if op == "rollback" {
						m.data = m.saved[len(m.saved)-1]
						m.saved = m.saved[:len(m.saved)-1]
					} else {
						m.saved = nil
					}
				}
			}
			for _, v := range values {
				if got, want := db.Count(v), m.count(v); got != want {
					t.Fatalf("step %d: Count(%q) = %d, want %d", step, v, got, want)
				}
			}
		}
	}
}

func TestSuiteRunUsesAFreshStoreEachTime(t *testing.T) {
	if got := Run("SET a 1\nBEGIN"); len(got) != 0 {
		t.Errorf("Run = %q, want no output", got)
	}
	if got, want := Run("GET a\nROLLBACK"), []string{"NULL", "NO TRANSACTION"}; !slices.Equal(got, want) {
		t.Errorf("Run = %q, want %q", got, want)
	}
}

func TestSuiteRunEdgeCases(t *testing.T) {
	tests := []struct {
		script string
		want   []string
	}{
		{"", nil},
		{"\n   \n\t\n", nil},
		// Command names ignore case; keys and values don't.
		{"set a Hello\nGet a\nGET A", []string{"Hello", "NULL"}},
		{"SET k V\ncount V\ncount v", []string{"1", "0"}},
		// Unknown commands keep the name as typed.
		{"fly away", []string{"ERROR unknown command fly"}},
		{"Fly", []string{"ERROR unknown command Fly"}},
		// Argument errors use the upper-case name.
		{"set a", []string{"ERROR wrong number of arguments for SET"}},
		{"SET a b c", []string{"ERROR wrong number of arguments for SET"}},
		{"begin now", []string{"ERROR wrong number of arguments for BEGIN"}},
		{"COUNT", []string{"ERROR wrong number of arguments for COUNT"}},
		{"delete a b", []string{"ERROR wrong number of arguments for DELETE"}},
		{"ROLLBACK 1", []string{"ERROR wrong number of arguments for ROLLBACK"}},
		// Commands without output.
		{"DELETE missing\nBEGIN\nSET a 1\nCOMMIT", nil},
		{"COMMIT\ncommit", []string{"NO TRANSACTION", "NO TRANSACTION"}},
		// Indentation and extra spaces between words.
		{"   SET   a    1  \n\tGET a", []string{"1"}},
		// An error line doesn't stop the script.
		{"GET\nSET a 1\nGET a", []string{"ERROR wrong number of arguments for GET", "1"}},
	}
	for _, tt := range tests {
		// slices.Equal treats nil and empty alike.
		if got := Run(tt.script); !slices.Equal(got, tt.want) {
			t.Errorf("Run(%q) = %q, want %q", tt.script, got, tt.want)
		}
	}
}

func TestSuiteCommitCostDoesNotDependOnStoreSize(t *testing.T) {
	db := NewKVStore()
	for i := range 200_000 {
		db.Set(fmt.Sprintf("k%d", i), "v")
	}
	started := time.Now()
	for i := range 500 {
		db.Begin()
		db.Set("k1", fmt.Sprint(i))
		db.Commit()
	}
	if elapsed := time.Since(started); elapsed >= timeLimit {
		t.Errorf("took %v - Commit should not copy the whole store", elapsed)
	}
	checkGet(t, db, "k1", "499", true)
}

func TestSuiteCountStaysFastInsideDeepTransactions(t *testing.T) {
	db := NewKVStore()
	for i := range 10_000 {
		db.Begin()
		db.Set(fmt.Sprintf("k%d", i), fmt.Sprint(i%10))
	}
	started := time.Now()
	for range 1_000 {
		if got := db.Count("3"); got != 1_000 {
			t.Fatalf("Count(\"3\") = %d, want 1000", got)
		}
	}
	if elapsed := time.Since(started); elapsed >= timeLimit {
		t.Errorf("took %v - Count should not walk the transactions", elapsed)
	}
	for range 10_000 {
		db.Rollback()
	}
	checkCount(t, db, "3", 0)
}
