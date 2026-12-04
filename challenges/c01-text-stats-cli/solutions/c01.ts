/** C1 — Text stats CLI: reference solution. */

import { readFile } from "node:fs/promises";
import type { Readable, Writable } from "node:stream";
import { text as readAll } from "node:stream/consumers";
import { parseArgs } from "node:util";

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

// The line boundaries Python's str.splitlines() uses.
const LINE_BREAK = /\r\n|[\n\v\f\r\x1c-\x1e\x85\u2028\u2029]/;

/** Lowercases the text and returns words made of letters, digits and apostrophes. */
export function tokenize(text: string): string[] {
  return (text.toLowerCase().match(/[a-z0-9']+/g) ?? [])
    .map((word) => word.replace(/^'+|'+$/g, ""))
    .filter((word) => word !== "");
}

/** Returns line, word, uniqueness and top-word statistics for text. */
export function stats(text: string, top = 5): Stats {
  const words = tokenize(text);
  const counts = new Map<string, number>();
  for (const word of words) {
    counts.set(word, (counts.get(word) ?? 0) + 1);
  }
  const letters = words.reduce((sum, word) => sum + word.length, 0);
  // Words are ASCII, so < orders them like Python's sort; localeCompare would not.
  const ranked = [...counts].sort(([a, x], [b, y]) => y - x || (a < b ? -1 : a > b ? 1 : 0));
  return {
    lines: countLines(text),
    words: words.length,
    unique: counts.size,
    avgWordLength: words.length ? Number((letters / words.length).toFixed(2)) : 0,
    top: ranked.slice(0, top),
  };
}

/** Runs the CLI and resolves to its exit code. */
export async function main(argv: string[] = process.argv.slice(2), streams: Streams = process): Promise<number> {
  let path: string;
  let top: number;
  let json: boolean;
  try {
    ({ path, top, json } = parseCommandLine(argv));
  } catch (error) {
    streams.stderr.write(`error: ${(error as Error).message}\n`);
    return 2;
  }

  let text: string;
  if (path === "-") {
    text = await readAll(streams.stdin);
  } else {
    try {
      text = await readFile(path, "utf8");
    } catch (error) {
      if ((error as NodeJS.ErrnoException).code !== "ENOENT") {
        throw error;
      }
      streams.stderr.write(`error: ${path} not found\n`);
      return 1;
    }
  }

  const result = stats(text, top);
  if (json) {
    // The JSON keeps the report's key names.
    const { lines, words, unique, avgWordLength, top: ranked } = result;
    const document = { lines, words, unique, avg_word_length: avgWordLength, top: ranked };
    streams.stdout.write(JSON.stringify(document) + "\n");
    return 0;
  }

  // Python prints a whole float with one decimal, so the average 2 is "2.0".
  const average = Number.isInteger(result.avgWordLength) ? result.avgWordLength.toFixed(1) : `${result.avgWordLength}`;
  const report = [
    `lines: ${result.lines}`,
    `words: ${result.words}`,
    `unique: ${result.unique}`,
    `avg_word_length: ${average}`,
    "top:",
    ...result.top.map(([word, count]) => `  ${word}: ${count}`),
  ];
  streams.stdout.write(report.join("\n") + "\n");
  return 0;
}

function parseCommandLine(argv: string[]): { path: string; top: number; json: boolean } {
  const { values, positionals } = parseArgs({
    args: argv,
    allowPositionals: true,
    options: { top: { type: "string", default: "5" }, json: { type: "boolean", default: false } },
  });
  if (positionals.length !== 1) {
    throw new Error("expected exactly one PATH (use - for stdin)");
  }
  if (!/^-?[0-9]+$/.test(values.top)) {
    throw new Error(`--top: invalid int value: '${values.top}'`);
  }
  return { path: positionals[0], top: Number(values.top), json: values.json };
}

/** Counts lines the way Python's str.splitlines() does: a trailing line break doesn't start another line. */
function countLines(text: string): number {
  if (text === "") {
    return 0;
  }
  const parts = text.split(LINE_BREAK);
  return parts.at(-1) === "" ? parts.length - 1 : parts.length;
}

if (import.meta.main) {
  process.exitCode = await main();
}
