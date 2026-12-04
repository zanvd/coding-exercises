import { spawnSync } from "node:child_process";
import { mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { Readable, Writable } from "node:stream";
import { fileURLToPath } from "node:url";
import { expect, test } from "vitest";

import { main, stats, tokenize } from "./c01.ts";

const SAMPLE = "The cat sat.\nThe cat ran away!\nThe end";
const REPORT = "lines: 3\nwords: 9\nunique: 6\navg_word_length: 3.11\ntop:\n  the: 3\n  cat: 2\n";
const SCRIPT = fileURLToPath(new URL("./c01.ts", import.meta.url));

test.each([
  ["Hello WORLD hello", ["hello", "world", "hello"]],
  ["rock'n'roll o'clock", ["rock'n'roll", "o'clock"]],
  ["'''hi'''", ["hi"]],
  ["' '' '''", []],
  // Underscores and hyphens separate words.
  ["snake_case kebab-case", ["snake", "case", "kebab", "case"]],
  ["tabs\tand\nnewlines\r\nhere", ["tabs", "and", "newlines", "here"]],
  ["route66 4x4", ["route66", "4x4"]],
  // Only ASCII letters and digits make up words.
  ["naïve Café", ["na", "ve", "caf"]],
  ["x²", ["x"]],
  ["...!?", []],
])("tokenize(%j) is %j", (text, expected) => {
  expect(tokenize(text)).toEqual(expected);
});

test.each([
  ["one line", 1],
  // A trailing newline doesn't start another line.
  ["a\nb\n", 2],
  ["\n\n", 2],
  ["a\r\nb", 2],
  ["a\rb", 2],
])("%j has %i lines", (text, lines) => {
  expect(stats(text).lines).toBe(lines);
});

test("top defaults to five", () => {
  const text = "a a a a a a b b b b b c c c c d d d e e f g";
  expect(stats(text).top).toEqual([
    ["a", 6],
    ["b", 5],
    ["c", 4],
    ["d", 3],
    ["e", 2],
  ]);
});

test("top longer than the unique words, and zero", () => {
  expect(stats("b a b", 10).top).toEqual([
    ["b", 2],
    ["a", 1],
  ]);
  expect(stats("b a b", 0).top).toEqual([]);
});

test("the average is rounded to two places", () => {
  expect(stats("a bb bb").avgWordLength).toBe(1.67);
  expect(stats("ab cd").avgWordLength).toBe(2);
});

test("words are counted case-insensitively", () => {
  const result = stats("Cat cat CAT dog");
  expect(result.words).toBe(4);
  expect(result.unique).toBe(2);
  expect(result.top[0]).toEqual(["cat", 3]);
});

test("text without words", () => {
  expect(stats("!!! ...\n---")).toEqual({ lines: 2, words: 0, unique: 0, avgWordLength: 0, top: [] });
});

test("CLI JSON is exactly the stats with the report's key names", async () => {
  const result = await runMain([writeFile("sample.txt", SAMPLE), "--json"]);
  expect(result.code).toBe(0);
  const { lines, words, unique, avgWordLength, top } = stats(SAMPLE);
  expect(result.out).toBe(JSON.stringify({ lines, words, unique, avg_word_length: avgWordLength, top }) + "\n");
});

test("CLI options before the path", async () => {
  const result = await runMain(["--top", "1", "--json", writeFile("sample.txt", SAMPLE)]);
  expect(result.code).toBe(0);
  expect(JSON.parse(result.out).top).toEqual([["the", 3]]);
});

test("CLI default top is five", async () => {
  const result = await runMain([writeFile("words.txt", "a b c d e f g"), "--json"]);
  expect(result.code).toBe(0);
  expect(JSON.parse(result.out).top).toHaveLength(5);
});

test("CLI report of an empty file", async () => {
  const result = await runMain([writeFile("empty.txt", "")]);
  expect(result.code).toBe(0);
  expect(result.out).toBe("lines: 0\nwords: 0\nunique: 0\navg_word_length: 0.0\ntop:\n");
});

test("CLI report prints a whole average with one decimal", async () => {
  const result = await runMain([writeFile("even.txt", "ab cd")]);
  expect(result.out).toContain("avg_word_length: 2.0\n");
});

test("CLI plain report from stdin", async () => {
  const result = await runMain(["-", "--top", "2"], SAMPLE);
  expect(result.code).toBe(0);
  expect(result.out).toBe(REPORT);
});

test("CLI missing file message", async () => {
  const missing = join(tempDir(), "nope.txt");
  const result = await runMain([missing]);
  expect(result.code).toBe(1);
  expect(result.out).toBe("");
  expect(result.err).toBe(`error: ${missing} not found\n`);
});

test("CLI reads process.argv when argv is left out", async () => {
  const saved = process.argv;
  process.argv = [process.execPath, SCRIPT, writeFile("sample.txt", SAMPLE), "--top", "2"];
  try {
    const stdout = collector();
    const code = await main(undefined, { stdin: Readable.from([""]), stdout: stdout.stream, stderr: collector().stream });
    expect(code).toBe(0);
    expect(stdout.text()).toBe(REPORT);
  } finally {
    process.argv = saved;
  }
});

test("runs as a script", () => {
  const result = runScript([writeFile("sample.txt", SAMPLE), "--top", "2"]);
  expect(result.status).toBe(0);
  expect(result.stdout).toBe(REPORT);
});

test("script reads stdin", () => {
  const result = runScript(["-", "--json"], "hello hello world\n");
  expect(result.status).toBe(0);
  expect(JSON.parse(result.stdout).unique).toBe(2);
});

test("script exit status for a missing file", () => {
  const missing = join(tempDir(), "nope.txt");
  const result = runScript([missing]);
  expect(result.status).toBe(1);
  expect(result.stdout).toBe("");
  expect(result.stderr).toBe(`error: ${missing} not found\n`);
});

/** Runs c01.ts with node and returns its exit status and output. */
function runScript(args: string[], stdin = "") {
  return spawnSync(process.execPath, [SCRIPT, ...args], { input: stdin, encoding: "utf8", timeout: 30_000 });
}

/** Runs main with stdin as input and returns its exit code and what it wrote. */
async function runMain(argv: string[], stdin = ""): Promise<{ code: number; out: string; err: string }> {
  const stdout = collector();
  const stderr = collector();
  const code = await main(argv, { stdin: Readable.from([stdin]), stdout: stdout.stream, stderr: stderr.stream });
  return { code, out: stdout.text(), err: stderr.text() };
}

/** Returns a writable stream and a function that returns everything written to it. */
function collector(): { stream: Writable; text: () => string } {
  let written = "";
  const stream = new Writable({
    write(chunk, _encoding, done) {
      written += chunk.toString();
      done();
    },
  });
  return { stream, text: () => written };
}

function tempDir(): string {
  return mkdtempSync(join(tmpdir(), "c01-"));
}

function writeFile(name: string, text: string): string {
  const path = join(tempDir(), name);
  writeFileSync(path, text, "utf8");
  return path;
}
