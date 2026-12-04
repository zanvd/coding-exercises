"""A15 — LRU cache.

Implement a fixed-capacity least-recently-used cache twice: LRUCache with a plain dict
plus a hand-written doubly linked list, and OrderedDictLRUCache with collections.OrderedDict.
"""


class LRUCache:
    def __init__(self, capacity: int) -> None:
        raise NotImplementedError("implement LRUCache")

    def get(self, key):
        """Return the value for key, or -1; a hit counts as a use."""
        raise NotImplementedError("implement LRUCache.get")

    def put(self, key, value) -> None:
        """Insert or update key; an update counts as a use."""
        raise NotImplementedError("implement LRUCache.put")

    def __len__(self) -> int:
        raise NotImplementedError("implement LRUCache.__len__")


class OrderedDictLRUCache:
    def __init__(self, capacity: int) -> None:
        raise NotImplementedError("implement OrderedDictLRUCache")

    def get(self, key):
        """Return the value for key, or -1; a hit counts as a use."""
        raise NotImplementedError("implement OrderedDictLRUCache.get")

    def put(self, key, value) -> None:
        """Insert or update key; an update counts as a use."""
        raise NotImplementedError("implement OrderedDictLRUCache.put")

    def __len__(self) -> int:
        raise NotImplementedError("implement OrderedDictLRUCache.__len__")
