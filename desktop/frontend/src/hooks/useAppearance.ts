import { useEffect } from "react";
import {
  APPEARANCE_DEFAULTS, APPEARANCE_KEYS, DENSITIES, TEXT_SIZES, THEMES, applyDensity, applyTextSize, applyTheme, watchSystemTheme,
  type Density, type TextSize, type Theme,
} from "../lib/appearance";
import { useStoredChoice } from "./useStoredChoice";

/** Las preferencias de Ajustes: elegir una la guarda y la aplica al momento (sin recargar). */
export function useAppearance() {
  const [theme, saveTheme] = useStoredChoice<Theme>(APPEARANCE_KEYS.theme, THEMES, APPEARANCE_DEFAULTS.theme);
  const [text, saveText] = useStoredChoice<TextSize>(APPEARANCE_KEYS.text, TEXT_SIZES, APPEARANCE_DEFAULTS.text);
  const [density, saveDensity] = useStoredChoice<Density>(APPEARANCE_KEYS.density, DENSITIES, APPEARANCE_DEFAULTS.density);
  return {
    theme, text, density,
    setTheme: (v: Theme) => { saveTheme(v); applyTheme(v); },
    setText: (v: TextSize) => { saveText(v); applyTextSize(v); },
    setDensity: (v: Density) => { saveDensity(v); applyDensity(v); },
  };
}

/** Mientras la app está abierta, «Sistema» sigue el modo claro u oscuro del equipo; deja de mirar al desmontarse. */
export function useFollowSystemTheme() {
  useEffect(() => watchSystemTheme(), []);
}
