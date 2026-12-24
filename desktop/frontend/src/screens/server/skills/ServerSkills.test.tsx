import { screen, waitFor, within } from "@testing-library/react";
import { createMockBridge } from "../../../bridge/mock";
import { renderWithBridge } from "../../../test/render";
import { ServerNav } from "../../../test/serverNav";

const open = (bridge = createMockBridge({ delayMs: 0 }), onNavigate = vi.fn()) => ({ onNavigate, ...renderWithBridge(<ServerNav start={{ tab: "skills" }} onNavigate={onNavigate} />, bridge) });
const row = async (name: string) => (await screen.findByRole("button", { name: `Ver «${name}»` })).closest("li")!;

describe("Servidor → Skills", () => {
  it("lo subido con su estado frente a este equipo", async () => {
    open();
    expect(await row("traducir")).toHaveTextContent(/Codex.*1 versión.*mael desde macbook/);
    expect(await row("desplegar")).toHaveTextContent("Ejecuta código");
    expect(await row("revisar-pr")).toHaveTextContent("aquí en Claude Code (claude · mael@example.com)");
  });

  it("Ver no instala nada y pide la versión vista", async () => {
    const { user, bridge } = open();
    const show = vi.spyOn(bridge, "ExtRemoteShow");
    const pull = vi.spyOn(bridge, "StartExtPull");
    await user.click(await screen.findByRole("button", { name: "Ver «desplegar»" }));
    const dialog = within(await screen.findByRole("dialog", { name: "desplegar" }));
    expect(await dialog.findByLabelText("Contenido de SKILL.md")).toHaveTextContent("scripts/deploy.sh");
    expect(show).toHaveBeenCalledWith("vps", "personal", "claude:skill:desplegar@14", "");
    expect(pull).not.toHaveBeenCalled();
  });

  it("Bajar a una cuenta elegida, con la versión vista", async () => {
    const { user, bridge } = open();
    const pull = vi.spyOn(bridge, "StartExtPull");
    await user.click(await screen.findByRole("button", { name: "Bajar «traducir»" }));
    await user.click(screen.getByRole("radio", { name: /^Elegir la cuenta/ }));
    await user.click(screen.getByRole("button", { name: "Bajar…" }));
    expect(pull).toHaveBeenCalledWith(expect.objectContaining({ server: "vps", refs: ["codex:skill:traducir@9"], replace: false, all: false, fav: false }));
    expect(pull.mock.calls[0]![0].toTool).not.toBe("");
    await user.click(await screen.findByRole("button", { name: "Sí" }));
    expect(await screen.findByText(/Instalada codex:skill:traducir/)).toBeInTheDocument();
  });

  it("Borrar del servidor es peligro, atado a la versión, y avisa si es la única copia", async () => {
    const { user, bridge } = open();
    const rm = vi.spyOn(bridge, "StartExtRemoteRemove");
    await user.click(await screen.findByRole("button", { name: "Borrar del servidor «traducir»" }));
    expect(rm).toHaveBeenCalledWith({ server: "vps", space: "personal", refs: ["codex:skill:traducir@9"] });
    const risk = within(await screen.findByRole("region", { name: "Acción con riesgo" }));
    expect(risk.getByRole("alert")).toHaveTextContent("Puede ser la única copia");
    await user.click(risk.getByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(screen.getByRole("button", { name: "Sí, continuar" }));
    await user.click(await screen.findByRole("button", { name: "Cerrar" }));
    await waitFor(() => expect(screen.queryByRole("button", { name: "Ver «traducir»" })).toBeNull());
  });

  it("Subir skills abre Llevar; sin servidor propio lo dice", async () => {
    const { user, onNavigate } = open();
    await user.click(await screen.findByRole("button", { name: "Subir skills" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "send", what: "skills", via: "server", space: "personal" });
  });

  it("si el servidor no responde, lo dice", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    bridge.ExtRemoteList = () => Promise.reject({ message: "sin conexión con vps" });
    open(bridge);
    expect(await screen.findByText("sin conexión con vps")).toBeInTheDocument();
  });
});
