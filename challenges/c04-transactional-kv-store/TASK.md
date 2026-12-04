---
id: c04
title: Transactional key-value store
skills: [class-design, nested-state, transactions, complexity]
est_time: "2-3 h"
---

# C4 — Transactional key-value store

**Skills:** class design, nested state, transactions, complexity
**Est. time:** 2–3 h

## Task

Build a key-value store with nested transactions and a small command-script
runner.

## Contract

| Language | File | Public API |
| --- | --- | --- |
| Python | `c04.py` | `NoTransaction`, `KVStore` (`set`, `get`, `delete`, `count`, `begin`, `rollback`, `commit`), `run(script: str) -> list[str]` |
| Go | `c04.go` | `ErrNoTransaction`, `KVStore` (`NewKVStore`, `Set`, `Get`, `Delete`, `Count`, `Begin`, `Rollback`, `Commit`), `Run(script string) []string` |
| PHP | `C04.php` | `NoTransaction` (extends `RuntimeException`), `KVStore` (`set(string $key, string $value): void`, `get(string $key): ?string`, `delete(string $key): bool`, `count(string $value): int`, `begin(): void`, `rollback(): void`, `commit(): void`), `C04::run(string $script): array` |
| TypeScript | `c04.ts` | `NoTransaction`, `KVStore` (`set`, `get`, `delete`, `count`, `begin`, `rollback`, `commit`), `run(script: string): string[]` |

Rules and examples use the Python names; the Contract table gives each language's own.
`None` stands for the language's null, and "raises" means throwing, or returning an
`error` in Go.

- Go: `NewKVStore()` returns an empty `*KVStore`. `Get` returns `(value string, ok bool)`,
  and `Rollback` and `Commit` return `ErrNoTransaction`.
- TypeScript: `get` returns `string | undefined`, like `Map.get`.

In Python:

```python
class KVStore:
    def set(self, key: str, value: str) -> None: ...
    def get(self, key: str) -> str | None: ...
    def delete(self, key: str) -> bool: ...
    def count(self, value: str) -> int: ...
    def begin(self) -> None: ...
    def rollback(self) -> None: ...
    def commit(self) -> None: ...
```

## Rules and edge cases

1. `set(key, value)` stores a string value. `get(key)` returns the value or `None`.
   `delete(key)` returns true if the key existed and false otherwise. `count(value)`
   returns how many keys currently hold that value.
2. `begin()` opens a transaction, and transactions nest:
   - `rollback()` undoes only the innermost open transaction
   - `commit()` makes *all* open transactions permanent and closes them
   - both raise `NoTransaction` when no transaction is open
3. Performance:
   - `count` must be O(1); it may not scan the keys.
   - The cost of `begin` and `rollback` must grow with the number of changes made inside
     the transaction, not with the size of the store. Do not snapshot the store.
   - Two timed tests enforce this: `count` on 100,000 keys must finish 1,000 calls in
     under 0.5 s, and 500 begin/set/rollback cycles on a 200,000-key store must finish
     in under 0.5 s.
4. `run(script)` executes one command per line on a **fresh** `KVStore` and returns the
   output lines. Commands are `SET k v`, `GET k`, `DELETE k`, `COUNT v`, `BEGIN`,
   `ROLLBACK` and `COMMIT`. Command names are case-insensitive; keys and values are
   case-sensitive. Blank lines and indentation are ignored.
5. Only these produce output:
   - `GET` prints the value or `NULL`
   - `COUNT` prints a number
   - `ROLLBACK` or `COMMIT` with nothing open prints `NO TRANSACTION`
   - an unknown command prints `ERROR unknown command <NAME as typed>`
   - a wrong argument count prints `ERROR wrong number of arguments for <CMD in uppercase>`
6. `DELETE` and `SET` produce no output. A `DELETE` of a missing key is not an error.
7. Nested rollbacks restore the exact state at the start of the innermost transaction,
   including keys created or deleted by it. A rollback must not merely revert values; it
   must restore the key's existence and the value counts.

## Examples

Script:

```text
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
```

Expected output, in order:

```text
10
NULL
1
20
0
10
NO TRANSACTION
ERROR unknown command FLY
ERROR wrong number of arguments for GET
```

Nested rollback example: after `set("a", "1")`, `begin()`, `set("a", "2")`, `begin()`,
`set("a", "3")`, `rollback()` leaves `"a"` at `"2"`; a second `rollback()` leaves it at
`"1"`.

The examples come from the course's test block and are illustrative, not the full test
set. The hidden suite in `suite/` checks more.

## Stretch goals

These have no tests.

- An interactive REPL that reads commands from stdin.
- Persistence to a JSON file with crash-safe writes: write a temp file, then
  `os.replace`.
- Key expiry (`SET k v EX 10`), tested with an injectable clock instead of real sleeps.
