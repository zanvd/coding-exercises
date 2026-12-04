"""C4 — Transactional key-value store: reference solution."""


class NoTransaction(Exception):
    """Raised when rollback or commit is called with no open transaction."""


class KVStore:
    """Key-value store with O(1) counts and nested undo-log transactions."""

    _ARITY = {
        "SET": 2,
        "GET": 1,
        "DELETE": 1,
        "COUNT": 1,
        "BEGIN": 0,
        "ROLLBACK": 0,
        "COMMIT": 0,
    }

    def __init__(self) -> None:
        self._values: dict[str, str] = {}
        self._counts: dict[str, int] = {}
        self._transactions: list[list[tuple[str, str | None]]] = []

    def _remove_value(self, value: str) -> None:
        remaining = self._counts[value] - 1
        if remaining:
            self._counts[value] = remaining
        else:
            del self._counts[value]

    def _add_value(self, value: str) -> None:
        self._counts[value] = self._counts.get(value, 0) + 1

    def set(self, key: str, value: str) -> None:
        old = self._values.get(key)
        if self._transactions:
            self._transactions[-1].append((key, old))
        if old is not None:
            self._remove_value(old)
        self._values[key] = value
        self._add_value(value)

    def get(self, key: str) -> str | None:
        return self._values.get(key)

    def delete(self, key: str) -> bool:
        old = self._values.get(key)
        if old is None:
            return False
        if self._transactions:
            self._transactions[-1].append((key, old))
        del self._values[key]
        self._remove_value(old)
        return True

    def count(self, value: str) -> int:
        return self._counts.get(value, 0)

    def begin(self) -> None:
        self._transactions.append([])

    def rollback(self) -> None:
        if not self._transactions:
            raise NoTransaction("no transaction to roll back")
        changes = self._transactions.pop()
        for key, old in reversed(changes):
            current = self._values.pop(key, None)
            if current is not None:
                self._remove_value(current)
            if old is not None:
                self._values[key] = old
                self._add_value(old)

    def commit(self) -> None:
        if not self._transactions:
            raise NoTransaction("no transaction to commit")
        self._transactions.clear()


def run(script: str) -> list[str]:
    """Execute one command per line and return the produced output lines."""
    store = KVStore()
    output: list[str] = []

    for line in script.splitlines():
        parts = line.split()
        if not parts:
            continue

        name = parts[0]
        command = name.upper()
        args = parts[1:]

        if command not in KVStore._ARITY:
            output.append(f"ERROR unknown command {name}")
            continue
        if len(args) != KVStore._ARITY[command]:
            output.append(f"ERROR wrong number of arguments for {command}")
            continue

        if command == "SET":
            store.set(args[0], args[1])
        elif command == "GET":
            value = store.get(args[0])
            output.append("NULL" if value is None else value)
        elif command == "DELETE":
            store.delete(args[0])
        elif command == "COUNT":
            output.append(str(store.count(args[0])))
        elif command == "BEGIN":
            store.begin()
        elif command == "ROLLBACK":
            try:
                store.rollback()
            except NoTransaction:
                output.append("NO TRANSACTION")
        else:  # COMMIT
            try:
                store.commit()
            except NoTransaction:
                output.append("NO TRANSACTION")

    return output
