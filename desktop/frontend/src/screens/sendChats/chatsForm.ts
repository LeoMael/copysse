import type { Session } from "../../bridge/types";
import { formatSize } from "../../lib/format";

export interface ChatsForm {
  /** Carpeta del proyecto por la que se filtra ("" = todos). */
  project: string;
  query: string;
  withMemory: boolean;
  withCheckpoints: boolean;
  /** null = la ruta por defecto (DefaultExportPath). */
  out: string | null;
  /** El archivo es para otra persona. */
  share: boolean;
}

export const EMPTY_CHATS: ChatsForm = { project: "", query: "", withMemory: false, withCheckpoints: false, out: null, share: false };

/** Los pasos del asistente, en orden. */
export const CHATS_STEPS = ["Elige las conversaciones", "Qué incluir y dónde guardar"];

/** Carpetas de proyecto distintas, ordenadas. */
export function projectsOf(items: Session[]): string[] {
  return [...new Set(items.map((s) => s.cwd))].sort();
}

/**
 * «Marcar todas» sobre las que se ven: si ya están todas, las desmarca; si no, las añade. Lo marcado que
 * la búsqueda oculta no se toca.
 */
export function toggleVisible(selected: string[], visible: string[]): string[] {
  const shown = new Set(visible);
  const allOn = visible.length > 0 && visible.every((id) => selected.includes(id));
  if (allOn) return selected.filter((id) => !shown.has(id));
  return [...selected, ...visible.filter((id) => !selected.includes(id))];
}

/** Estado de «Marcar todas»: marcada si lo están todas las que se ven, a medias si solo algunas. */
export function visibleState(selected: string[], visible: string[]): boolean | "indeterminate" {
  const on = visible.filter((id) => selected.includes(id)).length;
  if (on === 0) return false;
  return on === visible.length ? true : "indeterminate";
}

/** Tamaño total de unas conversaciones. */
export function totalSize(items: Session[]): string {
  return formatSize(items.reduce((n, s) => n + s.size, 0));
}
