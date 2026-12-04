"""A1 — Clean palindrome: reference solution."""


def is_palindrome(s: str) -> bool:
    """Return True if s is a palindrome ignoring case and non-alphanumerics.

    Two pointers move inward, skipping ignored characters, so no cleaned copy is
    built: O(n) time, O(1) extra space.
    """
    left, right = 0, len(s) - 1
    while left < right:
        while left < right and not s[left].isalnum():
            left += 1
        while left < right and not s[right].isalnum():
            right -= 1
        if s[left].casefold() != s[right].casefold():
            return False
        left += 1
        right -= 1
    return True
