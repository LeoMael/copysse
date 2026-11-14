import { fireEvent, screen, within } from "@testing-library/react";
import { renderWithBridge } from "../../test/render";
import { ReceiveChatsWizard } from "./ReceiveChatsWizard";

type User = ReturnType<typeof renderWithBridge>["user"];
const next = (user: User) => user.click(screen.getByRole("button", { name: /Siguiente/ }));

function drop(name: string) {
  fireEvent.drop(screen.getByTestId("dropzone"), { dataTransfer: { files: [new File(["x"], name)] } });
}

async function toConfirm(user: User) {
  await next(user);
  expect(await screen.findByRole("region", { name: "Contenido del archivo" })).toBeInTheDocument();
  await next(user);
  await next(user);
  await next(user);
  return screen.findByRole("button", { name: "Traer conversaciones" });
}

describe("Asistente D: traer conversaciones", () => {
  it("archivo → resumen → proyecto → opciones → confirmar → listo con el comando para continuar", async () => {
    const { user, bridge } = renderWithBridge(<ReceiveChatsWizard tool="claude" onNavigate={() => {}} />);
    const imp = vi.spyOn(bridge, "StartImport");
    await user.click(screen.getByRole("button", { name: "Elegir archivo…" }));
    await screen.findByText("sesiones-claude-2026-11-12.copysse");
    await next(user);
    const summary = await screen.findByRole("region", { name: "Contenido del archivo" });
    expect(summary).toHaveTextContent(/2 conversaciones de Claude Code/);
    expect(summary).toHaveTextContent("sobremesa-mael");
    await next(user);
    expect(screen.getByText(/Cada conversación recuerda en qué carpeta/)).toBeInTheDocument();
    await user.click(screen.getByRole("radio", { name: /Está en otra carpeta/ }));
    expect(screen.getByRole("button", { name: /Siguiente/ })).toBeDisabled();
    await user.click(screen.getByRole("button", { name: /Elegir…/ }));
    await next(user);
    expect(screen.getByRole("checkbox", { name: /checkpoints/ })).toBeDisabled();
    expect(screen.getByText("Opciones avanzadas").closest("details")).not.toHaveAttribute("open");
    await user.click(screen.getByRole("checkbox", { name: "Aplicar la memoria del proyecto" }));
    await next(user);
    await user.click(await screen.findByRole("button", { name: "Traer conversaciones" }));
    expect(imp).toHaveBeenCalledWith(expect.objectContaining({ destCwd: "/home/mael/proyectos/api", withMemory: true, withCheckpoints: false, tool: "" }));
    const dialog = await screen.findByRole("dialog", { name: "Traer conversaciones" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    const done = await screen.findByRole("region", { name: "Terminado" });
    expect(done).toHaveTextContent("pégalo en una terminal");
    const resume = within(done).getByRole("region", { name: "Comandos para retomar" });
    await user.click(within(resume).getAllByRole("button", { name: "Copiar" })[0]!);
    expect(await navigator.clipboard.readText()).toMatch(/claude --resume /);
  });

  it("destino del paquete: la pregunta de peligro llega antes del plan", async () => {
    const { user } = renderWithBridge(<ReceiveChatsWizard tool="claude" onNavigate={() => {}} />);
    drop("sesiones-otro-equipo.copysse");
    await screen.findByText("sesiones-otro-equipo.copysse");
    await user.click(await toConfirm(user));
    const dialog = await screen.findByRole("dialog", { name: "Traer conversaciones" });
    expect(await within(dialog).findByText(/El destino viene del paquete/)).toBeInTheDocument();
    expect(within(dialog).queryByRole("region", { name: "Plan" })).toBeNull();
    expect(within(dialog).getByRole("button", { name: "Sí, continuar" })).toBeDisabled();
  });

  it("fallo parcial: lo hecho, el error y la carpeta de respaldo", async () => {
    const { user } = renderWithBridge(<ReceiveChatsWizard tool="claude" onNavigate={() => {}} />);
    drop("lote-parcial.copysse");
    await screen.findByText("lote-parcial.copysse");
    await user.click(await toConfirm(user));
    const dialog = await screen.findByRole("dialog", { name: "Traer conversaciones" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    expect(await within(dialog).findByText("No se completó")).toBeInTheDocument();
    expect(within(dialog).getByText(/permiso denegado/)).toBeInTheDocument();
    expect(within(dialog).getByText(/Respaldo de lo anterior en/)).toBeInTheDocument();
  });

  it("un archivo dañado no deja seguir y explica qué hacer", async () => {
    const { user } = renderWithBridge(<ReceiveChatsWizard tool="claude" onNavigate={() => {}} />);
    drop("paquete-roto.copysse");
    await screen.findByText("paquete-roto.copysse");
    await next(user);
    expect(await screen.findByRole("alert")).toHaveTextContent(/dañado.*Qué hacer/);
    expect(screen.getByRole("button", { name: /Siguiente/ })).toBeDisabled();
  });
});
