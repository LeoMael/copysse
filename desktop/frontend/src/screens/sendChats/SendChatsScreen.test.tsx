import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import type { Session } from "../../bridge/types";
import { renderWithBridge } from "../../test/render";
import { selectOption } from "../../test/ui";
import { SendChatsScreen } from "./SendChatsScreen";

const render = () => renderWithBridge(<SendChatsScreen tool="claude" onNavigate={() => {}} />);

describe("Llevar conversaciones: una pantalla", () => {
  it("lista con casillas + qué incluir + ruta ya puesta → Crear archivo → listo", async () => {
    const { user, bridge } = render();
    const exp = vi.spyOn(bridge, "StartExport");
    const list = await screen.findByRole("list", { name: "Conversaciones" });
    expect(within(list).getByText("abierta ahora")).toBeInTheDocument();
    expect(within(list).getAllByText(/hace|ayer|ahora|dentro/).length).toBeGreaterThan(0);
    expect(within(list).queryByText(/1a2b3c4d/)).toBeNull();
    expect(screen.getByText("1 sesión con formato desconocido se omitió.")).toBeInTheDocument();
    const createBtn = screen.getByRole("button", { name: "Crear archivo" });
    expect(createBtn).toBeDisabled();
    await user.click(within(list).getByRole("checkbox", { name: /Arreglar tests de pagos/ }));
    await user.click(screen.getByRole("checkbox", { name: "Memoria del proyecto" }));
    const out = "/home/mael/copysse/claude-personal-2026-11-14.copysse";
    expect(await screen.findByDisplayValue(out)).toBeInTheDocument();
    expect(screen.getByText("1 conversación marcada")).toBeInTheDocument();
    await user.click(createBtn);
    expect(exp).toHaveBeenCalledWith({ tool: "claude", account: "personal", ids: ["1a2b3c4d-0000-4000-8000-000000000002"], project: "",
      withMemory: true, withCheckpoints: false, out });
    const dialog = await screen.findByRole("dialog", { name: "Llevar conversaciones" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    const done = await screen.findByRole("region", { name: "Terminado" });
    expect(done).toHaveTextContent("1 conversación lista para llevar");
    expect(done).toHaveTextContent("Abre copysse → Traer conversaciones.");
  });

  it("buscar filtra tras una pausa (sin perder lo marcado); el título se pinta como texto", async () => {
    const { user } = render();
    const list = await screen.findByRole("list", { name: "Conversaciones" });
    expect(within(list).getByText("Refactor del router <b>no es HTML</b>")).toBeInTheDocument();
    await user.click(within(list).getByRole("checkbox", { name: /Migrar el login/ }));
    await user.type(screen.getByRole("searchbox", { name: "Buscar" }), "pagos");
    await waitFor(() => expect(within(list).queryByText("Migrar el login a OAuth")).toBeNull());
    expect(within(list).getAllByRole("checkbox")).toHaveLength(1);
    await user.clear(screen.getByRole("searchbox", { name: "Buscar" }));
    expect(await within(list).findByRole("checkbox", { name: /Migrar el login/ })).toBeChecked();
  });

  it("filtrar por proyecto lo pasa al archivo; «Marcar todas» marca las visibles", async () => {
    const { user, bridge } = render();
    const exp = vi.spyOn(bridge, "StartExport");
    await screen.findByRole("list", { name: "Conversaciones" });
    await selectOption(user, "Proyecto", /^web/);
    await user.click(screen.getByRole("checkbox", { name: "Marcar todas (2)" }));
    expect(screen.getByText("2 conversaciones marcadas")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Crear archivo" }));
    expect(exp).toHaveBeenCalledWith(expect.objectContaining({ project: "/home/mael/proyectos/web", ids: [
      "1a2b3c4d-0000-4000-8000-000000000003", "1a2b3c4d-0000-4000-8000-000000000004"] }));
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
