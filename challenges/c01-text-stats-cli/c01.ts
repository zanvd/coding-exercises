/**
 * C1 — Text stats CLI.
 *
 * Tokenize text and report word statistics. The module works both when imported by the tests and when run as a
 * script: `node c01.ts notes.txt --top 3`.
 */

import type { Readable, Writable } from "node:stream";

/** What stats() returns. */
export interface Stats {
  lines: number;
  words: number;
  unique: number;
  avgWordLength: number;
  /** [word, count] pairs, highest count first, ties in alphabetical order. */
  top: [string, number][];
}

/** The streams main() reads and writes. `process` has all three. */
export interface Streams {
  stdin: Readable;
  stdout: Writable;
  stderr: Writable;
}

/** Lowercases the text and returns words made of letters, digits and apostrophes. */
export function tokenize(text: string): string[] {
  throw new Error("implement tokenize");
}

/** Returns line, word, uniqueness and top-word statistics for text. */
export function stats(text: string, top = 5): Stats {
  throw new Error("implement stats");
}

/** Runs the CLI and resolves to its exit code. */
export async function main(argv: string[] = process.argv.slice(2), streams: Streams = process): Promise<number> {
  throw new Error("implement main");
}

if (import.meta.main) {
  process.exitCode = await main();
}
