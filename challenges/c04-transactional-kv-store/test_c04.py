"""Tests for C4 — Transactional key-value store (challenges/c04-transactional-kv-store)."""

import time

import pytest

from c04 import KVStore, NoTransaction, run

TIME_LIMIT = 0.5


def test_basic_ops():
    db = KVStore()
    assert db.get("a") is None
    db.set("a", "10")
    db.set("b", "10")
    assert db.get("a") == "10"
    assert db.count("10") == 2
    assert db.delete("a") is True
    assert db.delete("a") is False
    assert db.count("10") == 1
    db.set("b", "20")
    assert db.count("10") == 0 and db.count("20") == 1


def test_rollback_restores_sets_and_deletes():
    db = KVStore()
    db.set("a", "1")
    db.begin()
    db.set("a", "2")
    db.set("new", "x")
    db.delete("a")
    db.rollback()
    assert db.get("a") == "1"
    assert db.get("new") is None
    assert db.count("1") == 1 and db.count("x") == 0


def test_nested_transactions():
    db = KVStore()
    db.set("a", "1")
    db.begin()
    db.set("a", "2")
    db.begin()
    db.set("a", "3")
    db.rollback()  # undoes only the inner transaction
    assert db.get("a") == "2"
    db.rollback()
    assert db.get("a") == "1"


def test_commit_applies_all_open_transactions():
    db = KVStore()
    db.begin()
    db.set("a", "1")
    db.begin()
    db.set("b", "2")
    db.commit()
    assert db.get("a") == "1" and db.get("b") == "2"
    with pytest.raises(NoTransaction):
        db.rollback()  # nothing left open
    with pytest.raises(NoTransaction):
        db.commit()


def test_script_runner():
    script = """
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
    """
    assert run(script) == [
        "10",
        "NULL",
        "1",
        "20",
        "0",
        "10",
        "NO TRANSACTION",
        "ERROR unknown command FLY",
        "ERROR wrong number of arguments for GET",
    ]


def test_count_is_fast():
    db = KVStore()
    for i in range(100_000):
        db.set(f"k{i}", str(i % 10))
    started = time.perf_counter()
    for _ in range(1_000):
        assert db.count("3") == 10_000
    elapsed = time.perf_counter() - started
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - count() should not scan every key"


def test_rollback_cost_scales_with_changes_not_store_size():
    db = KVStore()
    for i in range(200_000):
        db.set(f"k{i}", "v")
    started = time.perf_counter()
    for _ in range(500):
        db.begin()
        db.set("k1", "changed")
        db.rollback()
    elapsed = time.perf_counter() - started
    assert elapsed < TIME_LIMIT, (
        f"took {elapsed:.3f}s - begin()/rollback() should not copy the whole store"
    )
    assert db.get("k1") == "v"
