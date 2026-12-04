"""A5 — Balanced brackets: reference solution."""

_PAIRS = {")": "(", "]": "[", "}": "{"}
_OPENERS = set(_PAIRS.values())


def is_balanced(s: str) -> bool:
    """Return True if the brackets in s are balanced and properly nested.

    One left-to-right scan with a stack: O(n) time, O(n) space.
    """
    stack: list[str] = []
    for char in s:
        if char in _OPENERS:
            stack.append(char)
        elif char in _PAIRS:
            if not stack or stack[-1] != _PAIRS[char]:
                return False
            stack.pop()
    return not stack
