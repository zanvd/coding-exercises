"""Tests for A14 — Course order (algorithms/a14-course-order)."""

from a14 import course_order


def is_valid_order(n, prereqs, order):
    if sorted(order) != list(range(n)):
        return False
    pos = {course: i for i, course in enumerate(order)}
    return all(pos[p] < pos[c] for c, p in prereqs)


def test_simple_chain():
    assert course_order(2, [(1, 0)]) == [0, 1]


def test_diamond_returns_a_valid_order():
    prereqs = [(1, 0), (2, 0), (3, 1), (3, 2)]
    assert is_valid_order(4, prereqs, course_order(4, prereqs))


def test_two_course_cycle_returns_empty():
    assert course_order(2, [(1, 0), (0, 1)]) == []


def test_no_prerequisites():
    assert sorted(course_order(3, [])) == [0, 1, 2]


def test_self_loop_returns_empty():
    assert course_order(1, [(0, 0)]) == []


def test_three_course_cycle_returns_empty():
    assert course_order(3, [(1, 0), (2, 1), (1, 2)]) == []


def test_long_chain():
    n = 100_000
    chain = [(i, i - 1) for i in range(1, n)]
    assert is_valid_order(n, chain, course_order(n, chain))
