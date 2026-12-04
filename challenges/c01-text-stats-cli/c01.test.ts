import { mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { Readable, Writable } from "node:stream";
import { expect, test } from "vitest";

import { main, stats, tokenize } from "./c01.ts";

const SAMPLE = "The cat sat.\nThe cat ran away!\nThe end";

test("tokenize", () => {
  expect(tokenize("Don't stop—it's 2 AM!")).toEqual(["don't", "stop", "it's", "2", "am"]);
  expect(tokenize("'quoted' words''")).toEqual(["quoted", "words"]);
  expect(tokenize("")).toEqual([]);
});

test("stats", () => {
  expect(stats(SAMPLE, 2)).toEqual({
    lines: 3,
    words: 9,
    unique: 6,
    avgWordLength: 3.11,
    top: [
      ["the", 3],
      ["cat", 2],
    ],
  });
});

test("stats of empty text", () => {
  expect(stats("")).toEqual({ lines: 0, words: 0, unique: 0, avgWordLength: 0, top: [] });
});

test("ties are alphabetical", () => {
  expect(stats("b a b a c", 2).top).toEqual([
    ["a", 2],
    ["b", 2],
  ]);
});

test("CLI text report", async () => {
  const path = writeSample();
  const result = await runMain([path, "--top", "2"]);
  expect(result.code).toBe(0);
  expect(result.out).toBe("lines: 3\nwords: 9\nunique: 6\navg_word_length: 3.11\ntop:\n  the: 3\n  cat: 2\n");
});

test("CLI JSON", async () => {
  const result = await runMain([writeSample(), "--json", "--top", "1"]);
  expect(result.code).toBe(0);
  expect(JSON.parse(result.out).top).toEqual([["the", 3]]);
});

test("CLI reads stdin for -", async () => {
  const result = await runMain(["-", "--json"], "hello hello world\n");
  expect(result.code).toBe(0);
  expect(JSON.parse(result.out).words).toBe(3);
});

test("CLI missing file", async () => {
  const result = await runMain([join(tempDir(), "nope.txt")]);
  expect(result.code).toBe(1);
  expect(result.out).toBe("");
  expect(result.err).toContain("not found");
});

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

function writeSample(): string {
  const path = join(tempDir(), "sample.txt");
  writeFileSync(path, SAMPLE, "utf8");
  return path;
}
