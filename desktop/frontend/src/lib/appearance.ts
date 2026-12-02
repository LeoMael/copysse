// Cómo se ve la app en este equipo (Ajustes): tema, tamaño del texto y densidad. Son preferencias de la interfaz con
// valores de una lista cerrada (se guardan con useStoredChoice), nunca datos de cuentas. Se aplican como atributos de
// <html> que lee globals.css. El script de index.html hace lo mismo antes del primer pintado: mismas claves y valores.
import { readChoice } from "../hooks/useStoredChoice";

export const THEMES = ["system", "light", "dark"] as const;
export const TEXT_SIZES = ["normal", "large", "larger"] as const;
export const DENSITIES = ["comfortable", "compact"] as const;

export type Theme = (typeof THEMES)[number];
export type TextSize = (typeof TEXT_SIZES)[number];
export type Density = (typeof DENSITIES)[number];

export const APPEARANCE_KEYS = { theme: "copysse.theme", text: "copysse.textSize", density: "copysse.density" } as const;
export const APPEARANCE_DEFAULTS = { theme: "system", text: "normal", density: "comfortable" } as const satisfies {
  theme: Theme; text: TextSize; density: Density;
};

const DARK_QUERY = "(prefers-color-scheme: dark)";

/** La consulta del modo del sistema; null donde no existe (jsdom). */
function darkQuery(): MediaQueryList | null {
  return typeof window.matchMedia === "function" ? window.matchMedia(DARK_QUERY) : null;
}

/** El tema que se pinta: «Sistema» sigue al equipo. */
export function resolveTheme(theme: Theme, systemDark: boolean): "light" | "dark" {
  if (theme === "system") return systemDark ? "dark" : "light";
  return theme;
}

export function applyTheme(theme: Theme) {
  document.documentElement.dataset.theme = resolveTheme(theme, darkQuery()?.matches ?? false);
}

export function applyTextSize(size: TextSize) {
  document.documentElement.dataset.text = size;
}

export function applyDensity(density: Density) {
  document.documentElement.dataset.density = density;
}

/** El tema guardado (o «Sistema»). */
export function storedTheme(): Theme {
  return readChoice(APPEARANCE_KEYS.theme, THEMES, APPEARANCE_DEFAULTS.theme);
}

/**
 * Con «Sistema», si el equipo pasa de claro a oscuro (o al revés) con la app abierta, la app lo sigue al momento.
 * Devuelve cómo dejar de mirar.
 */
export function watchSystemTheme(): () => void {
  const query = darkQuery();
  if (!query) return () => {};
  const onChange = () => applyTheme(storedTheme());
  query.addEventListener("change", onChange);
  return () => query.removeEventListener("change", onChange);
}
