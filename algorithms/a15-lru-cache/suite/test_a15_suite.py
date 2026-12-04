"""Suite tests for A15 — LRU cache (algorithms/a15-lru-cache)."""

import inspect
import random
import time

import pytest

import a15
from a15 import LRUCache, OrderedDictLRUCache

TIME_LIMIT = 1.0

both = pytest.mark.parametrize("cache_class", [LRUCache, OrderedDictLRUCache])


class Model:
    """Plain list, least recently used first: slow but obviously right."""

    def __init__(self, capacity):
        self.capacity = capacity
        self.items = []

    def get(self, key):
        for i, (k, v) in enumerate(self.items):
            if k == key:
                self.items.append(self.items.pop(i))
                return v
        return -1

    def put(self, key, value):
        self.items = [(k, v) for k, v in self.items if k != key]
        self.items.append((key, value))
        if len(self.items) > self.capacity:
            self.items.pop(0)

    def __len__(self):
        return len(self.items)


@both
def test_starts_empty(cache_class):
    cache = cache_class(3)
    assert len(cache) == 0
    assert cache.get("missing") == -1


@both
def test_miss_does_not_change_order_or_size(cache_class):
    cache = cache_class(2)
    cache.put(1, 1)
    cache.put(2, 2)
    assert cache.get(99) == -1
    assert len(cache) == 2
    cache.put(3, 3)  # 1 is still the least recently used
    assert cache.get(1) == -1
    assert cache.get(2) == 2


@both
def test_update_does_not_grow_or_evict(cache_class):
    cache = cache_class(2)
    cache.put(1, 1)
    cache.put(2, 2)
    cache.put(1, 10)
    assert len(cache) == 2
    assert cache.get(2) == 2
    assert cache.get(1) == 10


@both
def test_repeated_update_of_one_key(cache_class):
    cache = cache_class(3)
    for value in range(10):
        cache.put("a", value)
    assert len(cache) == 1
    assert cache.get("a") == 9


@both
def test_falsy_values_are_stored(cache_class):
    cache = cache_class(3)
    cache.put("zero", 0)
    cache.put("empty", "")
    cache.put("none", None)
    assert cache.get("zero") == 0
    assert cache.get("empty") == ""
    assert cache.get("none") is None


@both
def test_any_hashable_key(cache_class):
    cache = cache_class(3)
    cache.put((1, 2), "tuple")
    cache.put("1", "string")
    cache.put(1, "int")
    assert cache.get((1, 2)) == "tuple"
    assert cache.get("1") == "string"
    assert cache.get(1) == "int"


@both
def test_capacity_one_update_then_insert(cache_class):
    cache = cache_class(1)
    cache.put("a", 1)
    cache.put("a", 2)
    assert cache.get("a") == 2
    cache.put("b", 3)
    assert cache.get("a") == -1
    assert cache.get("b") == 3
    assert len(cache) == 1


@both
def test_instances_are_independent(cache_class):
    first, second = cache_class(2), cache_class(2)
    first.put("a", 1)
    assert second.get("a") == -1
    assert len(second) == 0


@both
def test_random_operations_match_model(cache_class):
    rng = random.Random(15)
    for capacity in (1, 2, 3, 5, 8):
        cache, model = cache_class(capacity), Model(capacity)
        for step in range(2000):
            key = rng.randrange(capacity * 2)
            if rng.random() < 0.5:
                cache.put(key, step)
                model.put(key, step)
            else:
                assert cache.get(key) == model.get(key), (capacity, step)
            assert len(cache) == len(model)


def test_lru_cache_uses_its_own_linked_list():
    source = inspect.getsource(a15.LRUCache)
    assert "OrderedDict" not in source, "LRUCache must use a plain dict and a linked list"


@both
def test_large_capacity_is_fast(cache_class):
    # Moving keys around in a plain list costs O(capacity) per operation.
    rng = random.Random(150)
    keys = [rng.randrange(100_000) for _ in range(300_000)]
    cache = cache_class(50_000)
    started = time.perf_counter()
    for i, key in enumerate(keys):
        if i % 2:
            cache.put(key, i)
        else:
            cache.get(key)
    elapsed = time.perf_counter() - started
    assert len(cache) == 50_000
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - aim for O(1) per operation"
