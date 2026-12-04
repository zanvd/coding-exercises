"""C4 — Transactional key-value store.

Implement a key-value store with nested transactions and a command-script runner.
"""


class NoTransaction(Exception):
    """Raised when rollback or commit is called with no open transaction."""


class KVStore:
    def set(self, key: str, value: str) -> None:
        raise NotImplementedError("implement KVStore.set")

    def get(self, key: str) -> str | None:
        raise NotImplementedError("implement KVStore.get")

    def delete(self, key: str) -> bool:
        raise NotImplementedError("implement KVStore.delete")

    def count(self, value: str) -> int:
        raise NotImplementedError("implement KVStore.count")

    def begin(self) -> None:
        raise NotImplementedError("implement KVStore.begin")

    def rollback(self) -> None:
        raise NotImplementedError("implement KVStore.rollback")

    def commit(self) -> None:
        raise NotImplementedError("implement KVStore.commit")


def run(script: str) -> list[str]:
    """Execute one command per line and return the produced output lines."""
    raise NotImplementedError("implement run")
