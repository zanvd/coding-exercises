"""A14 — Course order: reference solution."""

from collections import deque


def course_order(n: int, prereqs: list[tuple[int, int]]) -> list[int]:
    """Return any valid topological order, or [] when no order exists.

    Kahn's algorithm, iterative so long chains are safe: O(V + E) time and space.
    """
    dependants: list[list[int]] = [[] for _ in range(n)]
    in_degree = [0] * n
    for course, prereq in set(prereqs):
        dependants[prereq].append(course)
        in_degree[course] += 1

    ready = deque(course for course in range(n) if in_degree[course] == 0)
    order: list[int] = []
    while ready:
        course = ready.popleft()
        order.append(course)
        for dependant in dependants[course]:
            in_degree[dependant] -= 1
            if in_degree[dependant] == 0:
                ready.append(dependant)

    return order if len(order) == n else []
