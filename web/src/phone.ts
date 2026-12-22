import { useSyncExternalStore } from "react";

// A phone is a screen at most 480px wide, narrower than a desktop browser
// window normally gets, so a preview without touch counts too. Up to 599px only a
// touch screen is one: a narrow window on a computer keeps the desktop layout.
// A phone held sideways is a touch screen at most 480px high.
const query =
  "(max-width: 480px), (max-width: 599px) and (pointer: coarse), (max-height: 480px) and (pointer: coarse)";

const subscribe = (listener: () => void) => {
  const media = matchMedia(query);
  media.addEventListener("change", listener);
  return () => media.removeEventListener("change", listener);
};

// usePhone is the one place that decides between the phone and the desktop
// layout. App marks main with the class phone, which scopes phone.css.
export function usePhone(): boolean {
  return useSyncExternalStore(subscribe, () => matchMedia(query).matches);
}
