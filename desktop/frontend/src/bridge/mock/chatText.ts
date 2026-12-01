// Conversaciones de ejemplo que se pueden leer (puente simulado). La de OAuth es larga, para probar las páginas.
import type { ChatMessage, ChatPage } from "../chatTypes";

type Part = Pick<ChatMessage, "role" | "kind" | "text"> & Partial<Pick<ChatMessage, "toolName" | "truncated" | "sidechain">>;

const TURN: Part[] = [
  { role: "user", kind: "text", text: "Revisa por qué falla el login al renovar la sesión.\nSale un 401 justo después de refrescar." },
  { role: "assistant", kind: "thinking", text: "Primero miro dónde se guarda el token renovado." },
  { role: "assistant", kind: "tool_use", toolName: "Bash", text: '{"command":"rg -n refreshToken src"}' },
  { role: "tool", kind: "tool_result", toolName: "Bash", text: "src/auth/session.ts:41: await refreshToken()\nsrc/auth/session.ts:58: // TODO <script>alert(1)</script>\nsrc/http/client.ts:12: refreshToken" },
  { role: "assistant", kind: "text", text: "El token nuevo se guarda después de la segunda petición: por eso la primera aún usa el viejo.\n\nCambio el orden en `session.ts` y añado una prueba." },
  { role: "assistant", kind: "tool_use", toolName: "Edit", text: '{"file_path":"src/auth/session.ts"}' },
  { role: "tool", kind: "tool_result", toolName: "Edit", text: "ok", truncated: true },
  { role: "assistant", kind: "text", text: "Hecho: 14 pruebas pasan." },
];
const SYSTEM: Part = { role: "system", kind: "system", text: "<command-name>/compact</command-name>" };
const LONG_ID = "7f3c2a10-1b2c-4d5e-8f90-a1b2c3d4e5f6";
const turnsOf = (id: string) => (id === LONG_ID ? 58 : 2);

/** Los mensajes de una conversación (los mismos siempre para el mismo id). */
export function messagesOf(id: string, lastUsed: string): ChatMessage[] {
  const parts = [...Array.from({ length: turnsOf(id) }, () => TURN).flat(), SYSTEM];
  const end = Date.parse(lastUsed) || 0;
  return parts.map((p, i) => ({ n: i + 1, at: new Date(end - (parts.length - i) * 40_000).toISOString(), toolName: "", truncated: false,
    sidechain: false, ...p }));
}

export const textCount = (id: string) => turnsOf(id) * 3;

/** Una página, como jsonlog.ReadPage: desde `from` o, negativo, los últimos. */
export function pageOf(all: ChatMessage[], from: number, limit: number): ChatPage {
  const size = from < 0 ? -from : Math.min(limit || 200, 1000);
  const start = from < 0 ? Math.max(0, all.length - size) : Math.max(0, from - 1);
  const messages = all.slice(start, start + size);
  const more = start + messages.length < all.length;
  return { messages, total: more ? -1 : all.length, more, next: more ? start + messages.length + 1 : 0, badLines: 0 };
}
