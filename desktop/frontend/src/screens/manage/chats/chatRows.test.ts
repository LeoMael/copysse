import type { Account } from "../../../bridge/types";
import type { LocalChat } from "../../../bridge/chatTypes";
import { accountOptions, canTrash, commonAccount, messagesText, NO_FILTER, projectOptions, sizeText, statusOptions, visibleChats, whyNoTrash } from "./chatRows";
import { chatStatus } from "./chatStatus";

const NOW = Date.parse("2026-12-01T00:00:00Z");

function chat(id: string, extra: Partial<LocalChat> = {}): LocalChat {
  return { tool: "claude", account: "default", id, title: id, project: "api", cwd: "/p/api", lastUsed: "2026-11-30T00:00:00Z", created: "2026-11-01T00:00:00Z", size: 1000, messages: 3,
    state: "idle", archived: false, approx: [], open: null, handoff: null, hub: null, canRead: true, canRemove: true, resume: "claude --resume x", ...extra };
}

const CHATS = [
  chat("a", { size: 10, lastUsed: "2026-11-30T10:00:00Z" }),
  chat("b", { account: "2", size: 30, cwd: "/p/web", project: "web", lastUsed: "2026-06-01T00:00:00Z", messages: 9 }),
  chat("c", { tool: "codex", size: 20, state: "open" }),
  chat("d", { hub: { server: "vps", team: "", status: "up_to_date", statusLabel: "Al día" }, lastUsed: "2026-10-01T00:00:00Z" }),
];
const ids = (f: Partial<typeof NO_FILTER>) => visibleChats(CHATS, { ...NO_FILTER, ...f }, NOW).map((c) => c.id);

describe("La lista de conversaciones", () => {
  it("filtra por texto, cuenta, proyecto, estado y antigüedad, y ordena", () => {
    expect(ids({})).toEqual(["a", "c", "d", "b"]);
    expect(ids({ query: "WEB" })).toEqual(["b"]);
    expect(ids({ account: "claude" })).toEqual(["a", "d", "b"]);
    expect(ids({ account: "claude/2" })).toEqual(["b"]);
    expect(ids({ project: "/p/web" })).toEqual(["b"]);
    expect(ids({ status: "open" })).toEqual(["c"]);
    expect(ids({ status: "local_only", account: "claude" })).toEqual(["a", "b"]);
    expect(ids({ days: 30 })).toEqual(["d", "b"]);
    expect(ids({ order: "size" })[0]).toBe("d");
    expect(ids({ order: "messages" })[0]).toBe("b");
  });

  it("las opciones salen de lo que hay", () => {
    expect(accountOptions(CHATS, undefined, undefined).map((o) => [o.value, o.label])).toEqual([["claude", "Claude Code"], ["claude/default", "Claude Code · cuenta principal"],
      ["claude/2", "Claude Code · cuenta 2"], ["codex", "Codex"]]);
    // Con las cuentas de este equipo, por su comando: dos con el mismo correo se distinguen.
    const same = (name: string, command: string) => ({ tool: "claude", name, command, email: "ana@x.es", main: name === "default" }) as Account;
    expect(accountOptions(CHATS, undefined, [same("default", "claude"), same("2", "claude2")]).map((o) => o.label).slice(1, 3))
      .toEqual(["Claude Code · claude · ana@x.es", "Claude Code · claude2 · ana@x.es"]);
    expect(projectOptions(CHATS).map((o) => o.label)).toEqual(["api", "web"]);
    expect(statusOptions(CHATS).map((o) => o.value)).toEqual(["open", "up_to_date", "local_only"]);
  });

  it("marca lo aproximado y no inventa los mensajes que no se cuentan", () => {
    expect(messagesText(chat("x", { approx: ["messages"] }))).toBe("≈ 3 mensajes");
    expect(messagesText(chat("x", { messages: 0 }))).toBe("");
    expect(sizeText(chat("x", { approx: ["size"] }))).toBe("≈ 1 KB");
  });

  it("solo se borra lo que se puede, y se dice por qué no", () => {
    expect(canTrash(chat("x"))).toBe(true);
    expect(whyNoTrash(chat("x", { state: "open" }))).toMatch(/ciérrala/);
    expect(whyNoTrash(chat("x", { state: "handed_off" }))).toMatch(/tráela de vuelta/);
    expect(whyNoTrash(chat("x", { canRemove: false }))).toMatch(/no deja borrarla/);
  });

  it("enviar varias pide que sean de una sola cuenta", () => {
    expect(commonAccount([CHATS[0]!, CHATS[3]!])).toEqual({ tool: "claude", account: "default" });
    expect(commonAccount([CHATS[0]!, CHATS[1]!])).toBeNull();
    expect(commonAccount([])).toBeNull();
  });

  it("el estado en palabras", () => {
    expect(chatStatus(chat("x", { state: "handed_off", handoff: { id: "h", server: "vps" } })).label).toBe("Trabajando en vps");
    expect(chatStatus(chat("x", { state: "handed_off", handoff: { id: "h", server: "" } })).label).toBe("Llegó de otro equipo");
    expect(chatStatus(chat("x")).label).toBe("Solo aquí");
  });
});
