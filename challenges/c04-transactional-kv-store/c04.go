// Package c04 is C4 — Transactional key-value store.
//
// Implement a key-value store with nested transactions and a command-script runner.
package c04

import "errors"

// ErrNoTransaction is returned by Rollback and Commit when no transaction is open.
var ErrNoTransaction = errors.New("no transaction")

// KVStore is a key-value store with nested transactions.
type KVStore struct {
	// Add the fields you need.
}

// NewKVStore returns an empty store.
func NewKVStore() *KVStore {
	panic("implement NewKVStore")
}

// Set stores value under key.
func (s *KVStore) Set(key, value string) {
	panic("implement KVStore.Set")
}

// Get returns the value stored under key, and whether there is one.
func (s *KVStore) Get(key string) (string, bool) {
	panic("implement KVStore.Get")
}

// Delete removes key and reports whether it existed.
func (s *KVStore) Delete(key string) bool {
	panic("implement KVStore.Delete")
}

// Count returns how many keys hold value.
func (s *KVStore) Count(value string) int {
	panic("implement KVStore.Count")
}

// Begin opens a transaction, nested inside any open one.
func (s *KVStore) Begin() {
	panic("implement KVStore.Begin")
}

// Rollback undoes the innermost open transaction.
func (s *KVStore) Rollback() error {
	panic("implement KVStore.Rollback")
}

// Commit makes all open transactions permanent and closes them.
func (s *KVStore) Commit() error {
	panic("implement KVStore.Commit")
}

// Run executes one command per line on a fresh store and returns the output lines.
func Run(script string) []string {
	panic("implement Run")
}
