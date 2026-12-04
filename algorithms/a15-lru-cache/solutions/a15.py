"""A15 — LRU cache: reference solution, both required variants."""

from collections import OrderedDict
from collections.abc import Hashable


class _Node:
    """Doubly linked list node used by the manual LRUCache."""

    __slots__ = ("key", "value", "prev", "next")

    def __init__(self, key=None, value=None) -> None:
        self.key = key
        self.value = value
        self.prev: _Node | None = None
        self.next: _Node | None = None


class LRUCache:
    """Capacity-limited LRU cache: dict + hand-written doubly linked list, O(1) ops."""

    def __init__(self, capacity: int) -> None:
        self.capacity = capacity
        self._nodes: dict[object, _Node] = {}
        self._head = _Node()
        self._tail = _Node()
        self._head.next = self._tail
        self._tail.prev = self._head

    def _unlink(self, node: _Node) -> None:
        node.prev.next = node.next
        node.next.prev = node.prev

    def _push_front(self, node: _Node) -> None:
        node.prev = self._head
        node.next = self._head.next
        self._head.next.prev = node
        self._head.next = node

    def get(self, key: Hashable) -> object:
        """Return the value for key, or -1; a hit counts as a use."""
        node = self._nodes.get(key)
        if node is None:
            return -1
        self._unlink(node)
        self._push_front(node)
        return node.value

    def put(self, key: Hashable, value: object) -> None:
        """Insert or update key; an update counts as a use."""
        node = self._nodes.get(key)
        if node is not None:
            node.value = value
            self._unlink(node)
            self._push_front(node)
            return

        node = _Node(key, value)
        self._nodes[key] = node
        self._push_front(node)
        if len(self._nodes) > self.capacity:
            lru = self._tail.prev
            self._unlink(lru)
            del self._nodes[lru.key]

    def __len__(self) -> int:
        return len(self._nodes)


class OrderedDictLRUCache:
    """Same cache built on collections.OrderedDict, for comparison."""

    def __init__(self, capacity: int) -> None:
        self.capacity = capacity
        self._data: OrderedDict[object, object] = OrderedDict()

    def get(self, key: Hashable) -> object:
        """Return the value for key, or -1; a hit counts as a use."""
        if key not in self._data:
            return -1
        self._data.move_to_end(key)
        return self._data[key]

    def put(self, key: Hashable, value: object) -> None:
        """Insert or update key; an update counts as a use."""
        if key in self._data:
            self._data[key] = value
            self._data.move_to_end(key)
            return
        self._data[key] = value
        if len(self._data) > self.capacity:
            self._data.popitem(last=False)

    def __len__(self) -> int:
        return len(self._data)
