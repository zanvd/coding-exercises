import { expect, test } from "vitest";

import { shortestPath } from "./a13.ts";

const GRAPH = new Map([
  ["A", new Map([["B", 4], ["C", 2]])],
  ["B", new Map([["D", 5]])],
  ["C", new Map([["B", 1], ["D", 8], ["E", 10]])],
  ["D", new Map([["E", 2], ["F", 6]])],
  ["E", new Map([["F", 2]])],
  ["F", new Map([["H", 3]])],
  ["G", new Map([["A", 1]])],
]);

test.each([
  ["A", "F", [12, ["A", "C", "B", "D", "E", "F"]]],
  ["C", "E", [8, ["C", "B", "D", "E"]]],
  ["A", "H", [15, ["A", "C", "B", "D", "E", "F", "H"]]],
  ["A", "A", [0, ["A"]]],
  ["A", "G", [Infinity, []]],
])("shortestPath(GRAPH, %j, %j) is %j", (start, goal, expected) => {
  expect(shortestPath(GRAPH, start, goal)).toEqual(expected);
});
