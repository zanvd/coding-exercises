"""Suite tests for C1 — Text stats CLI (challenges/c01-text-stats-cli)."""

import io
import json
import subprocess
import sys

import pytest

import c01
from c01 import main, stats, tokenize

SAMPLE = "The cat sat.\nThe cat ran away!\nThe end"
REPORT = "lines: 3\nwords: 9\nunique: 6\navg_word_length: 3.11\ntop:\n  the: 3\n  cat: 2\n"


@pytest.mark.parametrize(
    ("text", "expected"),
    [
        ("Hello WORLD hello", ["hello", "world", "hello"]),
        ("rock'n'roll o'clock", ["rock'n'roll", "o'clock"]),
        ("'''hi'''", ["hi"]),
        ("' '' '''", []),
        # Underscores and hyphens separate words.
        ("snake_case kebab-case", ["snake", "case", "kebab", "case"]),
        ("tabs\tand\nnewlines\r\nhere", ["tabs", "and", "newlines", "here"]),
        ("route66 4x4", ["route66", "4x4"]),
        # Only ASCII letters and digits make up words.
        ("naïve Café", ["na", "ve", "caf"]),
        ("x²", ["x"]),
        ("...!?", []),
    ],
)
def test_tokenize_edge_cases(text, expected):
    assert tokenize(text) == expected


@pytest.mark.parametrize(
    ("text", "lines"),
    [
        ("one line", 1),
        # A trailing newline doesn't start another line.
        ("a\nb\n", 2),
        ("\n\n", 2),
        ("a\r\nb", 2),
        ("a\rb", 2),
    ],
)
def test_line_count_matches_splitlines(text, lines):
    assert stats(text)["lines"] == lines


def test_top_defaults_to_five():
    text = "a a a a a a b b b b b c c c c d d d e e f g"
    assert stats(text)["top"] == [("a", 6), ("b", 5), ("c", 4), ("d", 3), ("e", 2)]


def test_top_longer_than_unique_and_zero():
    assert stats("b a b", top=10)["top"] == [("b", 2), ("a", 1)]
    assert stats("b a b", top=0)["top"] == []


def test_average_is_a_rounded_float():
    assert stats("a bb bb")["avg_word_length"] == 1.67
    result = stats("ab cd")["avg_word_length"]
    assert result == 2.0 and isinstance(result, float)


def test_words_are_counted_case_insensitively():
    result = stats("Cat cat CAT dog")
    assert result["words"] == 4
    assert result["unique"] == 2
    assert result["top"][0] == ("cat", 3)


def test_text_without_words():
    assert stats("!!! ...\n---") == {
        "lines": 2,
        "words": 0,
        "unique": 0,
        "avg_word_length": 0.0,
        "top": [],
    }


@pytest.fixture
def sample_file(tmp_path):
    path = tmp_path / "sample.txt"
    path.write_text(SAMPLE, encoding="utf-8")
    return path


def test_cli_json_is_exactly_json_dumps(sample_file, capsys):
    assert main([str(sample_file), "--json"]) == 0
    assert capsys.readouterr().out == json.dumps(stats(SAMPLE)) + "\n"


def test_cli_options_before_the_path(sample_file, capsys):
    assert main(["--top", "1", "--json", str(sample_file)]) == 0
    assert json.loads(capsys.readouterr().out)["top"] == [["the", 3]]


def test_cli_default_top_is_five(tmp_path, capsys):
    path = tmp_path / "words.txt"
    path.write_text("a b c d e f g", encoding="utf-8")
    assert main([str(path), "--json"]) == 0
    assert len(json.loads(capsys.readouterr().out)["top"]) == 5


def test_cli_empty_file_report(tmp_path, capsys):
    path = tmp_path / "empty.txt"
    path.write_text("", encoding="utf-8")
    assert main([str(path)]) == 0
    assert capsys.readouterr().out == (
        "lines: 0\nwords: 0\nunique: 0\navg_word_length: 0.0\ntop:\n"
    )


def test_cli_stdin_plain_report(monkeypatch, capsys):
    monkeypatch.setattr("sys.stdin", io.StringIO(SAMPLE))
    assert main(["-", "--top", "2"]) == 0
    assert capsys.readouterr().out == REPORT


def test_cli_missing_file_message(tmp_path, capsys):
    missing = tmp_path / "nope.txt"
    assert main([str(missing)]) == 1
    captured = capsys.readouterr()
    assert captured.out == ""
    assert captured.err == f"error: {missing} not found\n"


def test_cli_reads_sys_argv_when_argv_is_none(sample_file, monkeypatch, capsys):
    monkeypatch.setattr("sys.argv", ["c01.py", str(sample_file), "--top", "2"])
    assert main() == 0
    assert capsys.readouterr().out == REPORT


def run_script(*args, stdin=""):
    return subprocess.run(
        [sys.executable, c01.__file__, *args],
        input=stdin,
        capture_output=True,
        text=True,
        encoding="utf-8",
        timeout=30,
        check=False,
    )


def test_runs_as_a_script(sample_file):
    result = run_script(str(sample_file), "--top", "2")
    assert result.returncode == 0
    assert result.stdout == REPORT


def test_script_reads_stdin():
    result = run_script("-", "--json", stdin="hello hello world\n")
    assert result.returncode == 0
    assert json.loads(result.stdout)["unique"] == 2


def test_script_exit_status_for_missing_file(tmp_path):
    missing = tmp_path / "nope.txt"
    result = run_script(str(missing))
    assert result.returncode == 1
    assert result.stdout == ""
    assert result.stderr == f"error: {missing} not found\n"
