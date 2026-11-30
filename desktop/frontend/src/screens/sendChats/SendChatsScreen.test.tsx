import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import type { Session } from "../../bridge/types";
import { renderWithBridge } from "../../test/render";
import { selectOption } from "../../test/ui";
import { SendChatsScreen } from "./SendChatsScreen";

type User = ReturnType<typeof renderWithBridge>["user"];

const render = () => renderWithBridge(<SendChatsScreen tool="claude" onNavigate={() => {}} />);
const actions = () => screen.getByRole("group", { name: "Acciones" });
const next = () => screen.getByRole("button", { name: "Siguiente" });
const OUT_NAME = "claude-personal-2026-11-14.copysse";

async function mark(user: User, title: RegExp) {
  const list = await screen.findByRole("list", { name: "Conversaciones" });
  await user.click(within(list).getByRole("checkbox", { name: title }));
}

describe("Llevar conversaciones: asistente de dos pasos", () => {
  it("paso 1 (lista) → paso 2 (qué incluir y dónde, ya puesto) → «Crear archivo con 1 conversación» → listo", async () => {
    const { user, bridge } = render();
    const exp = vi.spyOn(bridge, "StartExport");
    expect(await screen.findByRole("navigation", { name: "Pasos" })).toHaveTextContent("Paso 1 de 2");
    const list = await screen.findByRole("list", { name: "Conversaciones" });
    expect(within(list).getByText("abierta ahora")).toBeInTheDocument();
    expect(within(list).getAllByText(/hace|ayer|ahora|dentro/).length).toBeGreaterThan(0);
    expect(within(list).queryByText(/1a2b3c4d/)).toBeNull();
    expect(screen.getByText("1 sesión con formato desconocido se omitió.")).toBeInTheDocument();
    expect(screen.getByText("4 conversaciones · 4.6 MB")).toBeInTheDocument();
    expect(next()).toBeDisabled();
    expect(actions()).toHaveTextContent("Marca al menos una conversación.");
    await mark(user, /Arreglar tests de pagos/);
    expect(screen.getByText("1 conversación marcada")).toBeInTheDocument();
    expect(actions()).toHaveTextContent("· 830 KB");
    await user.click(next());

    expect(screen.getByRole("navigation", { name: "Pasos" })).toHaveTextContent("Paso 2 de 2");
    expect(screen.getByRole("heading", { name: "Qué incluir y dónde guardar" })).toHaveFocus();
    expect(screen.getByRole("region", { name: "Lo que vas a llevar" })).toHaveTextContent(/1 conversación · 830 KB.*De mael@example\.com \(principal\) · Claude Code.*Arreglar tests de pagos/);
    await user.click(screen.getByRole("checkbox", { name: "Memoria del proyecto" }));
    expect(await screen.findByText(OUT_NAME)).toBeInTheDocument();
    // Panel lateral (solo en ventanas anchas): lo elegido hasta ahora y los pasos en el otro equipo.
    const aside = screen.getByRole("complementary", { name: "Resumen" });
    expect(aside).toHaveTextContent(/Cuenta.*mael@example\.com \(principal\).*Conversaciones.*1 conversación · 830 KB.*Archivo.*claude-personal-2026-11-14\.copysse/);
    expect(within(aside).getByRole("region", { name: "En el otro equipo" })).toHaveTextContent("Abre copysse → Traer conversaciones.");
    await user.click(screen.getByRole("button", { name: "Crear archivo con 1 conversación" }));
    expect(exp).toHaveBeenCalledWith({ tool: "claude", account: "personal", ids: ["1a2b3c4d-0000-4000-8000-000000000002"], project: "",
      withMemory: true, withCheckpoints: false, out: `/home/mael/copysse/${OUT_NAME}`, share: false });
    const dialog = await screen.findByRole("dialog", { name: "Llevar conversaciones" });
    expect(within(dialog).getByRole("region", { name: "Lo que va a pasar" })).toHaveTextContent("1 sesión");
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    const done = await screen.findByRole("region", { name: "Terminado" });
    expect(done).toHaveTextContent("1 conversación lista para llevar");
    expect(done).toHaveTextContent("Abre copysse → Traer conversaciones.");
    expect(within(done).getByRole("group", { name: "Archivo creado" })).toHaveTextContent(OUT_NAME);
    // Terminado: ya no hay panel lateral (la pantalla de éxito ya dice los pasos); la columna se centra.
    expect(screen.queryByRole("complementary", { name: "Resumen" })).toBeNull();
  });

  it("Atrás y Siguiente conservan lo marcado y lo elegido", async () => {
    const { user } = render();
    await mark(user, /Migrar el login/);
    await mark(user, /Modo oscuro/);
    await user.click(next());
    await user.click(screen.getByRole("checkbox", { name: "Puntos de restauración (checkpoints)" }));
    await user.click(screen.getByRole("button", { name: "Atrás" }));
    expect(screen.getByRole("heading", { name: "Elige las conversaciones" })).toHaveFocus();
    const list = screen.getByRole("list", { name: "Conversaciones" });
    expect(within(list).getByRole("checkbox", { name: /Migrar el login/ })).toBeChecked();
    expect(within(list).getByRole("checkbox", { name: /Modo oscuro/ })).toBeChecked();
    expect(screen.getByText("2 conversaciones marcadas")).toBeInTheDocument();
    await user.click(next());
    expect(screen.getByRole("checkbox", { name: "Puntos de restauración (checkpoints)" })).toBeChecked();
    // «Cambiar» en el resumen también vuelve al paso 1.
    await user.click(within(screen.getByRole("region", { name: "Lo que vas a llevar" })).getByRole("button", { name: "Cambiar" }));
    expect(screen.getByRole("navigation", { name: "Pasos" })).toHaveTextContent("Paso 1 de 2");
  });

  it("«Es para otra persona»: sin memoria ni checkpoints, y la vista previa dice lo que se tapa", async () => {
    const { user, bridge } = render();
    const exp = vi.spyOn(bridge, "StartExport");
    await mark(user, /Migrar el login/);
    await user.click(next());
    const memory = () => screen.getByRole("checkbox", { name: "Memoria del proyecto" });
    await user.click(memory());
    await user.click(screen.getByRole("checkbox", { name: "Es para otra persona" }));
    expect(memory()).toBeDisabled();
    expect(memory()).not.toBeChecked();
    expect(screen.getByRole("checkbox", { name: "Puntos de restauración (checkpoints)" })).toBeDisabled();
    const who = screen.getByRole("region", { name: "Para quién es" });
    expect(who).toHaveTextContent("Podrá leer las conversaciones completas");
    expect(who).toHaveTextContent("copysse tapa lo que reconoce");
    expect(who).toHaveTextContent("Lo que escribas o pegues y lo que salga de comandos viaja tal cual");
    expect(await screen.findByText(OUT_NAME)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Crear archivo con 1 conversación" }));
    expect(exp).toHaveBeenCalledWith(expect.objectContaining({ share: true, withMemory: false, withCheckpoints: false }));
    const plan = within(await screen.findByRole("dialog", { name: "Llevar conversaciones" })).getByRole("region", { name: "Lo que va a pasar" });
    expect(plan).toHaveTextContent("se taparon: 2 registros con tus instrucciones o la memoria, 1 dato de tu cuenta");
    expect(plan).toHaveTextContent("posibles secretos: 1 llave de AWS");
  });

  it("sin marcar, la vista previa avisa de lo que lleva y quitar la marca devuelve lo elegido", async () => {
    const { user } = render();
    await mark(user, /Migrar el login/);
    await user.click(next());
    const share = screen.getByRole("checkbox", { name: "Es para otra persona" });
    await user.click(screen.getByRole("checkbox", { name: "Memoria del proyecto" }));
    await user.click(share);
    await user.click(share);
    expect(screen.getByRole("checkbox", { name: "Memoria del proyecto" })).toBeChecked();
    expect(await screen.findByText(OUT_NAME)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Crear archivo con 1 conversación" }));
    const plan = within(await screen.findByRole("dialog", { name: "Llevar conversaciones" })).getByRole("region", { name: "Lo que va a pasar" });
    expect(plan).toHaveTextContent("marca «Es para otra persona»");
    expect(plan).not.toHaveTextContent("--");
  });

  it("buscar filtra tras una pausa (sin perder lo marcado); el título se pinta como texto", async () => {
    const { user } = render();
    const list = await screen.findByRole("list", { name: "Conversaciones" });
    expect(within(list).getByText("Refactor del router <b>no es HTML</b>")).toBeInTheDocument();
    await user.click(within(list).getByRole("checkbox", { name: /Migrar el login/ }));
    await user.type(screen.getByRole("searchbox", { name: "Buscar" }), "pagos");
    await waitFor(() => expect(within(list).queryByText("Migrar el login a OAuth")).toBeNull());
    expect(within(list).getAllByRole("checkbox")).toHaveLength(1);
    expect(screen.getByText("1 conversación marcada")).toBeInTheDocument();
    await user.clear(screen.getByRole("searchbox", { name: "Buscar" }));
    expect(await within(list).findByRole("checkbox", { name: /Migrar el login/ })).toBeChecked();
  });

  it("«Marcar todas» marca las que se ven sin desmarcar las ocultas; el proyecto pasa al archivo", async () => {
    const { user, bridge } = render();
    const exp = vi.spyOn(bridge, "StartExport");
    await mark(user, /Migrar el login/);
    await selectOption(user, "Proyecto", /^web/);
    const all = () => screen.getByRole("checkbox", { name: "Marcar todas (2)" });
    expect(all()).not.toBeChecked();
    await mark(user, /Modo oscuro/);
    expect(all()).toBePartiallyChecked();
    await user.click(all());
    expect(all()).toBeChecked();
    expect(screen.getByText("3 conversaciones marcadas")).toBeInTheDocument();
    await user.click(all());
    expect(all()).not.toBeChecked();
    expect(screen.getByText("1 conversación marcada")).toBeInTheDocument();
    await user.click(screen.getByRole("checkbox", { name: "Marcar todas (2)" }));
    await user.click(next());
    await user.click(screen.getByRole("button", { name: "Crear archivo con 3 conversaciones" }));
    expect(exp).toHaveBeenCalledWith(expect.objectContaining({ project: "/home/mael/proyectos/web", ids: [
      "7f3c2a10-1b2c-4d5e-8f90-a1b2c3d4e5f6", "1a2b3c4d-0000-4000-8000-000000000003", "1a2b3c4d-0000-4000-8000-000000000004"] }));
  });

  it("sin coincidencias lo dice y «Ver todas» quita el filtro", async () => {
    const { user } = render();
    await screen.findByRole("list", { name: "Conversaciones" });
    await user.type(screen.getByRole("searchbox", { name: "Buscar" }), "zzz");
    expect(await screen.findByText("Ninguna conversación coincide con «zzz».")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Ver todas" }));
    expect(screen.getByRole("searchbox", { name: "Buscar" })).toHaveValue("");
    expect(await screen.findByRole("list", { name: "Conversaciones" })).toBeInTheDocument();
  });

  it("una cuenta sin conversaciones lo explica; mientras carga, un esqueleto con la forma de la lista", async () => {
    const base = createMockBridge({ delayMs: 0 });
    let resolve: (v: { items: Session[]; warnings: [] }) => void = () => {};
    const pending = new Promise<{ items: Session[]; warnings: [] }>((r) => { resolve = r; });
    renderWithBridge(<SendChatsScreen tool="claude" onNavigate={() => {}} />, { ...base, Sessions: () => pending });
    expect(await screen.findByRole("status", { name: "Cargando conversaciones…" })).toBeInTheDocument();
    resolve({ items: [], warnings: [] });
    expect(await screen.findByText("Esta cuenta aún no tiene conversaciones.")).toBeInTheDocument();
    expect(screen.queryByRole("status", { name: "Cargando conversaciones…" })).toBeNull();
    expect(next()).toBeDisabled();
  });

  it("con muchas conversaciones (1000) solo pinta las visibles y al desplazar pinta otras", async () => {
    const base = createMockBridge({ delayMs: 0 });
    const items: Session[] = Array.from({ length: 1000 }, (_, i) => ({ id: `s-${i}`, title: `Conversación ${i}`, cwd: "/p", size: 1000, modTime: "2026-11-01T10:00:00Z", running: false }));
    renderWithBridge(<SendChatsScreen tool="claude" onNavigate={() => {}} />, { ...base, Sessions: async () => ({ items, warnings: [] }) });
    const list = await screen.findByRole("list", { name: "Conversaciones" });
    const rows = within(list).getAllByRole("listitem").length;
    expect(rows).toBeGreaterThan(5);
    expect(rows).toBeLessThan(40);
    expect(screen.getByRole("checkbox", { name: "Marcar todas (1000)" })).toBeInTheDocument();
    const scroller = screen.getByTestId("convo-scroll");
    Object.defineProperty(scroller, "clientHeight", { value: 400, configurable: true });
    fireEvent.scroll(scroller, { target: { scrollTop: 56 * 500 } });
    expect(await within(list).findByText("Conversación 500")).toBeInTheDocument();
    expect(within(list).queryByText("Conversación 0")).toBeNull();
  });
});
