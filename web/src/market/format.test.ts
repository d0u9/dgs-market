import { expect, test } from "vitest";
import { formatPrice } from "./format";

test("prices keep five digits, and none after the point from 1000 up", () => {
  expect([7066.4, 77.73, 4.883, null].map((v) => formatPrice(v, "en"))).toEqual([
    "7,066",
    "77.730",
    "4.8830",
    "–",
  ]);
});
