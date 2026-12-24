import type { Bridge } from "../api";
import type { OpConfirmPayload } from "../opTypes";
import { createMockBridge, type MockOptions } from "./index";
import { ALL_CHATS } from "../../hooks/chatQueries";

const bridge = (opts: MockOptions = {}) => createMockBridge({ delayMs: 0, ...opts });

interface Outcome { asked: OpConfirmPayload[]; lines: string[]; ok: boolean; canceled: boolean }

/** Lanza una operación y responde a sus preguntas. */
function play(b: Bridge, start: () => Promise<string>, yes = true): Promise<Outcome> {
  return new Promise((resolve, reject) => {
    const asked: OpConfirmPayload[] = [];
    const off = b.onOpEvent((ev) => {
      if (ev.type === "op:confirm") {
        asked.push(ev.payload);
        void b.Answer(ev.payload.opId, ev.payload.confirmId, yes);
      } else if (ev.type === "op:done" || ev.type === "op:error") {
        off();
        resolve({ asked, lines: ev.payload.lines.map((l) => l.text), ok: ev.type === "op:done", canceled: ev.type === "op:error" && ev.payload.canceled });
      }
    });
    start().catch((e) => { off(); reject(e); });
  });
}

const kinds = (o: Outcome) => o.asked.map((q) => q.kind);

describe("simulado: conversaciones", () => {
  it("lista todas, filtra, ordena y dice qué se puede hacer con cada una", async () => {
    const b = bridge();
    const { chats, size, processes } = await b.ChatsList(ALL_CHATS);
    expect(chats.map((c) => c.tool)).toEqual(expect.arrayContaining(["claude", "codex", "agy"]));
    expect(size).toBe(chats.reduce((n, c) => n + c.size, 0));
    expect(processes).toHaveLength(1);
    expect(chats.find((c) => c.state === "open")?.resume).toBe("");
    expect(chats.find((c) => c.state === "handed_off")?.title).toContain("Refactor del router");
    expect(chats.find((c) => c.tool === "agy")).toMatchObject({ canRead: false, canRemove: false });
    const only = await b.ChatsList({ ...ALL_CHATS, tool: "claude", account: "trabajo" });
    expect(only.chats.map((c) => c.title)).toEqual(["Informe trimestral"]);
    const bySize = await b.ChatsList({ ...ALL_CHATS, sort: "size" });
    expect(bySize.chats[0]!.size).toBe(Math.max(...chats.map((c) => c.size)));
    expect((await b.ChatsList({ ...ALL_CHATS, open: true })).chats).toHaveLength(1);
    expect((await bridge({ noChats: true }).ChatsList(ALL_CHATS)).chats).toEqual([]);
  });

  it("lee el chat por páginas, la siguiente y las últimas", async () => {
    const b = bridge();
    const long = (await b.ChatsList({ ...ALL_CHATS, open: true })).chats[0]!;
    const first = await b.ChatShow(long, 1, 0);
    expect(first.page.messages).toHaveLength(200);
    expect(first.page).toMatchObject({ more: true, next: 201, total: -1 });
    const next = await b.ChatShow(long, first.page.next, 0);
    expect(next.page.messages[0]!.n).toBe(201);
    const last = await b.ChatShow(long, -10, 0);
    expect(last.page.messages).toHaveLength(10);
    expect(last.page).toMatchObject({ more: false, next: 0 });
    expect((await b.ChatInfo(long)).files.length).toBeGreaterThan(0);
    const agy = (await b.ChatsList({ ...ALL_CHATS, tool: "agy" })).chats[0]!;
    await expect(b.ChatShow(agy, 1, 0)).rejects.toHaveProperty("message");
  });

  it("borra a la papelera, restaura y vacía (de peligro, con lo que se pierde)", async () => {
    const b = bridge();
    const chat = (await b.ChatsList({ ...ALL_CHATS, tool: "claude" })).chats.find((c) => c.state === "idle")!;
    const rm = await play(b, () => b.StartChatsRemove([chat]));
    expect(kinds(rm)).toEqual(["session_rm"]);
    const trash = await b.ChatsTrash();
    expect(trash.entries[0]).toMatchObject({ chat: chat.id, size: chat.size });
    await play(b, () => b.StartTrashRestore([trash.entries[0]!.id]));
    expect((await b.ChatsList(ALL_CHATS)).chats.map((c) => c.id)).toContain(chat.id);
    const prune = await play(b, () => b.StartChatsPrune({ ...ALL_CHATS, tool: "claude", olderThanDays: 1 }));
    expect(prune.ok).toBe(true);
    const no = await play(b, () => b.StartTrashEmpty(0), false);
    expect(no).toMatchObject({ ok: false, canceled: true });
    const empty = await play(b, () => b.StartTrashEmpty(0));
    expect(empty.asked[0]).toMatchObject({ kind: "trash_empty", danger: true });
    expect(empty.asked[0]!.trash!.titles.length).toBeGreaterThan(0);
    expect((await b.ChatsTrash()).entries).toEqual([]);
  });

  it("no borra una abierta, una traspasada ni una de agy", async () => {
    const b = bridge();
    const { chats } = await b.ChatsList(ALL_CHATS);
    for (const c of [chats.find((x) => x.state === "open")!, chats.find((x) => x.state === "handed_off")!, chats.find((x) => x.tool === "agy")!]) {
      expect(await play(b, () => b.StartChatsRemove([c]))).toMatchObject({ ok: false, asked: [] });
    }
    await expect(b.StartChatsRemove([])).rejects.toHaveProperty("message");
  });
});

describe("simulado: skills", () => {
  it("lista, compara, enseña y marca favoritas", async () => {
    const b = bridge();
    const { items } = await b.ExtList("");
    const review = items.find((x) => x.name === "revisar-pr" && x.account === "personal")!;
    expect(review).toMatchObject({ favorite: true, copyable: true, removable: true });
    expect(items.find((x) => x.origin === "plugin")).toMatchObject({ copyable: false, removable: false });
    const m = await b.ExtMatrix("claude");
    const row = m.rows.find((r) => r.name === "desplegar")!;
    expect(row.cells.map((c) => c.state)).toEqual(["same", "differs"]);
    const d = await b.ExtShow(review, "");
    expect(d.content?.path).toBe("SKILL.md");
    await expect(b.ExtShow(review, "no-esta")).rejects.toHaveProperty("message");
    expect((await b.ExtFavoriteSet("skill", "desplegar", true)).map((f) => f.key)).toContain("skill:desplegar");
    expect(await b.ExtFavoriteSet("skill", "desplegar", false)).toHaveLength(1);
  });

  it("copiar algo que ejecuta código pide la confirmación de peligro con lo que ejecuta", async () => {
    const b = bridge();
    const deploy = (await b.ExtList("")).items.find((x) => x.name === "desplegar" && x.account === "personal")!;
    const copy = await play(b, () => b.StartExtCopy({ refs: [deploy], toTool: "codex", toAccount: "", replace: false, withSecrets: true, allowPlugin: false }));
    expect(kinds(copy)).toEqual(["runs_code", "with_secrets", "apply"]);
    expect(copy.asked[0]).toMatchObject({ danger: true, code: [{ key: "skill:desplegar" }] });
    expect(copy.asked[1]!.secrets).toEqual(["DEPLOY_TOKEN"]);
    expect((await b.ExtList("")).items.some((x) => x.name === "desplegar" && x.tool === "codex")).toBe(true);
    await expect(b.StartExtCopy({ refs: [deploy], toTool: "claude", toAccount: "personal", replace: false, withSecrets: false, allowPlugin: false })).rejects.toHaveProperty("message");
  });

  it("borra a la papelera y restaura; lo de un plugin, no", async () => {
    const b = bridge();
    const { items } = await b.ExtList("");
    const mine = items.find((x) => x.name === "resumen")!;
    expect(kinds(await play(b, () => b.StartExtRemove([mine])))).toEqual(["ext_rm"]);
    const { entries } = await b.ExtTrash();
    await play(b, () => b.StartExtTrashRestore([entries[0]!.id]));
    expect((await b.ExtTrash()).entries).toEqual([]);
    expect((await play(b, () => b.StartExtRemove([items.find((x) => x.origin === "plugin")!]))).ok).toBe(false);
    await play(b, () => b.StartExtRemove([mine]));
    expect((await play(b, () => b.StartExtTrashEmpty(0))).asked[0]).toMatchObject({ kind: "trash_empty", danger: true });
  });

  it("sube, trae y borra del servidor (de peligro, con lo que solo está allí)", async () => {
    const b = bridge();
    const { items } = await b.ExtList("");
    const mine = items.find((x) => x.name === "migraciones")!;
    expect(kinds(await play(b, () => b.StartExtPush({ server: "", space: "", refs: [mine], fav: false, fromTool: "", fromAccount: "", replace: false, withSecrets: false })))).toEqual(["ext_push"]);
    const { exts } = await b.ExtRemoteList("", "");
    expect(exts[0]!.name).toBe("migraciones");
    const only = exts.find((x) => x.status === "server_only")!;
    expect((await b.ExtRemoteShow("", "", only.ref, "")).remote?.ref).toBe(only.ref);
    const rm = await play(b, () => b.StartExtRemoteRemove({ server: "", space: "", refs: [only.ref] }), false);
    expect(rm.asked[0]).toMatchObject({ kind: "server_ext_rm", danger: true, remove: { onlyCopy: ["traducir"] } });
    expect(kinds(await play(b, () => b.StartExtPull({ server: "", space: "", refs: [only.ref], fav: false, all: false, toTool: "", toAccount: "", replace: false, allowPlugin: false })))).toEqual(["ext_pull"]);
    expect((await b.ExtList("")).items.some((x) => x.name === "traducir")).toBe(true);
    await play(b, () => b.StartExtRemoteRemove({ server: "", space: "", refs: [only.ref] }));
    await expect(b.ExtRemoteShow("", "", only.ref, "")).rejects.toHaveProperty("message");
    expect((await bridge({ noSkills: true }).ExtRemoteList("", "")).exts).toEqual([]);
  });
});

describe("simulado: servidor y equipo", () => {
  it("enseña lo abierto y lo para: normal si es de este equipo, de peligro si no", async () => {
    const b = bridge();
    const s = await b.ServerSessions("", false);
    expect(s.sessions.every((c) => c.open)).toBe(true);
    expect((await b.ServerSessions("", true)).sessions.length).toBeGreaterThan(s.sessions.length);
    const mine = s.handoffs.find((h) => h.here && h.state === "running")!;
    const other = s.handoffs.find((h) => !h.here)!;
    expect((await b.ServerSessionAttach("", mine.id)).command).toBe(mine.attach);
    expect((await play(b, () => b.StartServerSessionStop("", mine.id))).asked[0]).toMatchObject({ kind: "handoff_stop", danger: false, stop: { here: true } });
    expect((await play(b, () => b.StartServerSessionStop("", other.id))).asked[0]).toMatchObject({ kind: "server_stop", danger: true, stop: { from: "mael@otro-portatil" } });
    const proc = s.processes[0]!;
    expect((await play(b, () => b.StartServerSessionStop("", proc.ref))).asked[0]!.stop).toMatchObject({ pid: proc.pid, handoff: "" });
    expect((await play(b, () => b.StartServerSessionStop("", proc.ref))).ok).toBe(false);
    const open = s.sessions[0]!;
    expect((await play(b, () => b.StartServerSessionRemove("", open.ref))).ok).toBe(false);
    await play(b, () => b.StartServerSessionStop("", open.ref));
    expect(kinds(await play(b, () => b.StartServerSessionRemove("", open.ref)))).toEqual(["server_session_rm"]);
  });

  it("un copysse antiguo se actualiza aunque nada falle", async () => {
    const b = bridge({ sessionsMissing: "old_copysse" });
    expect((await b.ServerSessions("", false)).missing).toBe("old_copysse");
    expect(await b.ServerStatus("")).toMatchObject({ ok: true, copysse: { state: "outdated", needsUpdate: true } });
    await play(b, () => b.StartCopysseUpdate(""));
    expect((await b.ServerStatus("")).copysse).toMatchObject({ state: "current", needsUpdate: false });
    expect((await b.ServerSessions("", false)).missing).toBe("");
  });

  it("lee una conversación guardada y enseña cuentas y skills de allí", async () => {
    const b = bridge();
    const c = await b.ServerShow("");
    expect(c.accounts.deliveries.length).toBeGreaterThan(0);
    expect(c.skills.exts.length).toBeGreaterThan(0);
    const chat = c.spaces[0]!.chats[0]!;
    const t = await b.ServerChatShow({ server: "vps", team: "", space: "personal", tool: chat.tool, id: chat.id, rev: 0, from: 1, limit: 3 });
    expect(t.page.messages).toHaveLength(3);
    expect(t.version.n).toBe(chat.rev);
    await expect(b.ServerChatShow({ server: "vps", team: "", space: "personal", tool: chat.tool, id: chat.id, rev: 99, from: 1, limit: 0 })).rejects.toHaveProperty("message");
  });

  it("una cuenta va con frase por defecto; sin ella, con las confirmaciones de peligro", async () => {
    const b = bridge();
    const req = { server: "", space: "", tool: "claude", account: "personal", mode: "token" as const, ttlHours: 24, keep: true };
    await expect(b.StartAccountPush(req, "")).rejects.toHaveProperty("message");
    const push = await play(b, () => b.StartAccountPush({ ...req, noPassphrase: true }, ""));
    expect(kinds(push).slice(1)).toEqual(["no_delivery_passphrase", "keep_no_passphrase"]);
    expect(push.asked[1]).toMatchObject({ danger: true, delivery: { server: "vps", keep: true } });
    const d = (await b.Deliveries("", ""))[0]!;
    expect(d.noPassphrase).toBe(true);
    expect(d.id).toMatch(/^dn-/);
    const pull = { server: "", space: "", delivery: d.id, tool: "", account: "" };
    await expect(b.StartAccountPull({ ...pull, noPassphrase: true }, "una frase")).rejects.toHaveProperty("message");
    expect(kinds(await play(b, () => b.StartAccountPull(pull, "una frase")))).toEqual([]);
    expect(kinds(await play(b, () => b.StartAccountPull({ ...pull, delivery: "", noPassphrase: true }, "")))).toEqual([]);
    expect(kinds(await play(b, () => b.StartDeliveryRemove("", d.id)))).toEqual(["server_account_rm"]);
    expect((await b.Deliveries("", "")).some((x) => x.id === d.id)).toBe(false);
  });

  it("renombra este equipo y recuerda el nombre de antes", async () => {
    const b = bridge();
    const before = await b.DeviceShow();
    await play(b, () => b.StartDeviceRename("portátil de casa"));
    expect(await b.DeviceShow()).toMatchObject({ name: "portátil de casa", aliases: expect.arrayContaining([before.name]) });
    await expect(b.StartDeviceRename("mal@nombre")).rejects.toHaveProperty("message");
  });
});
