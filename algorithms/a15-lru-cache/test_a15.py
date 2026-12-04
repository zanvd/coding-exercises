"""Tests for A15 — LRU cache (algorithms/a15-lru-cache)."""

import random
import time

import pytest

from a15 import LRUCache

TIME_LIMIT = 1.0


def test_eviction_and_use_order():
    c = LRUCache(2)
    c.put(1, 1)
    c.put(2, 2)
    assert c.get(1) == 1  # 1 is now most recently used
    c.put(3, 3)  # evicts 2
    assert c.get(2) == -1
    c.put(4, 4)  # evicts 1
    assert c.get(1) == -1
    assert c.get(3) == 3
    assert c.get(4) == 4
    c.put(3, 30)  # an update counts as a use
    c.put(5, 5)  # evicts 4
    assert c.get(4) == -1
    assert c.get(3) == 30
    assert c.get(5) == 5
    assert len(c) == 2


def test_capacity_one():
    one = LRUCache(1)
    one.put("a", 1)
    one.put("b", 2)
    assert one.get("a") == -1 and one.get("b") == 2


def test_many_operations_are_fast():
    random.seed(0)
    big = LRUCache(1000)
    started = time.perf_counter()
    for i in range(200_000):
        k = random.randrange(5000)
        if i % 2:
            big.put(k, i)
        else:
            big.get(k)
    elapsed = time.perf_counter() - started
    assert len(big) == 1000
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - aim for O(1) per operation"
