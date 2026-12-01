import { fireEvent, screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { ReceiveScreen } from "../receive/ReceiveScreen";

const drop = (name: string) => fireEvent.drop(screen.getByTestId("dropzone"), { dataTransfer: { files: [new File(["x"], name)] } });
const bring = () => screen.findByRole("button", { name: "Traer 2 conversaciones" });
const actions = () => screen.getByRole("group", { name: "Acciones" });

describe("Traer conversaciones: el archivo → su contenido → dónde está el proyecto → Traer", () => {
  it("resumen claro (de dónde, qué trae, íntegro), misma carpeta por defecto, opciones plegadas y listo con el comando para continuar", async () => {
    const { user, bridge } = renderWithBridge(<ReceiveScreen what="chats" tab="file" tool="claude" onNavigate={() => {}} />);
    const imp = vi.spyOn(bridge, "StartImport");
    await user.click(screen.getByRole("button", { name: "Elegir archivo…" }));
    const summary = await screen.findByRole("region", { name: "Contenido del archivo" });
    expect(summary).toHaveTextContent(/Viene de\s*sobremesa-mael \(Linux\)/);
    expect(summary).toHaveTextContent(/2 conversaciones de.*Claude Code · 2\.7 MB/);
    expect(summary).toHaveTextContent("Incluye memoria del proyecto.");
    expect(summary).toHaveTextContent(/Comprobación\s*Paquete íntegro/);
    expect(within(summary).getByRole("list", { name: "Conversaciones del archivo" })).toHaveTextContent("Sesión importada: login OAuth");
    expect(within(screen.getByRole("group", { name: "Archivo elegido" })).getByRole("status")).toHaveTextContent("Conversaciones");
    expect(screen.getByRole("radio", { name: /^En la misma carpeta que en el otro equipo/ })).toBeChecked();
    expect(screen.getByRole("region", { name: /^Dónde está el proyecto en este equipo/ })).toHaveTextContent("copysse corrige las rutas");
    expect(screen.getByRole("checkbox", { name: /checkpoints/ })).toBeDisabled();
    expect(screen.getByRole("checkbox", { name: "Aplicar la memoria del proyecto" })).toBeChecked();
    expect(screen.getByRole("button", { name: "Opciones avanzadas" })).toHaveAttribute("aria-expanded", "false");
    await user.click(await bring());
    expect(imp).toHaveBeenCalledWith(expect.objectContaining({ destCwd: "", withMemory: true, withCheckpoints: false, tool: "" }));
    const dialog = await screen.findByRole("dialog", { name: "Traer conversaciones" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    const done = await screen.findByRole("region", { name: "Terminado" });
    expect(done).toHaveTextContent("pégalo en una terminal");
    const resume = within(done).getByRole("region", { name: "Comandos para retomar" });
    expect(resume).toHaveTextContent("Comandos para continuar (2)");
    await user.click(within(resume).getAllByRole("button", { name: "Copiar" })[0]!);
    expect(await navigator.clipboard.readText()).toMatch(/claude --resume /);
    expect(within(resume).getAllByRole("button", { name: /^Copia(r|do)$/ })[0]).toHaveTextContent("Copiado");
  });

  it("un paquete sin el nombre del equipo (para otra persona) viene de «otro equipo»", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const { user } = renderWithBridge(<ReceiveScreen what="chats" tab="file" tool="claude" onNavigate={() => {}} />,
      { ...bridge, InspectBundle: async (p) => ({ ...(await bridge.InspectBundle(p)), sourceHost: "" }) });
    await user.click(screen.getByRole("button", { name: "Elegir archivo…" }));
    expect(await screen.findByRole("region", { name: "Contenido del archivo" })).toHaveTextContent(/Viene de\s*otro equipo \(Linux\)/);
  });

  it("«En otra carpeta»: hasta elegirla no deja traer y lo dice; después la manda", async () => {
    const { user, bridge } = renderWithBridge(<ReceiveScreen what="chats" tab="file" tool="claude" onNavigate={() => {}} />);
    const imp = vi.spyOn(bridge, "StartImport");
    await user.click(screen.getByRole("button", { name: "Elegir archivo…" }));
    await user.click(await screen.findByRole("radio", { name: /^En otra carpeta/ }));
    expect(screen.getByRole("region", { name: "Dónde está el proyecto en este equipo, paso 3, en curso" })).toBeInTheDocument();
    expect(screen.getByRole("group", { name: "Carpeta del proyecto en este equipo" })).toHaveTextContent("Aún no has elegido ninguna carpeta.");
    expect(await bring()).toBeDisabled();
    expect(actions()).toHaveTextContent("Elige la carpeta del proyecto en este equipo.");
    await user.click(screen.getByRole("button", { name: "Elegir carpeta… (Carpeta del proyecto en este equipo)" }));
    const folder = screen.getByRole("group", { name: "Carpeta del proyecto en este equipo" });
    expect(await within(folder).findByText("api")).toBeInTheDocument();
    expect(folder).toHaveTextContent("en /home/mael/proyectos");
    await user.click(await bring());
    expect(imp).toHaveBeenCalledWith(expect.objectContaining({ destCwd: "/home/mael/proyectos/api" }));
  });

  it("opciones avanzadas: solo simular cambia el botón y no trae nada; «Traer de verdad» conserva lo elegido", async () => {
    const { user, bridge } = renderWithBridge(<ReceiveScreen what="chats" tab="file" tool="claude" onNavigate={() => {}} />);
    const imp = vi.spyOn(bridge, "StartImport");
    await user.click(screen.getByRole("button", { name: "Elegir archivo…" }));
    await user.click(await screen.findByRole("button", { name: "Opciones avanzadas" }));
    await user.click(screen.getByRole("checkbox", { name: "Solo simular (no escribe nada)" }));
    await user.click(screen.getByRole("button", { name: "Simular" }));
    expect(imp).toHaveBeenCalledWith(expect.objectContaining({ dryRun: true, destCwd: "" }));
    expect(await screen.findByText("Simulación terminada: no se escribió nada")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Traer de verdad" }));
    expect(await bring()).toBeEnabled();
    expect(screen.getByRole("checkbox", { name: "Aplicar la memoria del proyecto" })).toBeChecked();
  });

  it("destino del paquete: la pregunta de peligro llega antes del plan", async () => {
    const { user } = renderWithBridge(<ReceiveScreen what="chats" tab="file" tool="claude" onNavigate={() => {}} />);
    drop("sesiones-otro-equipo.copysse");
    await user.click(await bring());
    const dialog = await screen.findByRole("dialog", { name: "Traer conversaciones" });
    expect(await within(dialog).findByText(/El destino viene del paquete/)).toBeInTheDocument();
    expect(within(dialog).getByRole("region", { name: "Acción con riesgo" })).toBeInTheDocument();
    expect(within(dialog).queryByRole("region", { name: "Lo que va a pasar" })).toBeNull();
    expect(within(dialog).getByRole("button", { name: "Sí, continuar" })).toBeDisabled();
    expect(within(dialog).getByRole("button", { name: "No" })).toHaveFocus();
  });

  it("fallo parcial: lo hecho, el error y la carpeta de respaldo", async () => {
    const { user } = renderWithBridge(<ReceiveScreen what="chats" tab="file" tool="claude" onNavigate={() => {}} />);
    drop("lote-parcial.copysse");
    await user.click(await bring());
    const dialog = await screen.findByRole("dialog", { name: "Traer conversaciones" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    expect(await within(dialog).findByText("No se completó")).toBeInTheDocument();
    expect(within(dialog).getByText(/permiso denegado/)).toBeInTheDocument();
    expect(within(dialog).getByText(/Respaldo de lo anterior en/)).toBeInTheDocument();
  });

  it("un archivo dañado no deja traer y explica qué hacer", async () => {
    renderWithBridge(<ReceiveScreen what="chats" tab="file" tool="claude" onNavigate={() => {}} />);
    drop("paquete-roto.copysse");
    expect(await screen.findByRole("alert")).toHaveTextContent(/dañado.*Qué hacer/);
    expect(screen.queryByRole("button", { name: /^Traer \d/ })).toBeNull();
  });

  it("un archivo de cuenta: lo dice y pide la frase de paso aquí mismo", async () => {
    renderWithBridge(<ReceiveScreen what="chats" tab="file" tool="claude" onNavigate={() => {}} />);
    drop("claude-personal-token-2026-11-12.copysse-auth");
    expect(await screen.findByRole("status", { name: "Otro tipo de archivo" })).toHaveTextContent("Este archivo contiene una cuenta, no conversaciones.");
    expect(await screen.findByLabelText("Frase de paso")).toHaveAttribute("type", "password");
  });
});
