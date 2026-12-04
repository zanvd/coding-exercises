"""C1 — Text stats CLI: reference solution."""

import argparse
import json
import re
import sys
from collections import Counter

_WORD = re.compile(r"[a-z0-9']+")


def tokenize(text: str) -> list[str]:
    """Lowercase the text and return words made of letters, digits and apostrophes."""
    words = (word.strip("'") for word in _WORD.findall(text.lower()))
    return [word for word in words if word]


def stats(text: str, top: int = 5) -> dict:
    """Return line, word, uniqueness and top-word statistics for text."""
    words = tokenize(text)
    counts = Counter(words)
    average = round(sum(map(len, words)) / len(words), 2) if words else 0.0
    ranked = sorted(counts.items(), key=lambda item: (-item[1], item[0]))
    return {
        "lines": len(text.splitlines()),
        "words": len(words),
        "unique": len(counts),
        "avg_word_length": average,
        "top": ranked[:top],
    }


def _build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="textstats")
    parser.add_argument("path", help="file to read, or - for stdin")
    parser.add_argument("--top", type=int, default=5, metavar="N")
    parser.add_argument("--json", action="store_true")
    return parser


def main(argv: list[str] | None = None) -> int:
    """Run the CLI and return its exit code."""
    args = _build_parser().parse_args(argv)

    if args.path == "-":
        text = sys.stdin.read()
    else:
        try:
            with open(args.path, encoding="utf-8") as handle:
                text = handle.read()
        except FileNotFoundError:
            print(f"error: {args.path} not found", file=sys.stderr)
            return 1

    result = stats(text, top=args.top)
    if args.json:
        print(json.dumps(result))
        return 0

    print(f"lines: {result['lines']}")
    print(f"words: {result['words']}")
    print(f"unique: {result['unique']}")
    print(f"avg_word_length: {result['avg_word_length']}")
    print("top:")
    for word, count in result["top"]:
        print(f"  {word}: {count}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
