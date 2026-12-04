"""C1 — Text stats CLI."""


def tokenize(text: str) -> list[str]:
    """Lowercase the text and return words made of letters, digits and apostrophes."""
    raise NotImplementedError("implement tokenize")


def stats(text: str, top: int = 5) -> dict:
    """Return line, word, uniqueness and top-word statistics for text."""
    raise NotImplementedError("implement stats")


def main(argv: list[str] | None = None) -> int:
    """Run the CLI and return its exit code."""
    raise NotImplementedError("implement main")


if __name__ == "__main__":
    raise SystemExit(main())
