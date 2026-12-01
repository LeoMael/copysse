// La lista de Gestión → Conversaciones: filtrar, ordenar y sumar (sin React: se prueba aparte).
import type { ChatApprox, ChatRef, LocalChat } from "../../../bridge/chatTypes";
import type { Account, Tool } from "../../../bridge/types";
import type { Option } from "../../../components/form/SelectField";
import { accountLabel } from "../../../lib/accounts";
import { countText, formatSize } from "../../../lib/format";
import { toolNameIn } from "../../../lib/tools";
import { STATUS_NAMES, statusId, type ChatStatusId } from "./chatStatus";

export type ChatOrder = "used" | "size" | "created" | "messages";

export interface ChatFilter {
  query: string;
  /** "" = todas; «herramienta» o «herramienta/cuenta». */
  account: string;
  /** La carpeta ("" = todos). */
  project: string;
  status: ChatStatusId | "";
  /** Sin usar desde hace al menos tantos días (0 = todas). */
  days: number;
  order: ChatOrder;
}

export const NO_FILTER: ChatFilter = { query: "", account: "", project: "", status: "", days: 0, order: "used" };

const DAY = 86_400_000;

/** Nombra una fila (los ids solo son únicos dentro de su cuenta). */
export const chatKey = (c: ChatRef) => `${c.tool}/${c.account}/${c.id}`;

/** Sin usar desde hace al menos `days` días. Sin fecha conocida no cuenta como antigua. */
export function unusedFor(c: LocalChat, days: number, now = Date.now()): boolean {
  return now - Date.parse(c.lastUsed) >= days * DAY;
}

function inAccount(c: LocalChat, account: string): boolean {
  return account === "" || account === c.tool || account === `${c.tool}/${c.account}`;
}

export function matches(c: LocalChat, f: ChatFilter, now = Date.now()): boolean {
  const q = f.query.trim().toLowerCase();
  return inAccount(c, f.account) && (!f.project || c.cwd === f.project) && (!f.status || statusId(c) === f.status)
    && (f.days === 0 || unusedFor(c, f.days, now)) && (!q || [c.title, c.cwd, c.id].some((v) => v.toLowerCase().includes(q)));
}

const ORDERS: Record<ChatOrder, (a: LocalChat, b: LocalChat) => number> = {
  used: (a, b) => b.lastUsed.localeCompare(a.lastUsed),
  size: (a, b) => b.size - a.size,
  created: (a, b) => b.created.localeCompare(a.created),
  messages: (a, b) => b.messages - a.messages,
};

export function visibleChats(chats: LocalChat[], f: ChatFilter, now = Date.now()): LocalChat[] {
  return chats.filter((c) => matches(c, f, now)).sort(ORDERS[f.order]);
}

/** Se puede mover a la papelera: su herramienta sabe y no está abierta ni traspasada. */
export const canTrash = (c: LocalChat) => c.canRemove && c.state === "idle";

/** Por qué no se puede borrar ("" = se puede). */
export function whyNoTrash(c: LocalChat): string {
  if (!c.canRemove) return "Su herramienta no deja borrarla desde copysse.";
  if (c.state === "open") return "Está abierta: ciérrala para borrarla.";
  if (c.state === "handed_off") return "Está traspasada: tráela de vuelta antes de borrarla.";
  return "";
}

/** «≈» delante de lo que no es exacto. */
export function mark(c: LocalChat, field: ChatApprox, text: string): string {
  return c.approx.includes(field) ? `≈ ${text}` : text;
}

/** "" si la herramienta no los cuenta. */
export function messagesText(c: LocalChat): string {
  return c.messages > 0 ? mark(c, "messages", countText(c.messages, "mensaje", "mensajes")) : "";
}

export const sizeText = (c: LocalChat) => mark(c, "size", formatSize(c.size));
export const totalSize = (chats: LocalChat[]) => formatSize(chats.reduce((n, c) => n + c.size, 0));

export function accountName(accounts: Account[] | undefined, c: Pick<ChatRef, "tool" | "account">): string {
  const a = accounts?.find((x) => x.tool === c.tool && x.name === c.account);
  if (a) return accountLabel(a);
  return c.account === "default" || c.account === "" ? "principal" : c.account;
}

const pairs = (chats: LocalChat[]) => [...new Map(chats.map((c) => [`${c.tool}/${c.account}`, c])).entries()];

/** Cada herramienta y, si tiene conversaciones en varias cuentas, cada cuenta. */
export function accountOptions(chats: LocalChat[], tools: Tool[] | undefined, accounts: Account[] | undefined): Option[] {
  const out: Option[] = [];
  const all = pairs(chats);
  for (const tool of new Set(chats.map((c) => c.tool))) {
    const mine = all.filter(([, c]) => c.tool === tool);
    out.push({ value: tool, label: toolNameIn(tools, tool) });
    if (mine.length > 1) for (const [value, c] of mine) out.push({ value, label: `${toolNameIn(tools, tool)} · ${accountName(accounts, c)}` });
  }
  return out;
}

/** Las carpetas con conversaciones, por nombre. */
export function projectOptions(chats: LocalChat[]): Option[] {
  const by = new Map(chats.filter((c) => c.cwd).map((c) => [c.cwd, c.project || c.cwd]));
  return [...by].sort((a, b) => a[1].localeCompare(b[1])).map(([value, label]) => ({ value, label, hint: value }));
}

/** Solo los estados que hay. */
export function statusOptions(chats: LocalChat[]): Option[] {
  const there = new Set(chats.map(statusId));
  return (Object.keys(STATUS_NAMES) as ChatStatusId[]).filter((id) => there.has(id)).map((id) => ({ value: id, label: STATUS_NAMES[id] }));
}

/** La cuenta de todas si es una sola (Llevar va cuenta por cuenta). */
export function commonAccount(chats: LocalChat[]): { tool: string; account: string } | null {
  const [first] = chats;
  if (!first || chats.some((c) => c.tool !== first.tool || c.account !== first.account)) return null;
  return { tool: first.tool, account: first.account };
}
