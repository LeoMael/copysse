import { screen, within } from "@testing-library/react";
import { renderWithBridge } from "../../test/render";
import { SendChatsWizard } from "./SendChatsWizard";

describe("Asistente C: llevar conversaciones", () => {
  it("origen → conversaciones → qué incluir → dónde guardar → listo", async () => {
    const { user, bridge } = renderWithBridge(<SendChatsWizard tool="claude" onNavigate={() => {}} />);
    const exp = vi.spyOn(bridge, "StartExport");
    expect(screen.getByRole("radio", { name: /Todos los proyectos/ })).toBeChecked();
    await user.click(await screen.findByRole("button", { name: /Siguiente/ }));

    const list = await screen.findByRole("list", { name: "Conversaciones" });
    expect(within(list).getByText("abierta ahora")).toBeInTheDocument();
    expect(within(list).getAllByText(/hace|ayer|ahora|dentro/).length).toBeGreaterThan(0);
    expect(within(list).queryByText(/1a2b3c4d/)).toBeNull();
    expect(screen.getByRole("button", { name: /Siguiente/ })).toBeDisabled();
    await user.type(screen.getByRole("searchbox", { name: "Buscar" }), "pagos");
    await user.click(within(list).getByRole("checkbox", { name: /Arreglar tests de pagos/ }));
    await user.click(screen.getByRole("button", { name: /Siguiente/ }));

    expect(await screen.findByText(/Permiten volver atrás los cambios/)).toBeInTheDocument();
    await user.click(screen.getByRole("checkbox", { name: "Memoria del proyecto" }));
    await user.click(screen.getByRole("button", { name: /Siguiente/ }));

    const out = "/home/mael/copysse/claude-personal-2026-11-14.copysse";
    expect(await screen.findByDisplayValue(out)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Crear el archivo" }));
    expect(exp).toHaveBeenCalledWith({ tool: "claude", account: "personal", ids: ["1a2b3c4d-0000-4000-8000-000000000002"], project: "",
      withMemory: true, withCheckpoints: false, out });
    const dialog = await screen.findByRole("dialog", { name: "Llevar conversaciones" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    const done = await screen.findByRole("region", { name: "Terminado" });
    expect(done).toHaveTextContent("1 conversación lista para llevar");
    expect(done).toHaveTextContent("Abre copysse → Traer conversaciones.");
  });

  it("Atrás conserva la selección", async () => {
    const { user } = renderWithBridge(<SendChatsWizard tool="claude" onNavigate={() => {}} />);
    await user.click(await screen.findByRole("button", { name: /Siguiente/ }));
    await user.click(await screen.findByRole("checkbox", { name: /Migrar el login/ }));
    await user.click(screen.getByRole("button", { name: /Siguiente/ }));
    await user.click(screen.getByRole("button", { name: /Atrás/ }));
    expect(await screen.findByRole("checkbox", { name: /Migrar el login/ })).toBeChecked();
  });
});
