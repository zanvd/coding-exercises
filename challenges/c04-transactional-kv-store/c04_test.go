package c04

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"
)

const timeLimit = 500 * time.Millisecond

// checkGet checks that db holds want under key, or nothing when wantOK is false.
func checkGet(t *testing.T, db *KVStore, key, want string, wantOK bool) {
	t.Helper()
	if got, ok := db.Get(key); got != want || ok != wantOK {
		t.Errorf("Get(%q) = (%q, %v), want (%q, %v)", key, got, ok, want, wantOK)
	}
}

// checkCount checks that want keys of db hold value.
func checkCount(t *testing.T, db *KVStore, value string, want int) {
	t.Helper()
	if got := db.Count(value); got != want {
		t.Errorf("Count(%q) = %d, want %d", value, got, want)
	}
}

func TestBasicOps(t *testing.T) {
	db := NewKVStore()
	checkGet(t, db, "a", "", false)
	db.Set("a", "10")
	db.Set("b", "10")
	checkGet(t, db, "a", "10", true)
	checkCount(t, db, "10", 2)
	if !db.Delete("a") {
		t.Error(`Delete("a") = false, want true`)
	}
	if db.Delete("a") {
		t.Error(`second Delete("a") = true, want false`)
	}
	checkCount(t, db, "10", 1)
	db.Set("b", "20")
	checkCount(t, db, "10", 0)
	checkCount(t, db, "20", 1)
}

func TestRollbackRestoresSetsAndDeletes(t *testing.T) {
	db := NewKVStore()
	db.Set("a", "1")
	db.Begin()
	db.Set("a", "2")
	db.Set("new", "x")
	db.Delete("a")
	if err := db.Rollback(); err != nil {
		t.Fatalf("Rollback() = %v, want nil", err)
	}
	checkGet(t, db, "a", "1", true)
	checkGet(t, db, "new", "", false)
	checkCount(t, db, "1", 1)
	checkCount(t, db, "x", 0)
}

func TestNestedTransactions(t *testing.T) {
	db := NewKVStore()
	db.Set("a", "1")
	db.Begin()
	db.Set("a", "2")
	db.Begin()
	db.Set("a", "3")
	db.Rollback() // undoes only the inner transaction
	checkGet(t, db, "a", "2", true)
	db.Rollback()
	checkGet(t, db, "a", "1", true)
}

func TestCommitAppliesAllOpenTransactions(t *testing.T) {
	db := NewKVStore()
	db.Begin()
	db.Set("a", "1")
	db.Begin()
	db.Set("b", "2")
	if err := db.Commit(); err != nil {
		t.Fatalf("Commit() = %v, want nil", err)
	}
	checkGet(t, db, "a", "1", true)
	checkGet(t, db, "b", "2", true)
	// Nothing is left open.
	if err := db.Rollback(); !errors.Is(err, ErrNoTransaction) {
		t.Errorf("Rollback() = %v, want ErrNoTransaction", err)
	}
	if err := db.Commit(); !errors.Is(err, ErrNoTransaction) {
		t.Errorf("Commit() = %v, want ErrNoTransaction", err)
	}
}

func TestScriptRunner(t *testing.T) {
	script := `
    SET a 10
    GET a
    GET b
    COUNT 10
    BEGIN
    set a 20
    GET a
    COUNT 10
    ROLLBACK
    GET a
    ROLLBACK
    FLY away
    GET
    `
	want := []string{
		"10",
		"NULL",
		"1",
		"20",
		"0",
		"10",
		"NO TRANSACTION",
		"ERROR unknown command FLY",
		"ERROR wrong number of arguments for GET",
	}
	if got := Run(script); !slices.Equal(got, want) {
		t.Errorf("Run(script) = %q, want %q", got, want)
	}
}

func TestCountIsFast(t *testing.T) {
	db := NewKVStore()
	for i := range 100_000 {
		db.Set(fmt.Sprintf("k%d", i), fmt.Sprint(i%10))
	}
	started := time.Now()
	for range 1_000 {
		if got := db.Count("3"); got != 10_000 {
			t.Fatalf("Count(\"3\") = %d, want 10000", got)
		}
	}
	if elapsed := time.Since(started); elapsed >= timeLimit {
		t.Errorf("took %v - Count should not scan every key", elapsed)
	}
}

func TestRollbackCostScalesWithChangesNotStoreSize(t *testing.T) {
	db := NewKVStore()
	for i := range 200_000 {
		db.Set(fmt.Sprintf("k%d", i), "v")
	}
	started := time.Now()
	for range 500 {
		db.Begin()
		db.Set("k1", "changed")
		db.Rollback()
	}
	if elapsed := time.Since(started); elapsed >= timeLimit {
		t.Errorf("took %v - Begin and Rollback should not copy the whole store", elapsed)
	}
	checkGet(t, db, "k1", "v", true)
}
