"""A13 — Cheapest route: reference solution."""

import heapq
import math


def shortest_path(
    graph: dict[str, dict[str, int]], start: str, goal: str
) -> tuple[float, list[str]]:
    """Return the cheapest cost and route from start to goal.

    Dijkstra with predecessor links: O((V + E) log V) time, O(V) space.
    """
    if start == goal:
        return 0, [start]

    distances: dict[str, int] = {start: 0}
    previous: dict[str, str] = {}
    visited: set[str] = set()
    heap = [(0, start)]

    while heap:
        cost, node = heapq.heappop(heap)
        if node == goal:
            break
        if node in visited:
            continue
        visited.add(node)
        for neighbour, weight in graph.get(node, {}).items():
            candidate = cost + weight
            if candidate < distances.get(neighbour, math.inf):
                distances[neighbour] = candidate
                previous[neighbour] = node
                heapq.heappush(heap, (candidate, neighbour))

    if goal not in distances:
        return math.inf, []

    route = [goal]
    while route[-1] != start:
        route.append(previous[route[-1]])
    route.reverse()
    return distances[goal], route
