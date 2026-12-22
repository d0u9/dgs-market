import { expect, test } from "vitest";
import { rangeStart } from "./range";

test("a range counts back from the last bar", () => {
  expect(rangeStart("2030-05-15", "1W")).toBe("2030-05-08");
  expect(rangeStart("2030-05-15", "6M")).toBe("2029-11-15");
  expect(rangeStart("2030-03-31", "1M")).toBe("2030-02-28");
  expect(rangeStart("2028-02-29", "1Y")).toBe("2027-02-28");
  expect(rangeStart("2030-01-03", "1W")).toBe("2029-12-27");
  expect(rangeStart("2030-05-15", "YTD")).toBe("2030-01-01");
  expect(rangeStart("2030-05-15", "All")).toBeNull();
});
