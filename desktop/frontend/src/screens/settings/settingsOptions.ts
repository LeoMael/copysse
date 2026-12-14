import { ALargeSmall, AlignJustify, Monitor, Moon, MousePointerClick, RefreshCw, Rows3, Sun, Type, ZoomIn, type LucideIcon } from "lucide-react";
import type { Density, TextSize, Theme } from "../../lib/appearance";
import type { LiveUsageMode } from "../../lib/liveUsage";

export interface SettingOption<T extends string> {
  value: T;
  label: string;
  description: string;
  icon: LucideIcon;
}

export const THEME_OPTIONS: SettingOption<Theme>[] = [
  { value: "system", label: "Sistema", description: "Claro u oscuro, como tu equipo.", icon: Monitor },
  { value: "light", label: "Claro", description: "Fondo claro siempre.", icon: Sun },
  { value: "dark", label: "Oscuro", description: "Fondo oscuro siempre, para poca luz.", icon: Moon },
];

export const TEXT_OPTIONS: SettingOption<TextSize>[] = [
  { value: "normal", label: "Normal", description: "El tamaño de siempre.", icon: Type },
  { value: "large", label: "Grande", description: "Todo algo mayor.", icon: ALargeSmall },
  { value: "larger", label: "Más grande", description: "Para leer con comodidad de lejos.", icon: ZoomIn },
];

export const DENSITY_OPTIONS: SettingOption<Density>[] = [
  { value: "comfortable", label: "Cómoda", description: "Más aire entre filas y apartados.", icon: Rows3 },
  { value: "compact", label: "Compacta", description: "Menos espacio: cabe más en la pantalla.", icon: AlignJustify },
];

export const LIVE_USAGE_OPTIONS: SettingOption<LiveUsageMode>[] = [
  { value: "manual", label: "Al pulsar", description: "Solo cuando pulses «Consultar ahora» en su cuenta.", icon: MousePointerClick },
  { value: "auto", label: "Automático", description: "Al abrir Inicio o Cuentas, y como mucho cada 5 minutos.", icon: RefreshCw },
];

/** Dónde está el código de copysse (Acerca de). Se copia, no se abre: copysse nunca abre el navegador solo. */
export const REPO_URL = "https://github.com/LeoMael/copysse";
