// Icono y texto de cada acción de una cuenta: los mismos en el botón visible y en el menú «…».
import { ArrowDownToLine, CircleUserRound, Copy, KeyRound, LogIn, ShieldCheck, type LucideIcon } from "lucide-react";
import type { PrimaryKind } from "./accountView";

export interface ActionSpec {
  icon: LucideIcon;
  /** En el botón visible. */
  text: string;
  /** En el menú «…» (más explícito: ahí no hay contexto). */
  menuText: string;
  /** Nombre accesible del botón visible, con la cuenta (hay uno por cuenta). */
  label: (who: string) => string;
}

export const ACTIONS: Record<PrimaryKind, ActionSpec> = {
  recopy: { icon: Copy, text: "Volver a copiar mi sesión", menuText: "Volver a copiar mi sesión", label: (w) => `Volver a copiar mi sesión en ${w}` },
  login: { icon: LogIn, text: "Iniciar sesión", menuText: "Iniciar sesión", label: (w) => `Iniciar sesión en ${w}` },
  receive: { icon: ArrowDownToLine, text: "Traer mi cuenta", menuText: "Traer de un archivo", label: (w) => `Traer ${w} de un archivo` },
  check: { icon: ShieldCheck, text: "Comprobar", menuText: "Comprobar con el servicio", label: (w) => `Comprobar ${w}` },
  use: { icon: CircleUserRound, text: "Usar por defecto", menuText: "Usar por defecto", label: (w) => `Usar ${w} por defecto` },
  send: { icon: KeyRound, text: "Llevar a otro equipo", menuText: "Llevar a otro equipo", label: (w) => `Llevar ${w} a otro equipo` },
};
