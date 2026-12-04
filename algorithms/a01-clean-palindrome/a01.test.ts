import { expect, test } from "vitest";

import { isPalindrome } from "./a01.ts";

test.each([
  ["A man, a plan, a canal: Panama", true],
  ["race a car", false],
  ["", true],
  [".,!", true],
  ["No 'x' in Nixon", true],
  ["0P", false],
])("isPalindrome(%j) is %s", (s, expected) => {
  expect(isPalindrome(s)).toBe(expected);
});
