import { expect, test } from "vitest";

import { isBalanced } from "./a05.ts";

test.each([
  ["([]{})", true],
  ["([)]", false],
  ["((", false],
  ["", true],
  ["}", false],
  ["print(x[0] + {'a': 1}['a'])", true],
])("isBalanced(%j) is %s", (s, expected) => {
  expect(isBalanced(s)).toBe(expected);
});
