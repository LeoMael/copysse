import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { HandoffScreen } from "./HandoffScreen";

type User = ReturnType<typeof renderWithBridge>["user"];
const API = "/home/mael/proyectos/api";
const WEB = "/home/mael/proyectos/web";
const NO_CLI = /copysse (handoff|auth|server|account)|--[a-z]|git status/;

const section = (name: RegExp) => screen.getByRole("region", { name });
const passButton = () => within(screen.getByRole("group", { name: "Acciones" })).getByRole("button", { name: "Pasar el trabajo al servidor" });

async function answer(user: User, dialog: HTMLElement, danger = false) {
  if (danger) await user.click(await within(dialog).findByRole("checkbox", { name: "Entiendo el riesgo" }));
  await user.click(await within(dialog).findByRole("button", { name: danger ? "Sí, continuar" : "Sí" }));
}

describe("Pasar el trabajo al servidor: el asistente", () => {
  it("elige solo el proyecto y la conversación más reciente que no está abierta, y ofrece subir copysse si allí es antiguo", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const { user } = renderWithBridge(<HandoffScreen onNavigate={() => {}} />, bridge);
    const install = vi.spyOn(bridge, "StartInstallCopysse");
    expect(await screen.findByRole("heading", { level: 1, name: "Pasar el trabajo al servidor" })).toBeInTheDocument();
    expect(await screen.findByRole("radio", { name: /^api/ })).toBeChecked();
    const open = screen.getByRole("radio", { name: /Migrar el login a OAuth.*Abierta ahora/ });
    expect(open).toBeDisabled();
    expect(open).toHaveAccessibleName(/Ciérrala cuando termine su respuesta/);
    expect(screen.getByRole("radio", { name: /Arreglar tests de pagos/ })).toBeChecked();
    expect(section(/^Servidor/)).toHaveTextContent("copysse entra como copysse@vps.example.com");
    const checks = section(/^Comprobación/);
    const fix = await within(checks).findByRole("button", { name: /Subir copysse: copysse del servidor es antiguo/ });
    expect(passButton()).toBeDisabled();
    expect(screen.getByRole("group", { name: "Acciones" })).toHaveTextContent("Al servidor le falta algo");
    expect(document.body).not.toHaveTextContent(NO_CLI);
    await user.click(fix);
    expect(install).toHaveBeenCalledWith("vps");
    const dialog = await screen.findByRole("dialog", { name: "Comprobación del servidor" });
    expect(await within(dialog).findByText(/¿subir este copysse/)).toBeInTheDocument();
    await answer(user, dialog);
    expect(await within(dialog).findByText(/copysse subido al servidor/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    expect(await screen.findByText("Antes verás lo que se lleva y lo confirmarás.")).toBeInTheDocument();
    expect(within(checks).queryByRole("button", { name: /Subir copysse/ })).not.toBeInTheDocument();
    expect(passButton()).toBeEnabled();
  });

  it("con un archivo con secretos: el plan, la confirmación normal y la de peligro; el éxito da el comando para ver el agente", async () => {
    const bridge = createMockBridge({ delayMs: 0, copysseReady: true });
    const { user } = renderWithBridge(<HandoffScreen onNavigate={() => {}} />, bridge);
    const start = vi.spyOn(bridge, "StartHandoff");
    const files = await screen.findByRole("region", { name: /^Archivos extra/ });
    const left = await within(files).findByRole("group", { name: "Lo que no se lleva" });
    expect(left).toHaveTextContent("2 archivos no se llevan (ignorados o con secretos)");
    expect(within(left).queryByRole("button", { name: "Añadir .env" })).not.toBeInTheDocument();
    await user.click(within(left).getByRole("button", { name: "Ver cuáles" }));
    await user.click(within(left).getByRole("button", { name: "Añadir .env" }));
    expect(files).toHaveTextContent(/Se llevan también/);
    expect(await within(files).findByText("1 archivo no se lleva (ignorados o con secretos)")).toBeInTheDocument();
    expect(document.body).not.toHaveTextContent(NO_CLI);
    expect(within(files).getByRole("button", { name: "Quitar .env" })).toBeInTheDocument();
    await screen.findByText("Antes verás lo que se lleva y lo confirmarás.");
    await user.click(passButton());
    expect(start).toHaveBeenCalledWith({ server: "vps", tool: "claude", account: "personal", project: API, chat: "1a2b3c4d-0000-4000-8000-000000000002",
      remoteAccount: "", auth: "auto", snapshot: "", history: false, files: [`${API}/.env`], replace: false });
    const dialog = await screen.findByRole("dialog", { name: "Pasar el trabajo al servidor" });
    expect(await within(dialog).findByText(/Se llevan también \(suelen tener secretos\): \.env/)).toBeInTheDocument();
    await answer(user, dialog);
    expect(await within(dialog).findByText(/suelen tener secretos \(claves, contraseñas\)/)).toBeInTheDocument();
    expect(within(dialog).getByRole("button", { name: "Sí, continuar" })).toBeDisabled();
    await answer(user, dialog, true);
    expect(await screen.findByRole("heading", { name: "El trabajo sigue en vps" })).toBeInTheDocument();
    expect(screen.getByRole("group", { name: "Comando para ver el agente" }))
      .toHaveTextContent(/^ssh -a -x -o ClearAllForwardings=yes .* -- copysse@vps\.example\.com tmux -L copysse attach -t copysse-claude-api-4be2a1/);
    expect(screen.getByRole("button", { name: "Copiar comando para ver el agente" })).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "Y ahora" })).toHaveTextContent(/Inicio → Trabajando en tu servidor → Traer de vuelta/);
  });

  it("si el proyecto ya está en el servidor, pide reemplazarlo y lo confirma como peligro", async () => {
    const bridge = createMockBridge({ delayMs: 0, copysseReady: true });
    const { user } = renderWithBridge(<HandoffScreen onNavigate={() => {}} />, bridge);
    await user.click(await screen.findByRole("radio", { name: new RegExp(`^web.*${WEB}`) }));
    expect(await screen.findByText(/ya hay un traspaso de este proyecto en el servidor/)).toBeInTheDocument();
    expect(screen.getByRole("group", { name: "Acciones" })).toHaveTextContent("tráelo de vuelta o reemplázalo");
    expect(passButton()).toBeDisabled();
    await user.click(screen.getByRole("checkbox", { name: "Reemplazar el trabajo que hay allí" }));
    await screen.findByText("Antes verás lo que se lleva y lo confirmarás.");
    await user.click(passButton());
    const dialog = await screen.findByRole("dialog", { name: "Pasar el trabajo al servidor" });
    await answer(user, dialog);
    expect(await within(dialog).findByText(/¿Reemplazarlo\?/)).toBeInTheDocument();
    await answer(user, dialog, true);
    expect(await screen.findByRole("heading", { name: "El trabajo sigue en vps" })).toBeInTheDocument();
  });

  it("sin llave guardada no ofrece llevarla, y la foto se puede cambiar al árbol entero", async () => {
    const bridge = createMockBridge({ delayMs: 0, copysseReady: true });
    const { user } = renderWithBridge(<HandoffScreen onNavigate={() => {}} />, bridge);
    const preview = vi.spyOn(bridge, "HandoffPreview");
    const token = await screen.findByRole("radio", { name: /Llevar mi llave de acceso/ });
    expect(token).toHaveAccessibleName(/no tiene llave guardada aquí/);
    await screen.findByText("Antes verás lo que se lleva y lo confirmarás.");
    await user.click(screen.getByRole("radio", { name: /^El árbol entero/ }));
    await user.click(screen.getByRole("radio", { name: /^Iniciaré sesión yo allí/ }));
    expect(preview).toHaveBeenLastCalledWith(expect.objectContaining({ snapshot: "rsync", auth: "none" }));
  });

  it("la historia de la rama va apagada; marcarla la lleva en la petición, y sin git no se ofrece", async () => {
    const bridge = createMockBridge({ delayMs: 0, copysseReady: true });
    const { user } = renderWithBridge(<HandoffScreen onNavigate={() => {}} />, bridge);
    const preview = vi.spyOn(bridge, "HandoffPreview");
    const history = await screen.findByRole("checkbox", { name: "Llevar también la historia de la rama" });
    expect(history).not.toBeChecked();
    await user.click(history);
    await screen.findByText("Antes verás lo que se lleva y lo confirmarás.");
    expect(preview).toHaveBeenLastCalledWith(expect.objectContaining({ history: true }));
    await user.click(screen.getByRole("radio", { name: /^El árbol entero/ }));
    expect(screen.queryByRole("checkbox", { name: "Llevar también la historia de la rama" })).not.toBeInTheDocument();
    expect(preview).toHaveBeenLastCalledWith(expect.objectContaining({ snapshot: "rsync", history: false }));
  });

  it("sin servidor, lleva a conectarlo", async () => {
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<HandoffScreen onNavigate={onNavigate} />, createMockBridge({ delayMs: 0, noServer: true }));
    await user.click(await screen.findByRole("button", { name: "Conectar un servidor" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "server", flow: "connect" });
    expect(passButton()).toBeDisabled();
  });

  it.each(["shared", "unknown", "sudo"] as const)("con un usuario que no es dedicado (%s): avisa y lo pregunta como confirmación normal", async (serverUser) => {
    const bridge = createMockBridge({ delayMs: 0, copysseReady: true, serverUser });
    const { user } = renderWithBridge(<HandoffScreen onNavigate={() => {}} />, bridge);
    await screen.findByText("Antes verás lo que se lleva y lo confirmarás.");
    const server = section(/^Servidor/);
    expect(server).toHaveTextContent("El agente podrá leer todo lo de este usuario (llaves, otros proyectos)");
    expect(server).toHaveTextContent(/mael@vps\.example\.com no consta en el servidor como usuario dedicado/);
    const danger = within(section(/^Comprobación/)).queryByText(/PELIGRO: el usuario mael puede hacerse root/);
    if (serverUser === "sudo") expect(danger).toBeInTheDocument();
    else expect(danger).toBeNull();
    expect(document.body).not.toHaveTextContent(NO_CLI);
    expect(passButton()).toBeEnabled();
    await user.click(passButton());
    const dialog = await screen.findByRole("dialog", { name: "Pasar el trabajo al servidor" });
    expect(await within(dialog).findByText(/^! El agente podrá leer todo lo de este usuario/)).toBeInTheDocument();
    await answer(user, dialog);
    expect(await within(dialog).findByText(/con un usuario que no es dedicado, y podrá leer/)).toBeInTheDocument();
    expect(within(dialog).queryByRole("checkbox", { name: "Entiendo el riesgo" })).toBeNull();
    await answer(user, dialog);
    expect(await screen.findByRole("heading", { name: "El trabajo sigue en vps" })).toBeInTheDocument();
  });

  it("con el usuario dedicado no hay aviso", async () => {
    renderWithBridge(<HandoffScreen onNavigate={() => {}} />, createMockBridge({ delayMs: 0, copysseReady: true }));
    await screen.findByText("Antes verás lo que se lleva y lo confirmarás.");
    expect(document.body).not.toHaveTextContent(/podrá leer todo lo de/);
  });
});
