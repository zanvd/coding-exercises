"""Suite tests for A14 — Course order (algorithms/a14-course-order)."""

import random
import time

import pytest

from a14 import course_order

TIME_LIMIT = 1.0


def is_valid_order(n, prereqs, order):
    if sorted(order) != list(range(n)):
        return False
    pos = {course: i for i, course in enumerate(order)}
    return all(pos[p] < pos[c] for c, p in prereqs)


def random_dag(rng, n, edges):
    """Edges that all point forward along a hidden random order of the courses."""
    hidden = list(range(n))
    rng.shuffle(hidden)
    prereqs = []
    for _ in range(edges):
        first, second = sorted(rng.sample(range(n), 2))
        prereqs.append((hidden[second], hidden[first]))
    return prereqs


@pytest.mark.parametrize(
    ("n", "prereqs"),
    [
        # Repeated pairs must not count twice.
        (2, [(1, 0), (1, 0)]),
        (3, [(2, 0), (2, 1), (2, 0)]),
        # Courses with no prerequisites and no dependants still appear.
        (5, [(1, 0)]),
        # Separate components.
        (6, [(1, 0), (3, 2), (5, 4)]),
        # Numbered against the dependency direction.
        (4, [(0, 1), (1, 2), (2, 3)]),
        # Fan-in and fan-out.
        (6, [(5, 0), (5, 1), (5, 2), (5, 3), (5, 4)]),
        (6, [(1, 0), (2, 0), (3, 0), (4, 0), (5, 0)]),
    ],
)
def test_valid_orders(n, prereqs):
    assert is_valid_order(n, prereqs, course_order(n, prereqs))


@pytest.mark.parametrize(
    ("n", "prereqs"),
    [
        # The cycle is in a component that doesn't contain course 0.
        (4, [(1, 0), (3, 2), (2, 3)]),
        # The cycle is downstream of a valid chain.
        (4, [(1, 0), (2, 1), (3, 2), (1, 3)]),
        # A self-loop among ordinary prerequisites.
        (3, [(1, 0), (2, 2)]),
        (5, [(0, 1), (1, 2), (2, 3), (3, 4), (4, 0)]),
    ],
)
def test_cycles_return_empty(n, prereqs):
    assert course_order(n, prereqs) == []


def test_no_courses():
    assert course_order(0, []) == []


def test_does_not_mutate_input():
    prereqs = [(3, 1), (1, 0), (3, 2), (2, 0)]
    course_order(4, prereqs)
    assert prereqs == [(3, 1), (1, 0), (3, 2), (2, 0)], "input was mutated"


def test_random_graphs():
    rng = random.Random(14)
    for _ in range(200):
        n = rng.randint(2, 12)
        prereqs = random_dag(rng, n, rng.randint(0, 20))
        assert is_valid_order(n, prereqs, course_order(n, prereqs)), (n, prereqs)
        if prereqs:
            # Adding any existing edge in reverse closes a cycle.
            course, prereq = rng.choice(prereqs)
            cyclic = [*prereqs, (prereq, course)]
            assert course_order(n, cyclic) == [], (n, cyclic)


def test_long_chain_numbered_backwards():
    n = 100_000
    chain = [(i, i + 1) for i in range(n - 1)]
    assert course_order(n, chain) == list(range(n - 1, -1, -1))


def test_long_cycle():
    n = 100_000
    cycle = [(i, i - 1) for i in range(1, n)] + [(0, n - 1)]
    assert course_order(n, cycle) == []


def test_dense_graph_is_fast():
    rng = random.Random(140)
    n = 20_000
    prereqs = random_dag(rng, n, 200_000)
    started = time.perf_counter()
    order = course_order(n, prereqs)
    elapsed = time.perf_counter() - started
    assert is_valid_order(n, prereqs, order)
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - aim for O(V + E)"
