import { expect, test } from "vitest";
import { isoDate } from "./time";

test("a date is that of the zone", () => {
  const ms = Date.parse("2030-01-04T01:00:00Z");
  expect(isoDate(ms, "America/New_York")).toBe("2030-01-03");
  expect(isoDate(ms, "Asia/Tokyo")).toBe("2030-01-04");
});
