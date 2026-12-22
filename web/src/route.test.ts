import { expect, test } from "vitest";
import { instrumentHref, listHref, parseRoute } from "./route";

test("a link opens what it names", () => {
  expect(parseRoute(listHref)).toEqual({ page: "list" });
  expect(parseRoute(instrumentHref("aaa-bbb"))).toEqual({
    page: "instrument",
    id: "aaa-bbb",
    view: null,
  });
  expect(parseRoute(instrumentHref("aaa", "elder"))).toMatchObject({ id: "aaa", view: "elder" });
});

test("anything else is the list", () => {
  for (const hash of ["", "#", "#/", "#/aaa/", "#/aaa/b/c", "#aaa"])
    expect(parseRoute(hash)).toEqual({ page: "list" });
});
