import { useEffect, useState } from "react";

const step = 15_000; // ms; how late a page may show that a market opened

// useNow is the page's clock, for what changes without new data.
export function useNow(): number {
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), step);
    return () => clearInterval(timer);
  }, []);
  return now;
}
