import { screen, waitFor, within } from "@testing-library/react";
import type { LocalChat } from "../../bridge/chatTypes";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { sameEmailBridge } from "../../test/sameEmail";
import { HomeScreen } from "./HomeScreen";

describe("Inicio", () => {
  it("cinco cosas y en este orden: lo que te queda, pide atención, trabajando en tu servidor, seguir lo último y soltar un archivo", async () => {
    renderWithBridge(<HomeScreen onNavigate={() => {}} />);
    await screen.findByRole("group", { name: "web en vps" });
    expect(screen.getAllByRole("region").map((r) => r.getAttribute("aria-label")).filter((l) => !l?.startsWith("Notifications"))).toEqual(["Lo que te queda", "Pide atención", "Trabajando en tu servidor", "Seguir lo último", "Traer un archivo"]);
    expect(screen.getAllByTestId("dropzone")).toHaveLength(1);
  });

  it("lo que pide atención lleva a su sitio; sin nada, lo dice", async () => {
    const onNavigate = vi.fn();
    const { user, unmount } = renderWithBridge(<HomeScreen onNavigate={onNavigate} />);
    await user.click(await screen.findByRole("button", { name: "Ver estado: 2 avisos en vps" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "server", tab: "status" });
    await user.click(await screen.findByRole("button", { name: "Ver cuentas: 2 cuentas sin sesión" }));
    expect(onNavigate).toHaveBeenLastCalledWith({ screen: "manage", tab: "accounts" });
    unmount();
    const ready = createMockBridge({ delayMs: 0, noServer: true, setupReady: true });
    renderWithBridge(<HomeScreen onNavigate={() => {}} />, { ...ready, DoctorChecks: async () => [], Accounts: async () => [] });
    expect(await screen.findByText(/Todo en orden/)).toBeInTheDocument();
  });

  it("cada trabajo del servidor con su estado, el comando para verlo y «Traer de vuelta»", async () => {
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<HomeScreen onNavigate={onNavigate} />);
    const web = within(await screen.findByRole("region", { name: "Trabajando en tu servidor" })).getByRole("group", { name: "web en vps" });
    expect(web).toHaveTextContent(/«Refactor del router».*En marcha.*en marcha desde hace 2 h · 5 archivos cambiados.*última actividad hace 3 minutos/);
    expect(within(web).getByRole("button", { name: "Copiar comando para verlo" })).toBeInTheDocument();
    await user.click(within(web).getByRole("button", { name: "Traer de vuelta web" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "server", tab: "sessions", handoff: "h-20261126-0830-9f2e" });
  });

  it("uno ya traído que dejó el servidor como estaba (kept) lo dice y se puede traer otra vez", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const list = await bridge.HandoffStatus();
    renderWithBridge(<HomeScreen onNavigate={() => {}} />, { ...bridge, HandoffStatus: async () => list.map((h) => (h.project === "movil" ? { ...h, kept: true } : h)) });
    const movil = await screen.findByRole("group", { name: "movil en vps" });
    expect(movil).toHaveTextContent(/Ya lo trajiste, pero el servidor se quedó como estaba.*tráelo otra vez para traer lo nuevo y limpiarlo/);
    expect(within(movil).getByRole("button", { name: "Traer de vuelta movil" })).toBeInTheDocument();
  });

  it("sin trabajos ofrece pasar uno; sin servidor no sale; si no se pudo mirar, lo dice", async () => {
    const onNavigate = vi.fn();
    const idle = renderWithBridge(<HomeScreen onNavigate={onNavigate} />, createMockBridge({ delayMs: 0, noHandoffs: true }));
    await idle.user.click(await screen.findByRole("button", { name: "Pasar un trabajo" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "server", tab: "sessions", handoff: "new" });
    idle.unmount();
    const none = renderWithBridge(<HomeScreen onNavigate={() => {}} />, createMockBridge({ delayMs: 0, noHandoffs: true, noServer: true }));
    await screen.findByRole("button", { name: /^Ver cuentas/ });
    expect(screen.queryByRole("region", { name: "Trabajando en tu servidor" })).toBeNull();
    none.unmount();
    const bridge = createMockBridge({ delayMs: 0 });
    renderWithBridge(<HomeScreen onNavigate={() => {}} />, { ...bridge, HandoffStatus: () => Promise.reject({ message: "no se pudo leer el estado" }) });
    expect(await screen.findByText(/No se pudo mirar el trabajo que tienes en el servidor: no se pudo leer el estado/)).toBeInTheDocument();
  });

  it("seguir lo último: su estado, copiar el comando, enviar y pasar al servidor con ella ya elegida", async () => {
    const onNavigate = vi.fn();
    const { user, bridge } = renderWithBridge(<HomeScreen onNavigate={onNavigate} />);
    const [last] = (await bridge.ChatsList({ tool: "", account: "", project: "", open: false, sort: "", olderThanDays: 0 })).chats.filter((c) => c.state === "idle" && c.tool === "claude");
    const from = { tool: last!.tool, account: last!.account, chats: [last!.id] };
    const region = within(await screen.findByRole("region", { name: "Seguir lo último" }));
    await user.click(await region.findByRole("button", { name: `Enviar «${last!.title}»` }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "send", what: "chats", ...from });
    await user.click(await region.findByRole("button", { name: `Pasar «${last!.title}» al servidor` }));
    expect(onNavigate).toHaveBeenLastCalledWith({ screen: "server", tab: "sessions", handoff: "new", ...from });
    expect(region.getAllByRole("button", { name: "Copiar comando" }).length).toBeGreaterThan(0);
  });

  it("con varias cuentas de una herramienta, cada conversación dice la suya por su comando, aunque compartan correo", async () => {
    renderWithBridge(<HomeScreen onNavigate={() => {}} />, sameEmailBridge());
    const region = within(await screen.findByRole("region", { name: "Seguir lo último" }));
    expect((await region.findAllByText("claude", { selector: "code" })).length).toBeGreaterThan(0);
    expect(region.getAllByText("claude-trabajo", { selector: "code" }).length).toBeGreaterThan(0);
  });

  it("de una traspasada no copia el comando sin avisar antes; al cerrar el aviso, el foco vuelve", async () => {
    const onNavigate = vi.fn();
    const mock = createMockBridge({ delayMs: 0 });
    const list = await mock.ChatsList({ tool: "", account: "", project: "", open: false, sort: "", olderThanDays: 0 });
    const chat: LocalChat = { ...list.chats[0]!, title: "La traspasada", state: "handed_off", open: null, resume: "claude --resume x", handoff: { id: "h-1", server: "vps" } };
    const { user } = renderWithBridge(<HomeScreen onNavigate={onNavigate} />, { ...mock, ChatsList: async () => ({ ...list, chats: [chat] }) });
    const region = within(await screen.findByRole("region", { name: "Seguir lo último" }));
    const opener = await region.findByRole("button", { name: "Continuar «La traspasada»" });
    expect(region.queryByRole("button", { name: "Copiar comando" })).toBeNull();
    expect(screen.queryByText("claude --resume x")).toBeNull();
    await user.click(opener);
    const dialog = within(await screen.findByRole("dialog", { name: "Continuar la conversación" }));
    expect(dialog.getByText(/las dos partes se separan/)).toBeInTheDocument();
    expect(dialog.getByText("claude --resume x")).toBeInTheDocument();
    await user.keyboard("{Escape}");
    await waitFor(() => expect(opener).toHaveFocus());
    await user.click(opener);
    await user.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "Traer el trabajo de vuelta…" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "server", tab: "sessions", handoff: "h-1" });
  });
});
