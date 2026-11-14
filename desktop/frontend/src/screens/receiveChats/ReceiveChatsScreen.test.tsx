import { fireEvent, screen, within } from "@testing-library/react";
import { renderWithBridge } from "../../test/render";
import { ReceiveChatsScreen } from "./ReceiveChatsScreen";

const drop = (name: string) => fireEvent.drop(screen.getByTestId("dropzone"), { dataTransfer: { files: [new File(["x"], name)] } });
const bring = () => screen.findByRole("button", { name: "Traer conversaciones" });

describe("Traer conversaciones: soltar → resumen → Traer", () => {
  it("resumen, carpeta ya puesta (cambiable), opciones plegadas y listo con el comando para continuar", async () => {
    const { user, bridge } = renderWithBridge(<ReceiveChatsScreen tool="claude" onNavigate={() => {}} />);
    const imp = vi.spyOn(bridge, "StartImport");
    await user.click(screen.getByRole("button", { name: "Elegir archivo…" }));
    const summary = await screen.findByRole("region", { name: "Contenido del archivo" });
    expect(summary).toHaveTextContent(/2 conversaciones de Claude Code/);
    expect(summary).toHaveTextContent("sobremesa-mael");
    expect(screen.getByRole("status", { name: "Carpeta de destino" })).toHaveTextContent("La misma que en el otro equipo");
    await user.click(screen.getByRole("button", { name: "Cambiar…" }));
    expect(await screen.findByRole("status", { name: "Carpeta de destino" })).toHaveTextContent("/home/mael/proyectos/api");
    expect(screen.getByRole("checkbox", { name: /checkpoints/ })).toBeDisabled();
    expect(screen.getByRole("checkbox", { name: "Aplicar la memoria del proyecto" })).toBeChecked();
    expect(screen.getByRole("button", { name: "Opciones avanzadas" })).toHaveAttribute("aria-expanded", "false");
    await user.click(await bring());
    expect(imp).toHaveBeenCalledWith(expect.objectContaining({ destCwd: "/home/mael/proyectos/api", withMemory: true, withCheckpoints: false, tool: "" }));
    const dialog = await screen.findByRole("dialog", { name: "Traer conversaciones" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    const done = await screen.findByRole("region", { name: "Terminado" });
    expect(done).toHaveTextContent("pégalo en una terminal");
    const resume = within(done).getByRole("region", { name: "Comandos para retomar" });
    await user.click(within(resume).getAllByRole("button", { name: "Copiar" })[0]!);
    expect(await navigator.clipboard.readText()).toMatch(/claude --resume /);
  });

  it("opciones avanzadas: solo simular cambia el botón y no trae nada", async () => {
    const { user, bridge } = renderWithBridge(<ReceiveChatsScreen tool="claude" onNavigate={() => {}} />);
    const imp = vi.spyOn(bridge, "StartImport");
    await user.click(screen.getByRole("button", { name: "Elegir archivo…" }));
    await user.click(await screen.findByRole("button", { name: "Opciones avanzadas" }));
    await user.click(screen.getByRole("checkbox", { name: "Solo simular (no escribe nada)" }));
    await user.click(screen.getByRole("button", { name: "Simular" }));
    expect(imp).toHaveBeenCalledWith(expect.objectContaining({ dryRun: true, destCwd: "" }));
  });

  it("destino del paquete: la pregunta de peligro llega antes del plan", async () => {
    const { user } = renderWithBridge(<ReceiveChatsScreen tool="claude" onNavigate={() => {}} />);
    drop("sesiones-otro-equipo.copysse");
    await user.click(await bring());
    const dialog = await screen.findByRole("dialog", { name: "Traer conversaciones" });
    expect(await within(dialog).findByText(/El destino viene del paquete/)).toBeInTheDocument();
    expect(within(dialog).queryByRole("region", { name: "Plan" })).toBeNull();
    expect(within(dialog).getByRole("button", { name: "Sí, continuar" })).toBeDisabled();
  });

  it("fallo parcial: lo hecho, el error y la carpeta de respaldo", async () => {
    const { user } = renderWithBridge(<ReceiveChatsScreen tool="claude" onNavigate={() => {}} />);
    drop("lote-parcial.copysse");
    await user.click(await bring());
    const dialog = await screen.findByRole("dialog", { name: "Traer conversaciones" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    expect(await within(dialog).findByText("No se completó")).toBeInTheDocument();
    expect(within(dialog).getByText(/permiso denegado/)).toBeInTheDocument();
    expect(within(dialog).getByText(/Respaldo de lo anterior en/)).toBeInTheDocument();
  });

  it("un archivo dañado no deja traer y explica qué hacer", async () => {
    renderWithBridge(<ReceiveChatsScreen tool="claude" onNavigate={() => {}} />);
    drop("paquete-roto.copysse");
    expect(await screen.findByRole("alert")).toHaveTextContent(/dañado.*Qué hacer/);
    expect(screen.queryByRole("button", { name: "Traer conversaciones" })).toBeNull();
  });

  it("un archivo de cuenta: lo dice y pide la frase de paso aquí mismo", async () => {
    renderWithBridge(<ReceiveChatsScreen tool="claude" onNavigate={() => {}} />);
    drop("claude-personal-token-2026-11-12.copysse-auth");
    expect(await screen.findByRole("status", { name: "Otro tipo de archivo" })).toHaveTextContent("Este archivo contiene una cuenta, no conversaciones.");
    expect(await screen.findByLabelText("Frase de paso")).toHaveAttribute("type", "password");
  });
});
