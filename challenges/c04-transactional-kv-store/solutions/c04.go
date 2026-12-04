// Package c04 is C4 — Transactional key-value store: reference solution.
package c04

import (
	"errors"
	"strconv"
	"strings"
)

// ErrNoTransaction is returned by Rollback and Commit when no transaction is open.
var ErrNoTransaction = errors.New("no transaction")

// change records a key's state before a write: its old value, or that it was absent.
type change struct {
	key     string
	old     string
	existed bool
}

// KVStore is a key-value store with O(1) counts and nested undo-log transactions.
type KVStore struct {
	values       map[string]string
	counts       map[string]int
	transactions [][]change
}

// NewKVStore returns an empty store.
func NewKVStore() *KVStore {
	return &KVStore{values: map[string]string{}, counts: map[string]int{}}
}

func (s *KVStore) record(key string) {
	if n := len(s.transactions); n > 0 {
		old, existed := s.values[key]
		s.transactions[n-1] = append(s.transactions[n-1], change{key, old, existed})
	}
}

func (s *KVStore) put(key, value string) {
	if old, ok := s.values[key]; ok {
		s.remove(key, old)
	}
	s.values[key] = value
	s.counts[value]++
}

func (s *KVStore) remove(key, value string) {
	delete(s.values, key)
	if s.counts[value]--; s.counts[value] == 0 {
		delete(s.counts, value)
	}
}

// Set stores value under key.
func (s *KVStore) Set(key, value string) {
	s.record(key)
	s.put(key, value)
}

// Get returns the value stored under key, and whether there is one.
func (s *KVStore) Get(key string) (string, bool) {
	value, ok := s.values[key]
	return value, ok
}

// Delete removes key and reports whether it existed.
func (s *KVStore) Delete(key string) bool {
	old, ok := s.values[key]
	if !ok {
		return false
	}
	s.record(key)
	s.remove(key, old)
	return true
}

// Count returns how many keys hold value.
func (s *KVStore) Count(value string) int {
	return s.counts[value]
}

// Begin opens a transaction, nested inside any open one.
func (s *KVStore) Begin() {
	s.transactions = append(s.transactions, nil)
}

// Rollback undoes the innermost open transaction.
func (s *KVStore) Rollback() error {
	n := len(s.transactions)
	if n == 0 {
		return ErrNoTransaction
	}
	changes := s.transactions[n-1]
	s.transactions = s.transactions[:n-1]
	for i := len(changes) - 1; i >= 0; i-- {
		c := changes[i]
		if current, ok := s.values[c.key]; ok {
			s.remove(c.key, current)
		}
		if c.existed {
			s.put(c.key, c.old)
		}
	}
	return nil
}

// Commit makes all open transactions permanent and closes them.
func (s *KVStore) Commit() error {
	if len(s.transactions) == 0 {
		return ErrNoTransaction
	}
	s.transactions = nil
	return nil
}

var arity = map[string]int{
	"SET": 2, "GET": 1, "DELETE": 1, "COUNT": 1, "BEGIN": 0, "ROLLBACK": 0, "COMMIT": 0,
}

// Run executes one command per line on a fresh store and returns the output lines.
func Run(script string) []string {
	store := NewKVStore()
	output := []string{}
	for line := range strings.Lines(script) {
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}
		name, args := parts[0], parts[1:]
		command := strings.ToUpper(name)
		want, known := arity[command]
		if !known {
			output = append(output, "ERROR unknown command "+name)
			continue
		}
		if len(args) != want {
			output = append(output, "ERROR wrong number of arguments for "+command)
			continue
		}

		var err error
		switch command {
		case "SET":
			store.Set(args[0], args[1])
		case "GET":
			if value, ok := store.Get(args[0]); ok {
				output = append(output, value)
			} else {
				output = append(output, "NULL")
			}
		case "DELETE":
			store.Delete(args[0])
		case "COUNT":
			output = append(output, strconv.Itoa(store.Count(args[0])))
		case "BEGIN":
			store.Begin()
		case "ROLLBACK":
			err = store.Rollback()
		case "COMMIT":
			err = store.Commit()
		}
		if errors.Is(err, ErrNoTransaction) {
			output = append(output, "NO TRANSACTION")
		}
	}
	return output
}
