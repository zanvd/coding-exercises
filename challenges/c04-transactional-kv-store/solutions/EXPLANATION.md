# C4 — Transactional key-value store

## Approach

The store keeps a hash map of current values plus a hash map from value to the number
of keys holding it, so `count` is a single lookup. Each open transaction owns an undo log
of `(key, previous value or None)` entries, and the logs form a stack. `set` and `delete`
update the store and counts immediately and append to the innermost log when one is open.
`rollback` replays the innermost log backwards through private restore helpers that do not
log. `commit` discards the whole stack.

## Design

- `_values` is the source of truth; `_counts` is a derived index maintained on every
  write so no operation scans the store.
- The undo log records the *old* state of each touched key, not a snapshot of the store.
  Cost is therefore proportional to the number of changes in the transaction.
- Nested logging works because an inner rollback restores the state as it was when the
  inner transaction began, which is also the state the outer transaction's log expects.
  Restores bypass the public `set`/`delete` methods so they are never logged into an
  outer transaction.
- `run` keeps command dispatch in one table of arities; it converts only the command name
  to uppercase for matching, leaving keys and values untouched.
- A fresh `KVStore` per `run` call keeps scripts independent and repeatable.

## Why it is correct

`_counts` is updated by the same increment/decrement that changes `_values`, so it always
equals the number of keys holding each value. A rollback walks the changed keys in reverse
chronological order, so each key's earliest recorded state wins, restoring exactly the
state at the start of that transaction; keys whose recorded state is "missing" are
removed, and all count entries are adjusted consistently. Popping only the innermost log
leaves outer transactions intact, which implements the nesting rule. `commit` closing all
logs makes all changes permanent, matching the specification. In `run`, every command
produces output only in the cases listed, and error text uses the typed command for
unknown names and the uppercase command for arity errors.

## Complexity

- `set`, `get`, `delete`: O(1) average — hash-map and counter updates.
- `count`: O(1) — one hash-map lookup.
- `begin`: O(1) — push an empty log.
- `rollback`: O(k) — k changes in the innermost transaction, independent of store size.
- `commit`: O(t) — t open transactions, clearing their logs.
- `run`: O(lines) plus the cost of the commands they invoke.

## Edge cases

- Deleting a missing key returns `False` without touching counts or logging anything.
- Deleting a key that exists only inside a transaction is logged and undone by rollback.
- Re-setting the same key several times in one transaction logs each old value; reverse
  replay still restores the original.
- `rollback`/`commit` with no transaction raise `NoTransaction`, and `run` converts that
  to `NO TRANSACTION` while keeping normal calls exception-free.
- Command names of any case work; values and keys keep their case (`a` and `A` differ).
- Blank and indented lines are ignored, and a `DELETE` produces no output line.
- An unknown command with arguments reports the name as typed; a known command with the
  wrong number of arguments reports the uppercase name.

## Alternatives considered

- Snapshotting the store at `begin`: simple, but copying the store is O(n) per
  transaction and fails the performance test by design.
- Recomputing counts by scanning keys: also correct, but `count` would be O(n) and the
  first timed test would fail.
- A full copy-on-write structure: more complex than needed; the undo log matches the
  "cost grows with changes" requirement with less machinery.

## Language notes

### Python

`dict.get` cannot distinguish a stored `None` from a missing key, which is fine here
because values are always strings. Python's exceptions make the "no transaction" case
explicit and testable. The count map keeps zero-count entries in the dictionary for
simplicity; reporting `0` for an absent value is unaffected.

### Go

The store is a struct with two maps and a slice of undo logs, created by `NewKVStore()`,
because a nil map in a zero-value struct would panic on the first write. Python's
`dict.get` returning `None` becomes `Get(key) (string, bool)`, and the undo log stores
`existed bool` next to the old value. Go strings cannot be nil, and the empty string is a
valid value, so "the key was absent" needs its own flag. `Count` reads `counts[value]`,
which is `0` for a missing key, and deleting entries that drop to zero keeps the map from
growing with values that are no longer used.

Python's `NoTransaction` exception becomes the sentinel `ErrNoTransaction`, created once
with `errors.New`. `Rollback` and `Commit` return it, and callers check it with
`errors.Is(err, ErrNoTransaction)`. A sentinel is enough because the error carries no
data. A typed error would only be needed for extra details such as the operation's name.
`Run` uses the same check where the Python solution catches the exception.

`Begin` appends a nil log, which costs nothing until the first change is appended.
`Commit` drops every log at once with `s.transactions = nil`, so neither depends on the
store's size. `strings.Fields` splits on any run of whitespace and drops leading
indentation, like Python's `str.split()`. `strings.Lines` iterates the script's lines,
and blank lines give no fields.

### PHP

`NoTransaction`, `KVStore` and `C04` share one file and namespace, and `run` is a static method on `C04`, the
exercise's class. `NoTransaction` extends `RuntimeException`. The store, the counts and the undo log are all
arrays: `$this->values[$key] ?? null` is the lookup, and values are never `null`, so `null` means a missing
key. PHP turns an array key such as `"1"` into the int `1`, but lookups by the string still work, and the
values stay strings. The undo log keeps each key as the string it was given.

`rollback` uses `array_pop(...) ?? throw new NoTransaction(...)`, since `array_pop` gives `null` for an empty
array. Arrays are copied on write, so a snapshot in `begin` looks free: `$saved = $this->values` copies
nothing until the next `set`, which then duplicates the whole store. The timed tests catch that: such a store took over
2 seconds for 500 cycles on 200,000 keys, against the 0.5 s limit. In `run`, lines are split on `\r\n`, `\r` and `\n` rather than
`\R`, which without the `u` flag also matches the byte `0x85`, part of many UTF-8 characters. `strtoupper`
only changes ASCII letters, which is all the command names need.

### TypeScript

Both the store and the counts are `Map<string, string>` and `Map<string, number>`. Unlike a plain object, a `Map`
can't collide with inherited keys such as `constructor` or `__proto__`, which a script could otherwise set.
`get` returns `undefined` for a missing key, like `Map.get`, and since values are always strings, `undefined`
unambiguously means absent. The undo log stores `[key, old]` pairs with `old` as `string | undefined`, so
"didn't exist" is recorded the same way. `this.transactions.at(-1)?.push(...)` logs a change only when a
transaction is open.

`NoTransaction` extends `Error` and sets `name`, and `run` catches it with `instanceof`, rethrowing anything else so
a bug isn't reported as `NO TRANSACTION`. `commit` empties the stack with `length = 0`. In `run`,
`line.split(/\s+/)` with the empty strings filtered out handles indentation and repeated spaces, and the script is
split on every line boundary Python's `splitlines` knows. The command table is a `Map` from name to arity.
