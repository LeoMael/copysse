import { screen, waitFor, within } from "@testing-library/react";
import type { Bridge } from "../../../bridge/api";
import { createMockBridge, type MockOptions } from "../../../bridge/mock";
import { renderWithBridge } from "../../../test/render";
import { ServerScreen } from "../ServerScreen";

const open = (bridge?: Bridge, onNavigate = vi.fn()) => ({ onNavigate, ...renderWithBridge(<ServerScreen tab="sessions" onNavigate={onNavigate} />, bridge) });
const mock = (o: MockOptions = {}) => createMockBridge({ delayMs: 0, ...o });
const card = (name: string) => screen.findByRole("group", { name });

describe("Servidor → Sesiones: los trabajos", () => {
  it("los de cualquier equipo, con su estado; traerlos solo si los pasó este", async () => {
    const { user, onNavigate } = open();
    const web = await card("web en vps");
    expect(web).toHaveTextContent("En marcha");
    expect(web).toHaveTextContent(/Empezó hace 2 horas · 5 archivos cambiados · última actividad hace 3 minutos/);
    expect(web).toHaveTextContent("Lo pasó este equipo");
    await user.click(within(web).getByRole("button", { name: "Traer de vuelta web" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "server", tab: "sessions", handoff: "h-20261126-0830-9f2e" });
    const other = await card("tienda en vps");
    expect(other).toHaveTextContent("Lo pasó mael desde otro-portatil");
    expect(other).toHaveTextContent("Solo se puede traer desde el equipo que lo pasó.");
    expect(within(other).queryByRole("button", { name: /^Traer/ })).toBeNull();
    expect(within(await card("movil en vps")).queryByRole("button", { name: /^Parar/ })).toBeNull();
    await user.click(screen.getByRole("button", { name: "Pasar un trabajo al servidor" }));
    expect(onNavigate).toHaveBeenLastCalledWith({ screen: "server", tab: "sessions", handoff: "new" });
  });

  it("dice si ya se trajo, si falta limpiar o si no se puede leer su estado (entonces no se para)", async () => {
    const bridge = mock();
    const data = await bridge.ServerSessions("vps", false);
    const [web, , other] = data.handoffs;
    open({ ...bridge, ServerSessions: async () => ({ ...data, handoffs: [{ ...web!, kept: true }, { ...web!, id: "h-2", project: "api", returned: true },
      { ...other!, id: "h-3", work: "rota", state: "missing", attach: "", unreadable: true, error: "dañado" }] }) });
    expect(await card("web en vps")).toHaveTextContent(/el servidor se quedó como estaba/);
    expect(await card("api en vps")).toHaveTextContent(/falta limpiar el servidor/);
    const bad = await card("rota en vps");
    expect(bad).toHaveTextContent(/Su estado no se puede leer.*dañado/);
    expect(within(bad).queryByRole("button", { name: /^Parar/ })).toBeNull();
  });

  it("Entrar da la orden para copiar", async () => {
    const { user } = open();
    await user.click(within(await card("tienda en vps")).getByRole("button", { name: "Entrar en tienda" }));
    const dialog = await screen.findByRole("dialog", { name: "Entrar en tienda" });
    expect(within(dialog).getByRole("group", { name: "Orden para entrar" })).toHaveTextContent(/^ssh .*tmux -L copysse attach -t copysse-claude-tienda/);
  });

  it("parar el tuyo es una pregunta; el de otro equipo, de peligro y dice cuál", async () => {
    const { user, bridge } = open();
    const stop = vi.spyOn(bridge, "StartServerSessionStop");
    await user.click(within(await card("web en vps")).getByRole("button", { name: "Parar web" }));
    let dialog = await screen.findByRole("dialog", { name: "Parar en el servidor" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    expect(stop).toHaveBeenLastCalledWith("vps", "h-20261126-0830-9f2e");
    await user.click(await within(dialog).findByRole("button", { name: "Cerrar" }));
    expect(await within(await card("web en vps")).findByText("Terminó")).toBeInTheDocument();
    await user.click(within(await card("tienda en vps")).getByRole("button", { name: "Parar tienda" }));
    dialog = await screen.findByRole("dialog", { name: "Parar en el servidor" });
    expect(await within(dialog).findByRole("group", { name: "Qué se para" })).toHaveTextContent("otro-portatil");
    expect(within(dialog).getByRole("button", { name: "Sí, continuar" })).toBeDisabled();
  });

  it("Ver: el tuyo, con la copia de este equipo; el de otro, si no hay copia, lo dice", async () => {
    const { user } = open();
    await user.click(within(await card("web en vps")).getByRole("button", { name: "Ver web" }));
    let dialog = await screen.findByRole("dialog", { name: "Refactor del router" });
    expect(await within(dialog).findByText(/Esta es la copia de este equipo/)).toBeInTheDocument();
    expect((await within(dialog).findAllByText("Tú")).length).toBeGreaterThan(0);
    await user.keyboard("{Escape}");
    await user.click(within(await card("tienda en vps")).getByRole("button", { name: "Ver tienda" }));
    dialog = await screen.findByRole("dialog", { name: "tienda" });
    expect(await within(dialog).findByText("El chat no se puede leer desde aquí")).toBeInTheDocument();
  });
});

describe("Servidor → Sesiones: lo abierto sin copysse", () => {
  it("una conversación abierta se para con peligro; las cerradas se piden aparte y se borran", async () => {
    const { user, bridge } = open();
    const stop = vi.spyOn(bridge, "StartServerSessionStop");
    const remove = vi.spyOn(bridge, "StartServerSessionRemove");
    const list = () => screen.findByRole("list", { name: "Conversaciones en el servidor" });
    expect(await list()).toHaveTextContent(/Copias de seguridad de la base.*Abierta sin copysse/);
    expect(await list()).not.toHaveTextContent("Actualizar nginx");
    await user.click(screen.getByRole("checkbox", { name: "Ver también las cerradas" }));
    await user.click(await screen.findByRole("button", { name: "Borrar «Actualizar nginx» del servidor" }));
    await user.click(await screen.findByRole("button", { name: "Sí" }));
    expect(remove).toHaveBeenCalledWith("vps", "claude:default:6a7b8c9d-0000-4000-8000-00000000bb02");
    await user.click(await screen.findByRole("button", { name: "Cerrar" }));
    await waitFor(async () => expect(await list()).not.toHaveTextContent("Actualizar nginx"));
    await user.click(screen.getByRole("button", { name: "Parar «Copias de seguridad de la base»" }));
    await user.click(await screen.findByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(screen.getByRole("button", { name: "Sí, continuar" }));
    expect(stop).toHaveBeenCalledWith("vps", "claude:default:6a7b8c9d-0000-4000-8000-00000000bb01");
  });

  it("un proceso suelto se para por su referencia; sin ella, no", async () => {
    const bridge = mock();
    const stop = vi.spyOn(bridge, "StartServerSessionStop");
    const data = await bridge.ServerSessions("vps", false);
    const proc = data.processes[0]!;
    const { user } = open({ ...bridge, ServerSessions: async () => ({ ...data, processes: [proc, { ...proc, pid: 9, ref: "" }] }) });
    const region = await screen.findByRole("region", { name: "Procesos sin copysse" });
    expect(region).toHaveTextContent("No se puede parar desde aquí.");
    await user.click(within(region).getByRole("button", { name: "Parar Codex (proceso 3377)" }));
    expect(stop).toHaveBeenCalledWith("vps", proc.ref);
    expect(await screen.findByRole("button", { name: "Sí, continuar" })).toBeDisabled();
  });
});

describe("Servidor → Sesiones: copysse de allí, errores y vacíos", () => {
  it.each([["no_copysse", "copysse no está en vps", "Instalar copysse"], ["old_copysse", "El copysse de vps es antiguo", "Actualizar copysse"]] as const)("%s: lo dice y lo pone al día", async (missing, title, label) => {
    const { user, bridge } = open(mock({ sessionsMissing: missing }));
    const update = vi.spyOn(bridge, "StartCopysseUpdate");
    expect(await screen.findByText(title)).toBeInTheDocument();
    expect(screen.queryByRole("region", { name: "Conversaciones en el servidor" })).toBeNull();
    expect(screen.queryByRole("alert")).toBeNull();
    await user.click(screen.getByRole("button", { name: label }));
    await user.click(await screen.findByRole("button", { name: "Sí" }));
    expect(update).toHaveBeenCalledWith("vps");
    await user.click(await screen.findByRole("button", { name: "Cerrar" }));
    expect(await screen.findByRole("region", { name: "Conversaciones en el servidor" })).toBeInTheDocument();
    expect(screen.queryByText(title)).toBeNull();
  });

  it("al día no avisa de nada", async () => {
    open(mock({ copysseReady: true }));
    await card("web en vps");
    expect(screen.queryByRole("button", { name: /copysse$/ })).toBeNull();
  });

  it("sin trabajos lo dice; lo que no se pudo mirar no oculta lo demás", async () => {
    const bridge = mock({ noHandoffs: true, copysseReady: true });
    const data = { ...await bridge.ServerSessions("vps", false), handoffs: [] };
    const { unmount } = open({ ...bridge, ServerSessions: async () => data });
    expect(await screen.findByText("Ahora no hay ningún trabajo en el servidor.")).toBeInTheDocument();
    unmount();
    open({ ...bridge, ServerSessions: async () => ({ ...data, handoffsError: "no se pudo conectar" }) });
    expect(await screen.findByRole("alert")).toHaveTextContent("No se pudo mirar el trabajo: no se pudo conectar");
    expect(screen.queryByText("Ahora no hay ningún trabajo en el servidor.")).toBeNull();
    expect(screen.getByText("Copias de seguridad de la base")).toBeInTheDocument();
  });

  it("solo con grupos dice qué falta; sin nada, cómo empezar", async () => {
    const { unmount } = open(mock({ noServer: true }));
    expect(await screen.findByText("Aquí hace falta un servidor tuyo.")).toBeInTheDocument();
    unmount();
    open(mock({ noServer: true, noTeams: true }));
    expect(await screen.findByText("Aún no has conectado ningún servidor.")).toBeInTheDocument();
    expect(screen.queryByRole("tablist")).toBeNull();
  });
});
