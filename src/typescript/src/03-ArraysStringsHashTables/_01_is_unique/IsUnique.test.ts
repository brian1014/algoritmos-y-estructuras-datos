import { describe, expect, test } from "bun:test";
import { IsUnique } from "./IsUnique";

describe("isUnique Testing", () => {
  test("should return true if is unique", () => {
    expect(IsUnique.isUnique("abcde")).toBeTruthy();
    expect(IsUnique.isUnique("aAbBcCdDeE")).toBeTruthy();
    expect(IsUnique.isUnique("abcded")).toBeFalsy();
  });
});
