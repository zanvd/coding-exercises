import { expect, test } from "vitest";

import { KVStore, NoTransaction, run } from "./c04.ts";

const TIME_LIMIT = 0.5;

test("basic operations", () => {
  const db = new KVStore();
  expect(db.get("a")).toBeUndefined();
  db.set("a", "10");
  db.set("b", "10");
  expect(db.get("a")).toBe("10");
  expect(db.count("10")).toBe(2);
  expect(db.delete("a")).toBe(true);
  expect(db.delete("a")).toBe(false);
  expect(db.count("10")).toBe(1);
  db.set("b", "20");
  expect(db.count("10")).toBe(0);
  expect(db.count("20")).toBe(1);
});

test("rollback restores sets and deletes", () => {
  const db = new KVStore();
  db.set("a", "1");
  db.begin();
  db.set("a", "2");
  db.set("new", "x");
  db.delete("a");
  db.rollback();
  expect(db.get("a")).toBe("1");
  expect(db.get("new")).toBeUndefined();
  expect(db.count("1")).toBe(1);
  expect(db.count("x")).toBe(0);
});

test("nested transactions", () => {
  const db = new KVStore();
  db.set("a", "1");
  db.begin();
  db.set("a", "2");
  db.begin();
  db.set("a", "3");
  db.rollback(); // undoes only the inner transaction
  expect(db.get("a")).toBe("2");
  db.rollback();
  expect(db.get("a")).toBe("1");
});

test("commit applies all open transactions", () => {
  const db = new KVStore();
  db.begin();
  db.set("a", "1");
  db.begin();
  db.set("b", "2");
  db.commit();
  expect(db.get("a")).toBe("1");
  expect(db.get("b")).toBe("2");
  expect(() => db.rollback()).toThrow(NoTransaction); // nothing left open
  expect(() => db.commit()).toThrow(NoTransaction);
});

test("script runner", () => {
  const script = `
    SET a 10
    GET a
    GET b
    COUNT 10
    BEGIN
    set a 20
    GET a
    COUNT 10
    ROLLBACK
    GET a
    ROLLBACK
    FLY away
    GET
    `;
  expect(run(script)).toEqual([
    "10",
    "NULL",
    "1",
    "20",
    "0",
    "10",
    "NO TRANSACTION",
    "ERROR unknown command FLY",
    "ERROR wrong number of arguments for GET",
  ]);
});

test("count is fast", () => {
  const db = new KVStore();
  for (let i = 0; i < 100_000; i++) {
    db.set(`k${i}`, String(i % 10));
  }
  const started = performance.now();
  for (let i = 0; i < 1_000; i++) {
    expect(db.count("3")).toBe(10_000);
  }
  const elapsed = (performance.now() - started) / 1000;
  expect(elapsed, `took ${elapsed.toFixed(3)}s - count() should not scan every key`).toBeLessThan(TIME_LIMIT);
});

test("rollback cost scales with changes, not store size", () => {
  const db = new KVStore();
  for (let i = 0; i < 200_000; i++) {
    db.set(`k${i}`, "v");
  }
  const started = performance.now();
  for (let i = 0; i < 500; i++) {
    db.begin();
    db.set("k1", "changed");
    db.rollback();
  }
  const elapsed = (performance.now() - started) / 1000;
  expect(elapsed, `took ${elapsed.toFixed(3)}s - begin()/rollback() should not copy the whole store`).toBeLessThan(
    TIME_LIMIT,
  );
  expect(db.get("k1")).toBe("v");
});
