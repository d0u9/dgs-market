import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import { localeFor } from "../text/locale";
import type { Picture } from "./drawing";
import { HoverBox } from "./Readout";

const days = ["2026-01-02", "2026-01-05"];
const picture = {
  spec: { times: days },
  title: (i: number) => days[i],
  readings: (i: number) => [{ label: "C", value: `${i}00` }],
} as unknown as Picture;

test("the box has the values of its own bar, and marks only an unfinished one", () => {
  const box = (index: number) =>
    renderToStaticMarkup(
      <HoverBox
        picture={picture}
        unfinished
        phone={false}
        at={{ index, x: 0, y: 0 }}
        locale={localeFor("en")}
      />,
    );
  expect(box(0)).toContain("2026-01-02");
  expect(box(0)).toContain("000");
  expect(box(0)).not.toContain("unfinished");
  expect(box(1)).toContain("100");
  expect(box(1)).toContain("unfinished");
});
