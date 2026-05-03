import { describe, expect, test } from "bun:test";
import { TwoSum } from "./TwoSum";

describe("Test for TwoSum.ts", () => {
  test("twoSum is correct", () => {
    const array = [9, 2, 5, 6];
    const result = TwoSum.twoSum(array, 7);

    expect(result).not.toBeNull();

    expect(result![0]).toBe(2);
    expect(result![1]).toBe(1);
    expect(TwoSum.twoSum(array, 50)).toBeNull();
  });
});
