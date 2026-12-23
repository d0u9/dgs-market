import type { Health } from "../health";
import type { Locale } from "../text/locale";

// HealthLine says what is wrong with the page's data; empty when nothing is.
export function HealthLine({ health, locale }: { health: Health; locale: Locale }) {
  const wrong = health !== "good" && health !== "loading";
  return (
    <p role="status" className={wrong ? "health alarm" : "health"}>
      {locale.text.health[health]}
    </p>
  );
}
