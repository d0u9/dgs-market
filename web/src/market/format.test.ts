import { expect, test } from "vitest";
import { formatChange, formatPrice, formatVolume, priceStep } from "./format";

test("prices keep five digits, and none after the point from 1000 up", () => {
  expect([7066.4, 77.73, 4.883, null].map((v) => formatPrice(v, "en"))).toEqual([
    "7,066",
    "77.730",
    "4.8830",
    "–",
  ]);
});

test("changes carry their sign", () => {
  expect(formatChange(1.234, false, "en")).toBe("+1.23%");
  expect(formatChange(-20, false, "en")).toBe("-20.0%");
  expect(formatChange(null, true, "en")).toBe("–");
});

test("volumes are short, and a step is the last digit shown", () => {
  expect(formatVolume(39_600_000, "en")).toBe("39.6M");
  expect(priceStep([1200])).toBe(1);
  expect(priceStep([77.73, null])).toBeCloseTo(0.001, 9);
});
