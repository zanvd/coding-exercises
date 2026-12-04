"""Tests for C1 — Text stats CLI (challenges/c01-text-stats-cli)."""

import io
import json

from c01 import main, stats, tokenize

SAMPLE = "The cat sat.\nThe cat ran away!\nThe end"


def test_tokenize():
    assert tokenize("Don't stop—it's 2 AM!") == ["don't", "stop", "it's", "2", "am"]
    assert tokenize("'quoted' words''") == ["quoted", "words"]
    assert tokenize("") == []


def test_stats():
    assert stats(SAMPLE, top=2) == {
        "lines": 3,
        "words": 9,
        "unique": 6,
        "avg_word_length": 3.11,
        "top": [("the", 3), ("cat", 2)],
    }


def test_stats_empty():
    assert stats("") == {
        "lines": 0,
        "words": 0,
        "unique": 0,
        "avg_word_length": 0.0,
        "top": [],
    }


def test_ties_are_alphabetical():
    assert stats("b a b a c", top=2)["top"] == [("a", 2), ("b", 2)]


def test_cli_text_report(tmp_path, capsys):
    f = tmp_path / "sample.txt"
    f.write_text(SAMPLE, encoding="utf-8")
    assert main([str(f), "--top", "2"]) == 0
    assert capsys.readouterr().out == (
        "lines: 3\nwords: 9\nunique: 6\navg_word_length: 3.11\ntop:\n  the: 3\n  cat: 2\n"
    )


def test_cli_json(tmp_path, capsys):
    f = tmp_path / "sample.txt"
    f.write_text(SAMPLE, encoding="utf-8")
    assert main([str(f), "--json", "--top", "1"]) == 0
    assert json.loads(capsys.readouterr().out)["top"] == [["the", 3]]


def test_cli_stdin(monkeypatch, capsys):
    monkeypatch.setattr("sys.stdin", io.StringIO("hello hello world\n"))
    assert main(["-", "--json"]) == 0
    assert json.loads(capsys.readouterr().out)["words"] == 3


def test_cli_missing_file(tmp_path, capsys):
    assert main([str(tmp_path / "nope.txt")]) == 1
    captured = capsys.readouterr()
    assert captured.out == ""
    assert "not found" in captured.err
