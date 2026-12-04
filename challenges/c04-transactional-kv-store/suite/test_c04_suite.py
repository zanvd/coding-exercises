"""Suite tests for C4 — Transactional key-value store (challenges/c04-transactional-kv-store)."""

import random
import time

import pytest

from c04 import KVStore, NoTransaction, run

TIME_LIMIT = 0.5


class Model:
    """Snapshots of a plain dict: slow but obviously right."""

    def __init__(self):
        self.data = {}
        self.saved = []

    def set(self, key, value):
        self.data[key] = value

    def get(self, key):
        return self.data.get(key)

    def delete(self, key):
        return self.data.pop(key, None) is not None

    def count(self, value):
        return sum(1 for v in self.data.values() if v == value)

    def begin(self):
        self.saved.append(dict(self.data))

    def rollback(self):
        if not self.saved:
            raise NoTransaction
        self.data = self.saved.pop()

    def commit(self):
        if not self.saved:
            raise NoTransaction
        self.saved.clear()


def test_setting_the_same_value_does_not_double_count():
    db = KVStore()
    db.set("a", "1")
    db.set("a", "1")
    assert db.count("1") == 1


def test_count_of_unknown_value_and_after_delete():
    db = KVStore()
    assert db.count("never") == 0
    db.set("a", "x")
    db.delete("a")
    db.delete("a")
    assert db.count("x") == 0


def test_empty_string_is_a_value():
    db = KVStore()
    db.set("a", "")
    assert db.get("a") == ""
    assert db.count("") == 1
    assert db.delete("a") is True


def test_instances_are_independent():
    first, second = KVStore(), KVStore()
    first.set("a", "1")
    first.begin()
    assert second.get("a") is None
    with pytest.raises(NoTransaction):
        second.rollback()


def test_rollback_after_many_changes_to_one_key():
    db = KVStore()
    db.set("a", "1")
    db.begin()
    for value in ("2", "3", "4"):
        db.set("a", value)
    db.delete("a")
    db.set("a", "5")
    db.rollback()
    assert db.get("a") == "1"
    assert [db.count(v) for v in ("1", "2", "3", "4", "5")] == [1, 0, 0, 0, 0]


def test_inner_delete_of_outer_creation():
    db = KVStore()
    db.begin()
    db.set("new", "v")
    db.begin()
    assert db.delete("new") is True
    assert db.count("v") == 0
    db.rollback()
    assert db.get("new") == "v" and db.count("v") == 1
    db.rollback()
    assert db.get("new") is None and db.count("v") == 0


def test_delete_of_missing_key_inside_a_transaction():
    db = KVStore()
    db.begin()
    assert db.delete("ghost") is False
    db.rollback()
    assert db.get("ghost") is None
    assert db.count("ghost") == 0


def test_empty_transaction_rollback_is_a_no_op():
    db = KVStore()
    db.set("a", "1")
    db.begin()
    db.rollback()
    assert db.get("a") == "1" and db.count("1") == 1


def test_inner_rollback_then_outer_commit():
    db = KVStore()
    db.begin()
    db.set("outer", "1")
    db.begin()
    db.set("inner", "2")
    db.rollback()
    db.commit()
    assert db.get("outer") == "1"
    assert db.get("inner") is None


def test_rollback_after_commit_only_undoes_the_new_transaction():
    db = KVStore()
    db.begin()
    db.set("a", "1")
    db.commit()
    db.begin()
    db.set("a", "2")
    db.set("b", "3")
    db.rollback()
    assert db.get("a") == "1" and db.get("b") is None
    assert db.count("1") == 1 and db.count("2") == 0


def test_random_operations_match_model():
    rng = random.Random(4)
    for _ in range(50):
        db, model = KVStore(), Model()
        for step in range(300):
            op = rng.choice(["set", "set", "get", "delete", "count", "begin", "rollback", "commit"])
            key, value = rng.choice("abcd"), rng.choice("xyz")
            if op == "set":
                db.set(key, value)
                model.set(key, value)
            elif op == "get":
                assert db.get(key) == model.get(key), step
            elif op == "delete":
                assert db.delete(key) == model.delete(key), step
            elif op == "count":
                assert db.count(value) == model.count(value), step
            elif op == "begin":
                db.begin()
                model.begin()
            else:
                expected_error = not model.saved
                try:
                    getattr(db, op)()
                except NoTransaction:
                    assert expected_error, step
                else:
                    assert not expected_error, step
                if model.saved:
                    getattr(model, op)()
            for v in "xyz":
                assert db.count(v) == model.count(v), step


def test_run_uses_a_fresh_store_each_time():
    assert run("SET a 1\nBEGIN") == []
    assert run("GET a\nROLLBACK") == ["NULL", "NO TRANSACTION"]


@pytest.mark.parametrize(
    ("script", "output"),
    [
        ("", []),
        ("\n   \n\t\n", []),
        # Command names ignore case; keys and values don't.
        ("set a Hello\nGet a\nGET A", ["Hello", "NULL"]),
        ("SET k V\ncount V\ncount v", ["1", "0"]),
        # Unknown commands keep the name as typed.
        ("fly away", ["ERROR unknown command fly"]),
        ("Fly", ["ERROR unknown command Fly"]),
        # Argument errors use the upper-case name.
        ("set a", ["ERROR wrong number of arguments for SET"]),
        ("SET a b c", ["ERROR wrong number of arguments for SET"]),
        ("begin now", ["ERROR wrong number of arguments for BEGIN"]),
        ("COUNT", ["ERROR wrong number of arguments for COUNT"]),
        ("delete a b", ["ERROR wrong number of arguments for DELETE"]),
        ("ROLLBACK 1", ["ERROR wrong number of arguments for ROLLBACK"]),
        # Commands without output.
        ("DELETE missing\nBEGIN\nSET a 1\nCOMMIT", []),
        ("COMMIT\ncommit", ["NO TRANSACTION", "NO TRANSACTION"]),
        # Indentation and extra spaces between words.
        ("   SET   a    1  \n\tGET a", ["1"]),
        # An error line doesn't stop the script.
        ("GET\nSET a 1\nGET a", ["ERROR wrong number of arguments for GET", "1"]),
    ],
)
def test_run_edge_cases(script, output):
    assert run(script) == output


def test_commit_cost_does_not_depend_on_store_size():
    db = KVStore()
    for i in range(200_000):
        db.set(f"k{i}", "v")
    started = time.perf_counter()
    for i in range(500):
        db.begin()
        db.set("k1", str(i))
        db.commit()
    elapsed = time.perf_counter() - started
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - commit() should not copy the whole store"
    assert db.get("k1") == "499"


def test_count_stays_fast_inside_deep_transactions():
    db = KVStore()
    for i in range(10_000):
        db.begin()
        db.set(f"k{i}", str(i % 10))
    started = time.perf_counter()
    for _ in range(1_000):
        assert db.count("3") == 1_000
    elapsed = time.perf_counter() - started
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - count() should not walk the transactions"
    for _ in range(10_000):
        db.rollback()
    assert db.count("3") == 0
