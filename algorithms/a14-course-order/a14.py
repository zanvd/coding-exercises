"""A14 — Course order.

Return a valid order for courses 0..n-1 given (course, prereq) pairs, or [] if the
prerequisites contain a cycle.
"""


def course_order(n: int, prereqs: list[tuple[int, int]]) -> list[int]:
    """Return any valid topological order, or [] when no order exists."""
    raise NotImplementedError("implement course_order")
