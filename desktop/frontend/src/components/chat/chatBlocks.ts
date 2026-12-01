// Cómo se agrupan los mensajes de un chat para leerlo (sin React: se prueba aparte).
import type { ChatMessage } from "../../bridge/chatTypes";
import { countText, listText } from "../../lib/format";

/** Lo dicho por ti o por el agente, o los pasos seguidos que van plegados (razonamiento, herramientas, sistema, subagentes). */
export type ChatBlock =
  | { kind: "said"; message: ChatMessage }
  | { kind: "steps"; messages: ChatMessage[] };

const isSaid = (m: ChatMessage) => m.kind === "text" && !m.sidechain && (m.role === "user" || m.role === "assistant");

export function chatBlocks(messages: ChatMessage[]): ChatBlock[] {
  const out: ChatBlock[] = [];
  for (const message of messages) {
    const last = out[out.length - 1];
    if (isSaid(message)) out.push({ kind: "said", message });
    else if (last?.kind === "steps") last.messages.push(message);
    else out.push({ kind: "steps", messages: [message] });
  }
  return out;
}

const PREVIEW = 70;

/** El principio de un texto en una línea. */
export function preview(text: string): string {
  const line = text.slice(0, PREVIEW * 4).replace(/\s+/g, " ").trim();
  return line.length > PREVIEW ? `${line.slice(0, PREVIEW)}…` : line;
}

/** Qué es un paso, en pocas palabras. */
export function stepName(m: ChatMessage): string {
  if (m.kind === "thinking") return "Razonamiento";
  if (m.kind === "tool_use") return `Usa ${m.toolName || "una herramienta"}`;
  if (m.kind === "tool_result") return m.toolName ? `Resultado de ${m.toolName}` : "Resultado de una herramienta";
  if (m.sidechain) return "Subagente";
  return "Mensaje del sistema";
}

/** «4 pasos: razonamiento, Bash y Edit». */
export function stepsTitle(messages: ChatMessage[]): string {
  const names = new Set(messages.map((m) => m.toolName || stepName(m).toLowerCase()));
  return `${countText(messages.length, "paso", "pasos")}: ${listText([...names], "y")}`;
}

export interface Range { from: number; to: number }

/**
 * Los tramos anteriores ya pedidos. `starts`: dónde empieza cada uno, de menor a mayor; cada uno llega hasta el
 * siguiente y el último, hasta el primer mensaje de la cola (que puede moverse si la conversación crece).
 */
export function olderRanges(starts: number[], tailFirst: number): Range[] {
  return starts.map((from, i) => ({ from, to: (starts[i + 1] ?? tailFirst) - 1 })).filter((r) => r.to >= r.from);
}
