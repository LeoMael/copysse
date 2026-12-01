// Llevar varias cosas a la vez: cada flujo (conversaciones, skills, cuenta) dice qué lleva y cómo se empieza, y Llevar
// las ejecuta una tras otra. Con una sola cosa marcada no hay grupo y cada flujo lo hace todo él.
import { createContext, useContext, useEffect } from "react";
import type { Bridge } from "../../bridge/api";
import type { What } from "../types";
import { FIRST_STEP } from "./types";

/** Arranca la operación de una cosa. */
export type StartOp = (bridge: Bridge) => Promise<string>;

/** Lo que se sabe de una cosa mientras se elige. Sin secretos. */
export interface PartInfo {
  /** Lo elegido, en pocas palabras («2 conversaciones · 15 MB»); null = nada aún. */
  summary: string | null;
  /** Qué le falta para poder llevarse, en una frase ("" = lista). */
  missing: string;
  /** Cuántos apartados numerados pinta. */
  steps: number;
  /** Con un archivo, dónde quedará ("" si no). */
  out: string;
}

export interface SendPart extends PartInfo {
  /** Lo que hay que arrancar, leído en su turno (aquí se sacan los secretos de sus campos); null = no se puede. */
  start: () => StartOp | null;
}

export interface SendGroup {
  /** El número del primer apartado de cada cosa. */
  from: Partial<Record<What, number>>;
  report: (what: What, info: PartInfo | null) => void;
  setStart: (what: What, start: () => StartOp | null) => void;
}

/** null = va sola. */
export const SendGroupContext = createContext<SendGroup | null>(null);

/**
 * Un flujo de Llevar dice qué llevaría. `grouped`: va con otras cosas, así que no pinta su barra de acciones, su panel
 * lateral ni su diálogo (los pone Llevar), solo sus apartados desde el número `from`.
 */
export function useSendPart(what: What, { summary, missing, steps, out, start }: SendPart): { grouped: boolean; from: number } {
  const group = useContext(SendGroupContext);
  const report = group?.report;
  useEffect(() => {
    report?.(what, { summary, missing, steps, out });
    return () => report?.(what, null);
  }, [report, what, summary, missing, steps, out]);
  useEffect(() => { group?.setStart(what, start); });
  return { grouped: group !== null, from: group?.from[what] ?? FIRST_STEP };
}
