"""Tests for A10 — Tree depth & levels (algorithms/a10-tree-depth-and-levels)."""

from a10 import build_tree, level_order, max_depth


def test_max_depth():
    t1 = build_tree([3, 9, 20, None, None, 15, 7])
    assert max_depth(t1) == 3
    assert max_depth(None) == 0
    t2 = build_tree([1, 2, None, 3, None, 4])
    assert max_depth(t2) == 4


def test_level_order():
    t1 = build_tree([3, 9, 20, None, None, 15, 7])
    assert level_order(t1) == [[3], [9, 20], [15, 7]]
    assert level_order(None) == []
    t2 = build_tree([1, 2, None, 3, None, 4])
    assert level_order(t2) == [[1], [2], [3], [4]]


def test_level_order_complete_tree():
    t3 = build_tree([1, 2, 3, 4, 5, 6, 7])
    assert level_order(t3) == [[1], [2, 3], [4, 5, 6, 7]]
