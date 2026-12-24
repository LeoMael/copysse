import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { expectNowhere } from "../../test/secrets";
import { ServerNav } from "../../test/serverNav";

const PASSWORD = "contraseña-del-servidor-SECRETA";
const picker = (state: string) => screen.findByRole("button", { name: `Servidor vps, ${state}: cambiar u opciones` });

describe("Servidor: cuál se mira y su resumen", () => {
  it("abre en el resumen: workspaces con su candado, sesiones, cuentas, lo suelto, grupos y estado", async () => {
    const { user } = renderWithBridge(<ServerNav />, createMockBridge({ delayMs: 0, manySpaces: true }));
    const spaces = await screen.findByRole("region", { name: "Workspaces" });
    expect(within(spaces).getAllByRole("listitem").map((r) => r.textContent)).toEqual([
      expect.stringMatching(/^personal6 conversaciones · \d+ skills/), expect.stringMatching(/^notas2 conversaciones.*sin cifrar$/), expect.stringMatching(/^trabajo.*Abrir con tu frase…$/)]);
    expect(screen.getByRole("region", { name: "Suelto" })).toHaveTextContent("2 cosas");
    expect(screen.getByRole("region", { name: "Grupos" })).toHaveTextContent("acme");
    expect(screen.getByRole("region", { name: "Estado" })).toHaveTextContent("copysse entra como copysse, un usuario solo para él.");
    expect(await picker("Conectado")).toBeInTheDocument();
    await user.click(within(spaces).getByRole("button", { name: "Abrir «trabajo» con tu frase" }));
    const ask = await screen.findByRole("dialog", { name: "Abrir «trabajo»" });
    await user.type(within(ask).getByLabelText("Frase del workspace"), "una frase bien larga");
    await user.click(within(ask).getByRole("button", { name: "Abrir" }));
    await user.click(await screen.findByRole("button", { name: "Cerrar" }));
    expect(screen.queryByRole("button", { name: "Abrir «trabajo» con tu frase" })).toBeNull();
    expectNowhere("una frase bien larga");
    await user.click(screen.getByRole("button", { name: "Ver sesiones" }));
    expect(screen.getByRole("tab", { name: "Sesiones" })).toHaveAttribute("aria-selected", "true");
  });

  it("lo que no se pudo mirar se dice en su parte y no oculta lo demás", async () => {
    const base = createMockBridge({ delayMs: 0 });
    const s = await base.ServerSummary("vps");
    renderWithBridge(<ServerNav />, { ...base, ServerSummary: async () => ({ ...s, sessions: null, errors: { sessions: "falta tmux" } }) });
    expect(await screen.findByRole("region", { name: "Sesiones" })).toHaveTextContent("No se pudo mirar: falta tmux");
    expect(screen.getByRole("region", { name: "Workspaces" })).toHaveTextContent("personal");
  });

  it("si pide la contraseña, se escribe ahí mismo y se ofrece no volver a pedirla", async () => {
    const { user, bridge } = renderWithBridge(<ServerNav />, createMockBridge({ delayMs: 0, asksPassword: true }));
    const start = vi.spyOn(bridge, "StartServerConnect");
    expect(await picker("Pide contraseña")).toBeInTheDocument();
    const form = screen.getByRole("form", { name: "Entrar en vps" });
    await user.type(within(form).getByLabelText("Contraseña del servidor"), PASSWORD);
    await user.click(within(form).getByRole("button", { name: "Entrar" }));
    expect(start).toHaveBeenCalledWith({ name: "vps", target: "", port: 0, identity: "" }, PASSWORD);
    expect(await picker("Conectado")).toBeInTheDocument();
    expect(await screen.findByRole("region", { name: "Workspaces" })).toHaveTextContent("personal");
    expect(screen.queryByRole("form", { name: "Entrar en vps" })).toBeNull();
    expectNowhere(PASSWORD);
    await user.click(screen.getByRole("button", { name: "Ahora no" }));
    expect(screen.queryByText("No volver a pedir la contraseña")).toBeNull();
  });

  it("sin conexión lo dice", async () => {
    renderWithBridge(<ServerNav />, { ...createMockBridge({ delayMs: 0 }), ServerSummary: () => Promise.reject({ message: "vps no responde" }) });
    expect(await picker("Sin conexión")).toBeInTheDocument();
    expect(screen.getByRole("alert")).toHaveTextContent("vps no responde");
  });

  it("desconectar no vuelve a entrar solo; olvidar pregunta por las llaves y lo quita de la lista", async () => {
    const { user, bridge } = renderWithBridge(<ServerNav />, createMockBridge({ delayMs: 0, noTeams: true }));
    const close = vi.spyOn(bridge, "ServerDisconnect");
    const summary = vi.spyOn(bridge, "ServerSummary");
    await user.click(await picker("Conectado"));
    await user.click(await screen.findByRole("menuitem", { name: "Desconectar" }));
    expect(await screen.findByText("Desconectado de vps.")).toBeInTheDocument();
    expect(close).toHaveBeenCalledWith("vps");
    expect(screen.queryByRole("tablist")).toBeNull();
    const before = summary.mock.calls.length;
    await user.click(screen.getByRole("button", { name: "Volver a conectar" }));
    expect(await screen.findByRole("region", { name: "Workspaces" })).toBeInTheDocument();
    await vi.waitFor(() => expect(summary.mock.calls.length).toBeGreaterThan(before));
    await user.click(await picker("Conectado"));
    await user.click(await screen.findByRole("menuitem", { name: "Olvidar…" }));
    const dialog = await screen.findByRole("dialog", { name: "Olvidar el servidor" });
    await user.click(await within(dialog).findByRole("radio", { name: /^Conservarlas/ }));
    await user.click(within(dialog).getByRole("button", { name: "Continuar" }));
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    await user.click(await within(dialog).findByRole("button", { name: "Cerrar" }));
    expect(await screen.findByText("Aún no has conectado ningún servidor.")).toBeInTheDocument();
  });
});
