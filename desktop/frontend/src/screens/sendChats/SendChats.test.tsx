import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import type { Session } from "../../bridge/types";
import { renderWithBridge } from "../../test/render";
import { selectOption } from "../../test/ui";
import { SendScreen } from "../send/SendScreen";

type User = ReturnType<typeof renderWithBridge>["user"];

const render = () => renderWithBridge(<SendScreen what="chats" via="file" tool="claude" onNavigate={() => {}} />);
const actions = () => screen.getByRole("group", { name: "Acciones" });
const create = () => screen.getByRole("button", { name: /^Crear archivo/ });
const OUT_NAME = "claude-personal-2026-11-14.copysse";

async function mark(user: User, title: RegExp) {
  const list = await screen.findByRole("list", { name: "Conversaciones" });
  await user.click(within(list).getByRole("checkbox", { name: title }));
}

describe("Llevar → Conversaciones", () => {
  it("cuáles → qué incluir y dónde (ya puesto) → «Crear archivo con 1 conversación» → listo", async () => {
    const { user, bridge } = render();
    const exp = vi.spyOn(bridge, "StartExport");
    const list = await screen.findByRole("list", { name: "Conversaciones" });
    expect(within(list).getByText("abierta ahora")).toBeInTheDocument();
    expect(within(list).getAllByText(/hace|ayer|ahora|dentro/).length).toBeGreaterThan(0);
    expect(within(list).queryByText(/1a2b3c4d/)).toBeNull();
    expect(screen.getByText("1 sesión con formato desconocido se omitió.")).toBeInTheDocument();
    expect(screen.getByText("4 conversaciones · 4.6 MB")).toBeInTheDocument();
    expect(create()).toBeDisabled();
    expect(screen.getByRole("region", { name: "Dónde se guarda, paso 5, pendiente" })).toBeInTheDocument();
    expect(actions()).toHaveTextContent("Marca al menos una conversación.");
    await mark(user, /Arreglar tests de pagos/);
    expect(screen.getByText("1 conversación marcada")).toBeInTheDocument();
    expect(actions()).toHaveTextContent("· 830 KB");

    expect(screen.getByRole("region", { name: "Cuáles, paso 3, hecho" })).toBeInTheDocument();
    await user.click(screen.getByRole("checkbox", { name: "Memoria del proyecto" }));
    expect(await screen.findByText(OUT_NAME)).toBeInTheDocument();
    // Panel lateral (solo en ventanas anchas): lo elegido hasta ahora y los pasos en el otro equipo.
    const aside = screen.getByRole("complementary", { name: "Resumen" });
    expect(aside).toHaveTextContent(/Cuenta.*mael@example\.com \(principal\).*Conversaciones.*1 conversación · 830 KB.*Archivo.*claude-personal-2026-11-14\.copysse/);
    expect(within(aside).getByRole("region", { name: "En el otro equipo" })).toHaveTextContent("Abre copysse → Traer → De un archivo.");
    await user.click(screen.getByRole("button", { name: "Crear archivo con 1 conversación" }));
    expect(exp).toHaveBeenCalledWith({ tool: "claude", account: "personal", ids: ["1a2b3c4d-0000-4000-8000-000000000002"], project: "",
      withMemory: true, withCheckpoints: false, out: `/home/mael/copysse/${OUT_NAME}`, share: false });
    const dialog = await screen.findByRole("dialog", { name: "Llevar conversaciones" });
    expect(within(dialog).getByRole("region", { name: "Lo que va a pasar" })).toHaveTextContent("1 sesión");
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    const done = await screen.findByRole("region", { name: "Terminado" });
    expect(done).toHaveTextContent("1 conversación lista para llevar");
    expect(done).toHaveTextContent("Abre copysse → Traer → De un archivo.");
    expect(within(done).getByRole("group", { name: "Archivo creado" })).toHaveTextContent(OUT_NAME);
    // Terminado: ya no hay panel lateral (la pantalla de éxito ya dice los pasos); la columna se centra.
    expect(screen.queryByRole("complementary", { name: "Resumen" })).toBeNull();
  });

  it("plegar, abrir y cambiar de destino conservan lo marcado", async () => {
    const { user } = render();
    await mark(user, /Migrar el login/);
    await mark(user, /Modo oscuro/);
    await user.click(screen.getByRole("checkbox", { name: "Puntos de restauración (checkpoints)" }));
    await user.click(screen.getByRole("button", { name: "Hecho (Cuáles)" }));
    expect(screen.getByRole("region", { name: /^Cuáles/ })).toHaveTextContent(/2 conversaciones · .*Migrar el login a OAuth/);
    expect(screen.queryByRole("list", { name: "Conversaciones" })).toBeNull();
    const dest = screen.getByRole("radiogroup", { name: "A dónde llevarlo" });
    const server = within(dest).getByRole("radio", { name: /^Mi servidor \(vps\)/ });
    await user.click(server);
    expect(server).toHaveFocus(); // «Qué» y «A dónde» no se vuelven a montar: el foco no se pierde
    expect(await screen.findByRole("button", { name: "Subir 2 conversaciones a vps" })).toBeEnabled();
    await user.click(within(dest).getByRole("radio", { name: /^Archivo/ }));
    expect(screen.getByRole("checkbox", { name: "Puntos de restauración (checkpoints)" })).toBeChecked();
    expect(screen.getByRole("button", { name: "Crear archivo con 2 conversaciones" })).toBeInTheDocument();
  });

  it("a mi servidor: sube las marcadas, sin frase, y el éxito dice cómo traerlas", async () => {
    const { user, bridge } = renderWithBridge(<SendScreen what="chats" tool="claude" onNavigate={() => {}} />);
    const push = vi.spyOn(bridge, "StartPush");
    await mark(user, /Migrar el login/);
    expect(screen.getByRole("radio", { name: /^Mi servidor \(vps\).*Recomendado/ })).toBeChecked();
    await user.click(screen.getByRole("button", { name: "Subir 1 conversación a vps" }));
    expect(push).toHaveBeenCalledWith({ server: "vps", team: "", space: "personal", tool: "claude", account: "personal", ids: ["7f3c2a10-1b2c-4d5e-8f90-a1b2c3d4e5f6"], withMemory: false });
    await user.click(await within(await screen.findByRole("dialog", { name: "Subir a vps" })).findByRole("button", { name: "Sí" }));
    const done = await screen.findByRole("region", { name: "Terminado" });
    expect(done).toHaveTextContent("1 conversación subida a vps");
    expect(done).toHaveTextContent("Traer → De mi servidor");
    expect(screen.queryByRole("radiogroup", { name: "A dónde llevarlo" })).toBeNull();
  });

  it("a un grupo: antes de subir se ve lo que verá", async () => {
    const { user, bridge } = renderWithBridge(<SendScreen what="chats" tool="claude" onNavigate={() => {}} />);
    const preview = vi.spyOn(bridge, "HubPushPreview");
    await mark(user, /Migrar el login/);
    await user.click(await screen.findByRole("button", { name: "Grupo acme" }));
    await user.click(screen.getByRole("button", { name: "Subir 1 conversación al grupo acme" }));
    expect(await screen.findByRole("dialog", { name: "Compartir con el grupo acme" })).toBeInTheDocument();
    expect(preview).toHaveBeenCalledWith(expect.objectContaining({ team: "acme", server: "vps-acme" }));
  });

  it("llegar con una ya elegida (Enviar en Gestión o Inicio): sale marcada y plegada", async () => {
    renderWithBridge(<SendScreen what="chats" via="file" tool="claude" account="personal" chats={["1a2b3c4d-0000-4000-8000-000000000002"]} onNavigate={() => {}} />);
    expect(await screen.findByRole("region", { name: "Cuáles, paso 3, hecho" })).toHaveTextContent(/1 conversación · 830 KB.*Arreglar tests de pagos/);
    expect(screen.getByRole("button", { name: "Cambiar (Cuáles)" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Crear archivo con 1 conversación" })).toBeInTheDocument();
  });

  it("«Es para otra persona»: sin memoria ni checkpoints, y la vista previa dice lo que se tapa", async () => {
    const { user, bridge } = render();
    const exp = vi.spyOn(bridge, "StartExport");
    await mark(user, /Migrar el login/);
    const memory = () => screen.getByRole("checkbox", { name: "Memoria del proyecto" });
    await user.click(memory());
    await user.click(screen.getByRole("checkbox", { name: "Es para otra persona" }));
    expect(memory()).toBeDisabled();
    expect(memory()).not.toBeChecked();
    expect(screen.getByRole("checkbox", { name: "Puntos de restauración (checkpoints)" })).toBeDisabled();
    const who = screen.getByRole("region", { name: /^Para quién es/ });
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
    renderWithBridge(<SendScreen what="chats" via="file" tool="claude" onNavigate={() => {}} />, { ...base, Sessions: () => pending });
    expect(await screen.findByRole("status", { name: "Cargando conversaciones…" })).toBeInTheDocument();
    resolve({ items: [], warnings: [] });
    expect(await screen.findByText("Esta cuenta aún no tiene conversaciones.")).toBeInTheDocument();
    expect(screen.queryByRole("status", { name: "Cargando conversaciones…" })).toBeNull();
    expect(create()).toBeDisabled();
  });

  it("con muchas conversaciones (1000) solo pinta las visibles y al desplazar pinta otras", async () => {
    const base = createMockBridge({ delayMs: 0 });
    const items: Session[] = Array.from({ length: 1000 }, (_, i) => ({ id: `s-${i}`, title: `Conversación ${i}`, cwd: "/p", size: 1000, modTime: "2026-11-01T10:00:00Z", running: false }));
    renderWithBridge(<SendScreen what="chats" via="file" tool="claude" onNavigate={() => {}} />, { ...base, Sessions: async () => ({ items, warnings: [] }) });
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
