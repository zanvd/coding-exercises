"""A13 — Cheapest route.

Find the cheapest directed route between two nodes with non-negative edge costs.
Return (total_cost, path), or (math.inf, []) when the goal is unreachable.
"""


def shortest_path(
    graph: dict[str, dict[str, int]], start: str, goal: str
) -> tuple[float, list[str]]:
    """Return the cheapest cost and the route from start to goal."""
    raise NotImplementedError("implement shortest_path")
