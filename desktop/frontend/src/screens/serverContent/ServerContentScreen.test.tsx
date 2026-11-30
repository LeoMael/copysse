import { screen, within } from "@testing-library/react";
import type { Bridge } from "../../bridge/api";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { ServerContentScreen } from "./ServerContentScreen";

const open = (bridge?: Bridge, onNavigate = vi.fn()) => ({ onNavigate, ...renderWithBridge(<ServerContentScreen onNavigate={onNavigate} />, bridge) });
const stored = () => screen.findByRole("region", { name: "Guardado allí" });
const own = () => screen.findByRole("list", { name: "Guardado en Tu espacio personal" });
const row = (list: HTMLElement, title: string) => within(list).getAllByRole("listitem").find((r) => r.textContent?.includes(title))!;

describe("En tu servidor: los dos bloques", () => {
  it("«Trabajando allí» con las tarjetas de Inicio y «Guardado allí» por espacio, sin lo que solo está aquí", async () => {
    const { user, onNavigate } = open();
    const working = await screen.findByRole("region", { name: "Trabajando allí" });
    const web = within(working).getByRole("group", { name: "web en vps" });
    expect(web).toHaveTextContent("en marcha desde hace 2 h · 5 archivos cambiados");
    await user.click(within(web).getByRole("button", { name: "Traer de vuelta web" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "handoff", handoff: "h-20261126-0830-9f2e" });
    const block = await stored();
    expect(within(block).getByRole("region", { name: "Tu espacio personal" })).toHaveTextContent("6 conversaciones · ");
    expect(within(block).getByRole("region", { name: "Grupo acme" })).toHaveTextContent(/Diseñar la API de pagos.*por ana desde portatil/);
    expect(block).not.toHaveTextContent("Modo oscuro y variables CSS");
    expect(block).not.toHaveTextContent(/copysse |--/);
  });

  it("cada conversación: título, herramienta, proyecto, versión, tamaño, fecha, quién y desde qué equipo, y su estado", async () => {
    open();
    const r = row(await own(), "Refactor del router");
    expect(r).toHaveTextContent(/Claude Code · proyecto web · 3 versiones · 3\.6 MB/);
    expect(r).toHaveTextContent(/Subida .+ \(.*\d{4}.*\) por mael desde macbook/);
    expect(r).toHaveTextContent("Se separaron: se guardará como copia aparte");
    const ok = row(await own(), "Arreglar tests de pagos");
    expect(ok).toHaveTextContent("Al día");
    expect(within(ok).queryByRole("button", { name: /^Traer/ })).toBeNull();
    expect(within(ok).getByRole("button", { name: "Borrar del servidor «Arreglar tests de pagos»" })).toBeEnabled();
  });

  it("el error de un bloque no oculta los demás", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const content = await bridge.ServerShow("vps");
    const spaces = content.spaces.map((s) => (s.team ? s : { ...s, chats: [], error: "no existe en el servidor" }));
    open({ ...bridge, ServerShow: async () => ({ ...content, working: { handoffs: [], error: "no se pudo conectar" }, spaces }) });
    const working = await screen.findByRole("region", { name: "Trabajando allí" });
    expect(within(working).getByRole("alert")).toHaveTextContent("No se pudo mirar el trabajo: no se pudo conectar");
    expect(working).not.toHaveTextContent("Ahora no hay ningún trabajo");
    expect(within(screen.getByRole("region", { name: "Tu espacio personal" })).getByRole("alert")).toHaveTextContent("No se pudo leer: no existe en el servidor");
    expect(within(screen.getByRole("region", { name: "Grupo diseno" })).getByRole("alert")).toHaveTextContent("ve a Grupo → Unirme");
    expect(screen.getByRole("list", { name: "Guardado en Grupo acme" })).toHaveTextContent("Diseñar la API de pagos");
  });

  it("una que no se pudo comparar lo dice y no se ofrece traerla", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const content = await bridge.ServerShow("vps");
    content.spaces[0]!.chats[1] = { ...content.spaces[0]!.chats[1]!, status: "unknown", statusLabel: "No se pudo comparar con este equipo", localAccount: "" };
    open({ ...bridge, ServerShow: async () => content });
    const r = row(await own(), "Revisar el despliegue en producción");
    expect(r).toHaveTextContent("No se pudo comparar con este equipo");
    expect(within(r).queryByRole("button", { name: /^Traer/ })).toBeNull();
  });
});

describe("En tu servidor: carga, vacío y sin servidor", () => {
  it("vacío: cada bloque dice qué hacer", async () => {
    const bridge = createMockBridge({ delayMs: 0, noTeams: true, noHandoffs: true });
    const content = await bridge.ServerShow("vps");
    const { user, onNavigate } = open({ ...bridge, ServerShow: async () => ({ ...content, spaces: [{ ...content.spaces[0]!, chats: [], size: 0 }] }) });
    expect(screen.getByRole("status")).toBeInTheDocument();
    await user.click(await screen.findByRole("button", { name: "Pasar el trabajo al servidor" }));
    expect(onNavigate).toHaveBeenLastCalledWith({ screen: "handoff" });
    expect(screen.getByText("Aún no hay nada guardado allí.")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Subir conversaciones" }));
    expect(onNavigate).toHaveBeenLastCalledWith({ screen: "hubChats" });
  });

  it("sin servidor ni grupo lo dice; solo con grupos, no hay «Trabajando allí»", async () => {
    const none = open(createMockBridge({ delayMs: 0, noServer: true, noTeams: true }));
    await none.user.click(await screen.findByRole("button", { name: "Preparar mi servidor" }));
    expect(none.onNavigate).toHaveBeenCalledWith({ screen: "server" });
    none.unmount();
    open(createMockBridge({ delayMs: 0, noServer: true }));
    expect(await screen.findByRole("region", { name: "Grupo acme" })).toBeInTheDocument();
    expect(screen.queryByRole("region", { name: "Trabajando allí" })).toBeNull();
  });

  it("si no se pudo mirar el servidor, el error; «Volver a mirar» lo intenta otra vez", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const show = vi.fn().mockRejectedValueOnce({ message: "hay varios servidores" }).mockImplementation((n: string) => bridge.ServerShow(n));
    const { user } = open({ ...bridge, ServerShow: show });
    expect(await screen.findByRole("alert")).toHaveTextContent("hay varios servidores");
    await user.click(screen.getByRole("button", { name: "Volver a mirar" }));
    expect(await own()).toBeInTheDocument();
    expect(screen.queryByText("hay varios servidores")).toBeNull();
  });

  it("con varios servidores tuyos se elige cuál", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const show = vi.spyOn(bridge, "ServerShow");
    const list = await bridge.Servers();
    const { user } = open({ ...bridge, Servers: async () => [...list, { ...list[0]!, name: "casa", default: false }] });
    await own();
    await user.click(screen.getByRole("button", { name: "casa" }));
    expect(show).toHaveBeenLastCalledWith("casa");
  });
});

describe("En tu servidor: traer, ver versiones y borrar", () => {
  it("traer: la pide a su cuenta y su espacio, y el éxito da el comando para continuar", async () => {
    const { user, bridge } = open();
    const pull = vi.spyOn(bridge, "StartPull");
    await user.click(within(await own()).getByRole("button", { name: "Traer «Refactor del router»" }));
    expect(pull).toHaveBeenCalledWith({ server: "vps", team: "", tool: "claude", account: "personal", ids: ["1a2b3c4d-0000-4000-8000-000000000003"], cwd: "" });
    const dialog = await screen.findByRole("dialog", { name: "Traer del servidor" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    expect(await screen.findByRole("heading", { name: "Conversaciones listas en este equipo" })).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Volver a En tu servidor" }));
    expect(row(await own(), "Refactor del router")).toHaveTextContent("Al día");
  });

  it("las versiones guardadas, la última primero", async () => {
    const { user, bridge } = open();
    const versions = vi.spyOn(bridge, "ServerChatVersions");
    await user.click(within(await own()).getByRole("button", { name: "Ver versiones de «Refactor del router»" }));
    const dialog = await screen.findByRole("dialog", { name: "Versiones guardadas" });
    const items = within(await within(dialog).findByRole("list", { name: "Versiones" })).getAllByRole("listitem");
    expect(items.map((i) => i.textContent)).toEqual([expect.stringMatching(/^La última.*mael desde macbook.*con la memoria/), expect.stringMatching(/^Anterior/), expect.stringMatching(/^Anterior/)]);
    expect(versions).toHaveBeenCalledWith({ server: "vps", team: "", tool: "claude", id: "1a2b3c4d-0000-4000-8000-000000000003" });
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("borrar la que no está aquí avisa fuerte de que puede ser la única copia; Enter y Escape no confirman", async () => {
    const { user, bridge } = open();
    const remove = vi.spyOn(bridge, "StartChatRemove");
    await user.click(within(await own()).getByRole("button", { name: "Borrar del servidor «Revisar el despliegue en producción»" }));
    expect(remove).toHaveBeenCalledWith({ server: "vps", team: "", ids: ["claude:5d6e7f80-0000-4000-8000-00000000aa01"] });
    const dialog = await screen.findByRole("dialog", { name: "Borrar del servidor" });
    const warning = await within(dialog).findByRole("alert");
    expect(warning).toHaveTextContent(/Puede ser la única copia.*Revisar el despliegue en producción.*se pierde para siempre/);
    expect(within(dialog).getByRole("group", { name: "Qué se borra" })).toHaveTextContent(/La copia de este equipo, si la hay, no se toca/);
    expect(within(dialog).getByRole("button", { name: "Sí, continuar" })).toBeDisabled();
    await user.keyboard("{Escape}");
    expect(await within(dialog).findByText(/Respondiste que no/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    expect(row(await own(), "Revisar el despliegue en producción")).toBeTruthy();
  });

  it("borrar una que está aquí: deja de estar allí y lo de aquí pasa a «Solo aquí»", async () => {
    const { user, bridge } = open();
    await user.click(within(await own()).getByRole("button", { name: "Borrar del servidor «Arreglar tests de pagos»" }));
    const dialog = await screen.findByRole("dialog", { name: "Borrar del servidor" });
    expect(await within(dialog).findByText("Acción con riesgo")).toBeInTheDocument();
    expect(within(dialog).queryByRole("alert")).toBeNull();
    await user.click(within(dialog).getByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(within(dialog).getByRole("button", { name: "Sí, continuar" }));
    expect(await within(dialog).findByText(/Borrada del servidor .*Arreglar tests de pagos.*Solo aquí/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    expect(await own()).not.toHaveTextContent("Arreglar tests de pagos");
    const list = await bridge.HubList({ server: "vps", tool: "claude", account: "personal", ids: [], cwd: "", team: "" });
    expect(list.chats.find((c) => c.title === "Arreglar tests de pagos")?.status).toBe("local_only");
  });

  it("lo que no se deja borrar (traspasada, o de otra persona del grupo) dice por qué, sin órdenes de la terminal", async () => {
    const { user } = open();
    await user.click(within(await own()).getByRole("button", { name: "Borrar del servidor «Refactor del router»" }));
    const dialog = await screen.findByRole("dialog", { name: "Borrar del servidor" });
    expect(await within(dialog).findByText(/no se borra hasta cerrar ese traspaso\. Ve a Inicio → En el servidor/)).toBeInTheDocument();
    expect(within(dialog).getByText(/Lo de este equipo no se tocó/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    await user.click(screen.getByRole("button", { name: "Borrar del servidor «Diseñar la API de pagos»" }));
    expect(await screen.findByText(/no es solo tuya/)).toBeInTheDocument();
  });
});
