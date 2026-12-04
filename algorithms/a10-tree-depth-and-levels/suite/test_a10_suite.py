"""Suite tests for A10 — Tree depth & levels (algorithms/a10-tree-depth-and-levels)."""

import pytest

from a10 import build_tree, level_order, max_depth


@pytest.mark.parametrize(
    ("values", "depth", "levels"),
    [
        ([42], 1, [[42]]),
        # Right-skewed chain.
        ([1, None, 2, None, 3], 3, [[1], [2], [3]]),
        # The deeper side is on the right.
        ([1, 2, 3, None, None, 4, None, 5], 4, [[1], [2, 3], [4], [5]]),
        # Gaps inside a level are skipped, not filled.
        ([1, 2, 3, 4, None, None, 5], 3, [[1], [2, 3], [4, 5]]),
        ([1, 2, 3, None, 4, 5], 3, [[1], [2, 3], [4, 5]]),
        # Zero, negative and repeated values are ordinary values.
        ([0, -1, 0, 0], 3, [[0], [-1, 0], [0]]),
        ([7, 7, 7, 7, 7, 7, 7], 3, [[7], [7, 7], [7, 7, 7, 7]]),
    ],
)
def test_shapes(values, depth, levels):
    root = build_tree(values)
    assert max_depth(root) == depth
    assert level_order(root) == levels


def test_does_not_modify_the_tree():
    values = [3, 9, 20, None, None, 15, 7]
    root = build_tree(values)
    max_depth(root)
    level_order(root)
    assert root == build_tree(values), "the tree was modified"


def test_calls_do_not_share_state():
    first = level_order(build_tree([1, 2]))
    second = level_order(build_tree([3]))
    assert first == [[1], [2]]
    assert second == [[3]]
    assert level_order(None) == []


def test_complete_tree():
    height = 12
    root = build_tree(list(range(2**height - 1)))
    assert max_depth(root) == height
    levels = level_order(root)
    assert [len(level) for level in levels] == [2**i for i in range(height)]
    assert levels[-1] == list(range(2 ** (height - 1) - 1, 2**height - 1))


def test_long_skewed_chain():
    depth = 500
    values = [0]
    for i in range(1, depth):
        values += [i, None]
    root = build_tree(values)
    assert max_depth(root) == depth
    assert level_order(root) == [[i] for i in range(depth)]
