import { expect, test } from "vitest";
import { clockIn, dayIn, isoDate, moment } from "./time";

test("a date is that of the zone", () => {
  const ms = Date.parse("2030-01-04T01:00:00Z");
  expect(isoDate(ms, "America/New_York")).toBe("2030-01-03");
  expect(isoDate(ms, "Asia/Tokyo")).toBe("2030-01-04");
});

test("a time of day and a day are those of the zone", () => {
  const iso = "2030-01-04T05:05:00Z";
  expect(clockIn("America/New_York", "en")(Date.parse(iso))).toBe("00:05");
  expect(dayIn("America/Los_Angeles", "en")(Date.parse(iso))).toBe("Jan 3");
  expect(moment(iso, "America/New_York", "zh-CN")).toBe("2030-01-04 00:05");
});
