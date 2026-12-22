import type { Health } from "../health";
import type { Locale } from "../text/locale";

// HealthLine says what is wrong with the page's data; empty when nothing is.
export function HealthLine({ health, locale }: { health: Health; locale: Locale }) {
  return (
    <p role="status" className={`health ${health}`}>
      {locale.text.health[health]}
    </p>
  );
}
