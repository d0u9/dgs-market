import { expect, test } from "vitest";
import { en } from "../text/en";
import { Boundary } from "./Boundary";

test("a page that failed is replaced by a message", () => {
  const boundary = new Boundary({ text: en, children: "the page" });
  expect(boundary.render()).toBe("the page");
  boundary.state = Boundary.getDerivedStateFromError();
  expect(boundary.render()).toMatchObject({ props: { role: "alert", children: en.broken } });
});
