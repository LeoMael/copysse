import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import type { Bridge } from "../../../bridge/api";
import { createMockBridge } from "../../../bridge/mock";
import { renderWithBridge } from "../../../test/render";
import { sameEmailBridge } from "../../../test/sameEmail";
import { menuAction, selectOption } from "../../../test/ui";
import { ManageScreen } from "../ManageScreen";

const open = (bridge?: Bridge, onNavigate = vi.fn()) => ({ onNavigate, ...renderWithBridge(<ManageScreen onNavigate={onNavigate} tab="chats" />, bridge) });
const list = () => screen.findByRole("list", { name: "Conversaciones de este equipo" });
const rows = async () => within(await list()).getAllByRole("listitem");
const row = async (title: string) => (await rows()).find((r) => r.textContent?.includes(title))!;
const PAGOS = "1a2b3c4d-0000-4000-8000-000000000002";

describe("Gestión → Conversaciones: la lista", () => {
  it("dos cuentas con el mismo correo se distinguen por su comando, en la fila y en el filtro", async () => {
    const { user } = open(sameEmailBridge());
    const l = within(await list());
    expect((await l.findAllByText("claude", { selector: "code" })).length).toBeGreaterThan(0);
    expect(l.getAllByText("claude-trabajo", { selector: "code" }).length).toBeGreaterThan(0);
    await user.click(screen.getByRole("combobox", { name: "Cuenta" }));
    const listbox = within(await screen.findByRole("listbox"));
    expect(listbox.getByRole("option", { name: "Claude Code · claude · mael@example.com" })).toBeInTheDocument();
    expect(listbox.getByRole("option", { name: "Claude Code · claude-trabajo · mael@example.com" })).toBeInTheDocument();
  });

  it("cada una con su herramienta, cuenta, proyecto, último uso, mensajes, estado y tamaño; lo aproximado, con ≈", async () => {
    open();
    const r = await row("Migrar el login a OAuth");
    expect(r).toHaveTextContent(/Claude Code · claude · mael@example\.com · api · .+ · ≈ 174 mensajes/);
    expect(r).toHaveTextContent("Abierta ahora");
    expect(r).toHaveTextContent("2.5 MB");
    expect(await row("Refactor del router")).toHaveTextContent("Trabajando en vps");
    expect(await row("Arreglar tests")).toHaveTextContent("Al día");
    expect(await row("Modo oscuro")).toHaveTextContent("Solo aquí");
    expect(await row("Prototipo")).not.toHaveTextContent(/mensaje/);
    expect(screen.getByText(/^8 conversaciones · .+ en este equipo/)).toBeInTheDocument();
    const procs = screen.getByRole("region", { name: "Abiertos sin conversación conocida" });
    expect(procs).toHaveTextContent(/Codex.*\/home\/mael\/proyectos\/notas · desde .+ · proceso 52110/);
  });

  it("busca, filtra y ordena; sin resultados se pueden quitar los filtros", async () => {
    const { user } = open();
    await list();
    await selectOption(user, "Cuenta", "Codex");
    expect(await rows()).toHaveLength(2);
    await selectOption(user, "Cuenta", "Todas");
    await selectOption(user, "Estado", "Trabajando en el servidor");
    expect(await rows()).toHaveLength(1);
    await selectOption(user, "Estado", "Todos");
    await selectOption(user, "Proyecto", /^web/);
    expect(await rows()).toHaveLength(3);
    await selectOption(user, "Ordenar por", "Tamaño");
    expect((await rows())[0]).toHaveTextContent("Refactor del router");
    await user.type(screen.getByRole("searchbox", { name: "Buscar" }), "nada de nada");
    await user.click(await screen.findByRole("button", { name: "Quitar los filtros" }));
    expect(await rows()).toHaveLength(8);
  });

  it("con 1000 solo pinta las visibles y el total es el de todas", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const base = (await bridge.ChatsList({ tool: "", account: "", project: "", open: false, sort: "", olderThanDays: 0 })).chats[1]!;
    const chats = Array.from({ length: 1000 }, (_, i) => ({ ...base, id: `c${i}`, title: `Conversación ${i}`, size: 1000 }));
    const { user } = open({ ...bridge, ChatsList: async () => ({ chats, processes: [], size: 1_000_000, warnings: [] }) });
    expect((await rows()).length).toBeLessThan(40);
    expect((await rows())[0]).toHaveAttribute("aria-setsize", "1000");
    const box = screen.getByTestId("chats-scroll");
    Object.defineProperty(box, "clientHeight", { value: 480 });
    fireEvent.scroll(box, { target: { scrollTop: 64 * 500 } });
    expect(await screen.findByText("Conversación 500")).toBeInTheDocument();
    expect((await rows()).length).toBeLessThan(40);
    await user.click(screen.getByRole("checkbox", { name: "Marcar todas (1000)" }));
    expect(screen.getByRole("group", { name: "Con las marcadas" })).toHaveTextContent("1000 marcadas · 1.0 MB");
  });

  it("sin conversaciones y con un error, lo dice", async () => {
    const { unmount } = open(createMockBridge({ delayMs: 0, noChats: true }));
    expect(await screen.findByText("Aún no hay conversaciones en este equipo.")).toBeInTheDocument();
    unmount();
    open({ ...createMockBridge({ delayMs: 0 }), ChatsList: () => Promise.reject({ message: "no se pudo leer la carpeta" }) });
    expect(await screen.findByRole("alert")).toHaveTextContent("no se pudo leer la carpeta");
  });
});

describe("Gestión → Conversaciones: acciones", () => {
  it("Enviar abre Llevar con ella elegida, a tu servidor o a un archivo; o pasa el trabajo", async () => {
    const { user, onNavigate } = open();
    const from = { tool: "claude", account: "personal", chats: [PAGOS] };
    await menuAction(user, "Enviar «Arreglar tests de pagos»", "A mi servidor…");
    expect(onNavigate).toHaveBeenLastCalledWith({ screen: "send", what: "chats", via: "server", ...from });
    await menuAction(user, "Enviar «Arreglar tests de pagos»", "A un archivo…");
    expect(onNavigate).toHaveBeenLastCalledWith({ screen: "send", what: "chats", via: "file", ...from });
    await menuAction(user, "Enviar «Arreglar tests de pagos»", "Pasar el trabajo al servidor…");
    expect(onNavigate).toHaveBeenLastCalledWith({ screen: "server", tab: "sessions", handoff: "new", ...from });
  });

  it("una abierta no se pasa, ni se continúa, ni se borra; sin servidor solo va a un archivo", async () => {
    const { user } = open(createMockBridge({ delayMs: 0, noServer: true }));
    await user.click(await screen.findByRole("button", { name: "Enviar «Migrar el login a OAuth»" }));
    expect(screen.queryByRole("menuitem", { name: /Pasar el trabajo/ })).toBeNull();
    expect(screen.getByRole("menuitem", { name: "A mi servidor…" })).toHaveAttribute("aria-disabled", "true");
    expect(screen.getByRole("menuitem", { name: "A un archivo…" })).not.toHaveAttribute("aria-disabled");
    await user.keyboard("{Escape}");
    await user.click(screen.getByRole("button", { name: "Más acciones para «Migrar el login a OAuth»" }));
    expect(screen.getByRole("menuitem", { name: "Continuar (ya está abierta)" })).toHaveAttribute("aria-disabled", "true");
    expect(screen.getByRole("menuitem", { name: "Borrar…" })).toHaveAttribute("aria-disabled", "true");
    expect(screen.getByText("Está abierta: ciérrala para borrarla.")).toBeInTheDocument();
  });

  it("Continuar da la orden; si está traspasada, avisa antes y ofrece traerla", async () => {
    const { user, onNavigate } = open();
    await menuAction(user, "Más acciones para «Arreglar tests de pagos»", "Continuar…");
    let dialog = await screen.findByRole("dialog", { name: "Continuar la conversación" });
    expect(within(dialog).getByRole("group", { name: "Orden para continuar" })).toHaveTextContent(`--resume ${PAGOS}`);
    expect(dialog).not.toHaveTextContent("se separan");
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    await menuAction(user, /^Más acciones para «Refactor/, "Continuar…");
    dialog = await screen.findByRole("dialog", { name: "Continuar la conversación" });
    expect(dialog).toHaveTextContent("Está trabajando en vps");
    expect(dialog).toHaveTextContent("las dos partes se separan");
    await user.click(within(dialog).getByRole("button", { name: "Traer el trabajo de vuelta…" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "server", tab: "sessions", handoff: "h-20261126-0830-9f2e" });
  });

  it("borrar pasa por la confirmación y la papelera; desde ella se restaura", async () => {
    const { user, bridge } = open();
    const remove = vi.spyOn(bridge, "StartChatsRemove");
    await menuAction(user, "Más acciones para «Modo oscuro y variables CSS»", "Borrar…");
    const dialog = await screen.findByRole("dialog", { name: "Borrar conversaciones" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    expect(remove).toHaveBeenCalledWith([{ tool: "claude", account: "personal", id: "1a2b3c4d-0000-4000-8000-000000000004" }]);
    await user.click(await within(dialog).findByRole("button", { name: "Cerrar" }));
    await user.click(await screen.findByRole("button", { name: "Papelera (1)" }));
    const trash = await screen.findByRole("region", { name: "Papelera" });
    expect(trash).toHaveTextContent(/Modo oscuro y variables CSS.*caduca/);
    await user.click(within(trash).getByRole("button", { name: "Restaurar «Modo oscuro y variables CSS»" }));
    await user.click(await screen.findByRole("button", { name: "Cerrar" }));
    expect(await screen.findByText("La papelera está vacía.")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Volver a las conversaciones" }));
    expect(await row("Modo oscuro")).toBeInTheDocument();
  });

  it("una incompleta dice qué le pasa, no caduca sola y se recupera sin pisar nada", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const entry = { id: "t-20261101-000000-00000001", tool: "claude", account: "default", chat: "c", title: "A medias", project: "web", cwd: "/w/web",
      lastUsed: "2026-11-01T00:00:00Z", trashedAt: "2026-11-01T00:00:00Z", expiresAt: "2026-12-01T00:00:00Z", size: 9, problem: "incompleta (falta c.jsonl)" };
    const recover = vi.fn(bridge.StartTrashRecover);
    const { user } = open({ ...bridge, StartTrashRecover: recover, ChatsTrash: async () => ({ entries: [entry], size: 9, expired: 0, broken: 1, warnings: [] }) });
    await user.click(await screen.findByRole("button", { name: "Papelera (1)" }));
    const list = await screen.findByRole("list", { name: "En la papelera" });
    expect(list).toHaveTextContent(/no caduca sola.*incompleta \(falta c\.jsonl\)/);
    expect(screen.getByRole("button", { name: "Restaurar todas" })).toBeDisabled();
    await user.click(screen.getByRole("button", { name: "Recuperar «A medias»" }));
    expect(recover).toHaveBeenCalledWith([entry.id]);
  });

  it("vaciar la papelera pide la confirmación de peligro", async () => {
    const { user, bridge } = open();
    const empty = vi.spyOn(bridge, "StartTrashEmpty");
    await menuAction(user, "Más acciones para «Modo oscuro y variables CSS»", "Borrar…");
    await user.click(await screen.findByRole("button", { name: "Sí" }));
    await user.click(await screen.findByRole("button", { name: "Cerrar" }));
    await user.click(await screen.findByRole("button", { name: "Papelera (1)" }));
    await user.click(await screen.findByRole("button", { name: "Vaciar la papelera…" }));
    const dialog = await screen.findByRole("dialog", { name: "Vaciar la papelera" });
    const yes = await within(dialog).findByRole("button", { name: "Sí, continuar" });
    expect(yes).toBeDisabled();
    expect(within(dialog).getByRole("group", { name: "Qué se borra para siempre" })).toHaveTextContent("Modo oscuro");
    await user.click(within(dialog).getByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(yes);
    expect(empty).toHaveBeenCalledWith(0);
    expect(await within(dialog).findByText(/se borró 1 conversación/)).toBeInTheDocument();
  });

  it("varias a la vez: el total, solo se borran las que se puede, y enviarlas pide una sola cuenta", async () => {
    const { user, bridge, onNavigate } = open();
    const remove = vi.spyOn(bridge, "StartChatsRemove");
    await user.click(within(await row("Arreglar tests")).getByRole("checkbox"));
    await user.click(within(await row("Migrar el login")).getByRole("checkbox"));
    const bar = screen.getByRole("group", { name: "Con las marcadas" });
    expect(bar).toHaveTextContent("2 marcadas · 3.3 MB");
    expect(bar).toHaveTextContent("1 no se puede borrar");
    await menuAction(user, "Enviar 2 conversaciones marcadas", "A un archivo…");
    expect(onNavigate.mock.lastCall![0]).toMatchObject({ screen: "send", via: "file", tool: "claude", account: "personal" });
    expect(new Set(onNavigate.mock.lastCall![0].chats)).toEqual(new Set([PAGOS, "7f3c2a10-1b2c-4d5e-8f90-a1b2c3d4e5f6"]));
    await user.click(within(await row("Script de despliegue")).getByRole("checkbox"));
    expect(within(bar).getByRole("button", { name: "Enviar 3 conversaciones marcadas" })).toBeDisabled();
    expect(bar).toHaveTextContent("marca las de una sola cuenta");
    await selectOption(user, "Cuenta", "Codex");
    expect(bar).toHaveTextContent("2 no se ven con estos filtros.");
    await user.click(within(bar).getByRole("button", { name: "Borrar 2…" }));
    await waitFor(() => expect(remove).toHaveBeenCalled());
    expect(remove.mock.calls[0]![0].map((r) => r.tool).sort()).toEqual(["claude", "codex"]);
  });

  it("limpiar las que no uso: desde cuándo, de dónde y cuántas son antes de seguir", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const real = bridge.ChatsList;
    const old = async (req: Parameters<typeof real>[0]) => { const l = await real(req); return { ...l, chats: l.chats.map((c) => ({ ...c, lastUsed: "2020-01-01T00:00:00Z" })) }; };
    const prune = vi.spyOn(bridge, "StartChatsPrune");
    const { user } = open({ ...bridge, ChatsList: old });
    await list();
    await user.click(screen.getByRole("button", { name: "Limpiar las que no uso…" }));
    const dialog = await screen.findByRole("dialog", { name: "Limpiar las que no uso" });
    expect(dialog).toHaveTextContent("5 conversaciones a la papelera");
    expect(dialog).toHaveTextContent("3 más se quedan");
    await selectOption(user, "De la cuenta", "Codex");
    await selectOption(user, "Sin usar desde hace más de", "30 días");
    await user.click(within(dialog).getByRole("button", { name: "Limpiar 2…" }));
    expect(prune).toHaveBeenCalledWith({ tool: "codex", account: "", project: "", open: false, sort: "", olderThanDays: 30 });
  });
});

describe("Gestión → Conversaciones: ver", () => {
  it("los datos exactos y el chat; Escape cierra y devuelve el foco", async () => {
    const { user } = open();
    const show = await screen.findByRole("button", { name: "Ver «Migrar el login a OAuth»" });
    await user.click(show);
    const dialog = await screen.findByRole("dialog", { name: "Migrar el login a OAuth" });
    const data = within(dialog).getByLabelText("Datos de la conversación");
    await waitFor(() => expect(data).toHaveTextContent("Modelosclaude-opus-5-5"));
    expect(data).toHaveTextContent("Mensajes174 mensajes");
    expect(data).toHaveTextContent("Rama de gitmain");
    expect(within(dialog).getByRole("region", { name: "Mensajes del chat" })).toHaveFocus();
    expect((await within(dialog).findAllByText("Tú")).length).toBeGreaterThan(0);
    expect(within(dialog).getByRole("button", { name: "Borrar…" })).toBeDisabled();
    await user.click(within(dialog).getByRole("button", { name: "Detalles" }));
    expect(within(dialog).getByRole("group", { name: "Detalles de la conversación" })).toHaveTextContent("/home/mael/proyectos/api");
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(show).toHaveFocus();
  });

  it("si la herramienta no deja leerlo, lo dice y no lo pide", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const read = vi.spyOn(bridge, "ChatShow");
    const { user } = open(bridge);
    await user.click(await screen.findByRole("button", { name: "Ver «Prototipo de agente»" }));
    const dialog = await screen.findByRole("dialog", { name: "Prototipo de agente" });
    expect(dialog).toHaveTextContent("El chat de Antigravity no se puede leer aquí");
    expect(read).not.toHaveBeenCalled();
  });
});
