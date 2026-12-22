import { useEffect, useState } from "react";

// useFullscreen is whether the chart fills the screen, and its switch. The
// browser's own bars go too where it lets them: an iPhone does not.
export function useFullscreen(): [boolean, () => void] {
  const [full, setFull] = useState(false);
  useEffect(() => {
    if (!full) return;
    // Refused or missing, the chart still fills the browser's window.
    document.documentElement.requestFullscreen?.().catch(() => {});
    const left = () => document.fullscreenElement ?? setFull(false);
    document.addEventListener("fullscreenchange", left);
    return () => {
      document.removeEventListener("fullscreenchange", left);
      if (document.fullscreenElement) void document.exitFullscreen();
    };
  }, [full]);
  return [full, () => setFull((f) => !f)];
}
