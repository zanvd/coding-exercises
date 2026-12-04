"""Suite tests for A13 — Cheapest route (algorithms/a13-cheapest-route)."""

import copy
import math
import random
import time

import pytest

from a13 import shortest_path

TIME_LIMIT = 1.0


def route_cost(graph, path):
    return sum(graph[a][b] for a, b in zip(path, path[1:]))


@pytest.mark.parametrize(
    ("graph", "expected"),
    [
        # The cheapest first edge doesn't lead to the cheapest route.
        ({"S": {"A": 1, "B": 2}, "A": {"G": 10}, "B": {"G": 1}}, (3, ["S", "B", "G"])),
        # Fewest edges isn't cheapest.
        ({"S": {"G": 10, "A": 1}, "A": {"B": 1}, "B": {"G": 1}}, (3, ["S", "A", "B", "G"])),
        # A node first reached expensively must be relaxed when a cheaper way appears.
        ({"S": {"A": 5, "B": 1}, "B": {"A": 1}, "A": {"G": 1}}, (3, ["S", "B", "A", "G"])),
        # Stop when the goal is settled, not when it's first discovered.
        ({"S": {"G": 10, "A": 1}, "A": {"G": 1}}, (2, ["S", "A", "G"])),
        # Zero-cost edges.
        ({"S": {"A": 0}, "A": {"G": 0}}, (0, ["S", "A", "G"])),
        # Cycles don't loop forever.
        ({"S": {"A": 1}, "A": {"S": 1, "G": 5}}, (6, ["S", "A", "G"])),
    ],
)
def test_edge_cases(graph, expected):
    assert shortest_path(graph, "S", "G") == expected


@pytest.mark.parametrize(
    ("graph", "start", "goal"),
    [
        # Edges are directed.
        ({"A": {"B": 1}}, "B", "A"),
        # The start has no outgoing edges.
        ({"A": {"B": 1}}, "C", "A"),
        # The goal isn't in the graph at all.
        ({"A": {"B": 1}}, "A", "Z"),
        ({}, "A", "B"),
    ],
)
def test_unreachable(graph, start, goal):
    assert shortest_path(graph, start, goal) == (math.inf, [])


def test_start_equals_goal_outside_the_graph():
    assert shortest_path({}, "X", "X") == (0, ["X"])


def test_ties_return_any_cheapest_route():
    graph = {"S": {"A": 2, "B": 1}, "A": {"G": 1}, "B": {"G": 2}}
    cost, path = shortest_path(graph, "S", "G")
    assert cost == 3
    assert path in (["S", "A", "G"], ["S", "B", "G"])


def test_does_not_mutate_input():
    graph = {"A": {"B": 4, "C": 2}, "B": {"D": 5}, "C": {"B": 1, "D": 8}}
    before = copy.deepcopy(graph)
    shortest_path(graph, "A", "D")
    shortest_path(graph, "A", "Z")
    assert graph == before, "the graph was mutated"


def bellman_ford(graph, start):
    costs = {start: 0}
    for _ in range(len(graph) + 1):
        for node, edges in graph.items():
            if node in costs:
                for neighbour, weight in edges.items():
                    if costs[node] + weight < costs.get(neighbour, math.inf):
                        costs[neighbour] = costs[node] + weight
    return costs


def test_random_graphs_match_bellman_ford():
    rng = random.Random(13)
    for _ in range(100):
        nodes = [f"n{i}" for i in range(rng.randint(3, 9))]
        graph = {
            node: {other: rng.randint(0, 9) for other in rng.sample(nodes, rng.randint(0, 3))}
            for node in nodes
        }
        start, goal = rng.choice(nodes), rng.choice(nodes)
        expected = bellman_ford(graph, start).get(goal, math.inf)
        cost, path = shortest_path(graph, start, goal)
        assert cost == expected, (graph, start, goal)
        if expected == math.inf:
            assert path == []
        else:
            assert path[0] == start and path[-1] == goal
            assert route_cost(graph, path) == cost


def test_large_grid_is_fast():
    size = 200
    graph = {
        f"{row},{col}": {
            f"{row + dr},{col + dc}": 1
            for dr, dc in ((1, 0), (-1, 0), (0, 1), (0, -1))
            if 0 <= row + dr < size and 0 <= col + dc < size
        }
        for row in range(size)
        for col in range(size)
    }
    started = time.perf_counter()
    cost, path = shortest_path(graph, "0,0", f"{size - 1},{size - 1}")
    elapsed = time.perf_counter() - started
    assert cost == 2 * (size - 1)
    assert route_cost(graph, path) == cost
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - use a priority queue"


def test_long_chain_is_fast():
    n = 100_000
    graph = {str(i): {str(i + 1): 1} for i in range(n)}
    started = time.perf_counter()
    cost, path = shortest_path(graph, "0", str(n))
    elapsed = time.perf_counter() - started
    assert cost == n
    assert path == [str(i) for i in range(n + 1)]
    assert elapsed < TIME_LIMIT, f"took {elapsed:.3f}s - rebuild the route iteratively"
