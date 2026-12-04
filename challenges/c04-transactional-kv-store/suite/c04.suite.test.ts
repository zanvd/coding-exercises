import { expect, test } from "vitest";

import { KVStore, NoTransaction, run } from "./c04.ts";

const TIME_LIMIT = 0.5;

/** Snapshots of a plain Map: slow but obviously right. */
class Model {
  data = new Map<string, string>();
  saved: Map<string, string>[] = [];

  set(key: string, value: string): void {
    this.data.set(key, value);
  }

  get(key: string): string | undefined {
    return this.data.get(key);
  }

  delete(key: string): boolean {
    return this.data.delete(key);
  }

  count(value: string): number {
    return [...this.data.values()].filter((v) => v === value).length;
  }

  begin(): void {
    this.saved.push(new Map(this.data));
  }

  rollback(): void {
    const saved = this.saved.pop();
    if (saved === undefined) {
      throw new NoTransaction();
    }
    this.data = saved;
  }

  commit(): void {
    if (this.saved.length === 0) {
      throw new NoTransaction();
    }
    this.saved = [];
  }
}

test("NoTransaction is an Error", () => {
  const error = new NoTransaction("none open");
  expect(error).toBeInstanceOf(Error);
  expect(error.name).toBe("NoTransaction");
  expect(error.message).toBe("none open");
});

test("setting the same value does not double count", () => {
  const db = new KVStore();
  db.set("a", "1");
  db.set("a", "1");
  expect(db.count("1")).toBe(1);
});

test("count of an unknown value and after a delete", () => {
  const db = new KVStore();
  expect(db.count("never")).toBe(0);
  db.set("a", "x");
  db.delete("a");
  db.delete("a");
  expect(db.count("x")).toBe(0);
});

test("the empty string is a value", () => {
  const db = new KVStore();
  db.set("a", "");
  expect(db.get("a")).toBe("");
  expect(db.count("")).toBe(1);
  expect(db.delete("a")).toBe(true);
});

test("instances are independent", () => {
  const first = new KVStore();
  const second = new KVStore();
  first.set("a", "1");
  first.begin();
  expect(second.get("a")).toBeUndefined();
  expect(() => second.rollback()).toThrow(NoTransaction);
});

test("rollback after many changes to one key", () => {
  const db = new KVStore();
  db.set("a", "1");
  db.begin();
  for (const value of ["2", "3", "4"]) {
    db.set("a", value);
  }
  db.delete("a");
  db.set("a", "5");
  db.rollback();
  expect(db.get("a")).toBe("1");
  expect(["1", "2", "3", "4", "5"].map((v) => db.count(v))).toEqual([1, 0, 0, 0, 0]);
});

test("inner delete of an outer creation", () => {
  const db = new KVStore();
  db.begin();
  db.set("new", "v");
  db.begin();
  expect(db.delete("new")).toBe(true);
  expect(db.count("v")).toBe(0);
  db.rollback();
  expect(db.get("new")).toBe("v");
  expect(db.count("v")).toBe(1);
  db.rollback();
  expect(db.get("new")).toBeUndefined();
  expect(db.count("v")).toBe(0);
});

test("delete of a missing key inside a transaction", () => {
  const db = new KVStore();
  db.begin();
  expect(db.delete("ghost")).toBe(false);
  db.rollback();
  expect(db.get("ghost")).toBeUndefined();
  expect(db.count("ghost")).toBe(0);
});

test("rolling back an empty transaction changes nothing", () => {
  const db = new KVStore();
  db.set("a", "1");
  db.begin();
  db.rollback();
  expect(db.get("a")).toBe("1");
  expect(db.count("1")).toBe(1);
});

test("inner rollback then outer commit", () => {
  const db = new KVStore();
  db.begin();
  db.set("outer", "1");
  db.begin();
  db.set("inner", "2");
  db.rollback();
  db.commit();
  expect(db.get("outer")).toBe("1");
  expect(db.get("inner")).toBeUndefined();
});

test("rollback after a commit only undoes the new transaction", () => {
  const db = new KVStore();
  db.begin();
  db.set("a", "1");
  db.commit();
  db.begin();
  db.set("a", "2");
  db.set("b", "3");
  db.rollback();
  expect(db.get("a")).toBe("1");
  expect(db.get("b")).toBeUndefined();
  expect(db.count("1")).toBe(1);
  expect(db.count("2")).toBe(0);
});

test("random operations match the model", () => {
  const rng = mulberry32(4);
  const ops = ["set", "set", "get", "delete", "count", "begin", "rollback", "commit"] as const;
  for (let round = 0; round < 50; round++) {
    const db = new KVStore();
    const model = new Model();
    for (let step = 0; step < 300; step++) {
      const op = choice(rng, ops);
      const key = choice(rng, ["a", "b", "c", "d"]);
      const value = choice(rng, ["x", "y", "z"]);
      const where = `round ${round}, step ${step}`;
      if (op === "set") {
        db.set(key, value);
        model.set(key, value);
      } else if (op === "get") {
        expect(db.get(key), where).toBe(model.get(key));
      } else if (op === "delete") {
        expect(db.delete(key), where).toBe(model.delete(key));
      } else if (op === "count") {
        expect(db.count(value), where).toBe(model.count(value));
      } else if (op === "begin") {
        db.begin();
        model.begin();
      } else {
        const expectedError = model.saved.length === 0;
        if (expectedError) {
          expect(() => db[op](), where).toThrow(NoTransaction);
        } else {
          db[op]();
          model[op]();
        }
      }
      for (const v of ["x", "y", "z"]) {
        expect(db.count(v), where).toBe(model.count(v));
      }
    }
  }
});

test("run uses a fresh store each time", () => {
  expect(run("SET a 1\nBEGIN")).toEqual([]);
  expect(run("GET a\nROLLBACK")).toEqual(["NULL", "NO TRANSACTION"]);
});

test.each([
  ["", []],
  ["\n   \n\t\n", []],
  // Command names ignore case; keys and values don't.
  ["set a Hello\nGet a\nGET A", ["Hello", "NULL"]],
  ["SET k V\ncount V\ncount v", ["1", "0"]],
  // Unknown commands keep the name as typed.
  ["fly away", ["ERROR unknown command fly"]],
  ["Fly", ["ERROR unknown command Fly"]],
  // Argument errors use the upper-case name.
  ["set a", ["ERROR wrong number of arguments for SET"]],
  ["SET a b c", ["ERROR wrong number of arguments for SET"]],
  ["begin now", ["ERROR wrong number of arguments for BEGIN"]],
  ["COUNT", ["ERROR wrong number of arguments for COUNT"]],
  ["delete a b", ["ERROR wrong number of arguments for DELETE"]],
  ["ROLLBACK 1", ["ERROR wrong number of arguments for ROLLBACK"]],
  // Commands without output.
  ["DELETE missing\nBEGIN\nSET a 1\nCOMMIT", []],
  ["COMMIT\ncommit", ["NO TRANSACTION", "NO TRANSACTION"]],
  // Indentation and extra spaces between words.
  ["   SET   a    1  \n\tGET a", ["1"]],
  // An error line doesn't stop the script.
  ["GET\nSET a 1\nGET a", ["ERROR wrong number of arguments for GET", "1"]],
])("run(%j) is %j", (script, output) => {
  expect(run(script)).toEqual(output);
});

test("commit cost does not depend on store size", () => {
  const db = new KVStore();
  for (let i = 0; i < 200_000; i++) {
    db.set(`k${i}`, "v");
  }
  const started = performance.now();
  for (let i = 0; i < 500; i++) {
    db.begin();
    db.set("k1", String(i));
    db.commit();
  }
  const elapsed = (performance.now() - started) / 1000;
  expect(elapsed, `took ${elapsed.toFixed(3)}s - commit() should not copy the whole store`).toBeLessThan(TIME_LIMIT);
  expect(db.get("k1")).toBe("499");
});

test("count stays fast inside deep transactions", () => {
  const db = new KVStore();
  for (let i = 0; i < 10_000; i++) {
    db.begin();
    db.set(`k${i}`, String(i % 10));
  }
  const started = performance.now();
  for (let i = 0; i < 1_000; i++) {
    expect(db.count("3")).toBe(1_000);
  }
  const elapsed = (performance.now() - started) / 1000;
  expect(elapsed, `took ${elapsed.toFixed(3)}s - count() should not walk the transactions`).toBeLessThan(TIME_LIMIT);
  for (let i = 0; i < 10_000; i++) {
    db.rollback();
  }
  expect(db.count("3")).toBe(0);
});

/** Returns a seeded random number generator, so a failure can be reproduced. */
function mulberry32(seed: number): () => number {
  return () => {
    seed = (seed + 0x6d2b79f5) | 0;
    let t = Math.imul(seed ^ (seed >>> 15), seed | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 2 ** 32;
  };
}

/** Returns a random item of items. */
function choice<T>(rng: () => number, items: readonly T[]): T {
  return items[Math.floor(rng() * items.length)];
}
