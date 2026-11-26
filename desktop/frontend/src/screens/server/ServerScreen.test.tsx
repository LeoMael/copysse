import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { expectNowhere } from "../../test/secrets";
import { ServerScreen } from "./ServerScreen";

const SPACE = "frase del espacio muy secreta";
const SUDO = "contraseña-sudo-SECRETA";
type User = ReturnType<typeof renderWithBridge>["user"];

async function typeSpace(user: User, a: string, b = a) {
  await user.type(screen.getByLabelText("Frase de tu espacio"), a);
  await user.type(screen.getByLabelText("Repite la frase de tu espacio"), b);
}

describe("Mi servidor: preparar el usuario dedicado y ver su estado", () => {
  it("sin servidor: el asistente explica el usuario dedicado y lo que falta, sin pedir nada todavía", async () => {
    const bridge = createMockBridge({ delayMs: 0, noServer: true });
    const { user } = renderWithBridge(<ServerScreen onNavigate={() => {}} />, bridge);
    const setup = vi.spyOn(bridge, "StartServerSetup");
    expect(await screen.findByRole("heading", { level: 1, name: "Preparar mi servidor" })).toBeInTheDocument();
    const what = screen.getByRole("region", { name: "Qué hará copysse, paso 2, hecho" });
    expect(what).toHaveTextContent(/sin contraseña y sin sudo/);
    expect(what).toHaveTextContent(/Tu usuario administrador se usa una sola vez/);
    expect(what).toHaveTextContent(/nunca la acepta por ti/);
    const bar = screen.getByRole("group", { name: "Acciones" });
    expect(bar).toHaveTextContent("Escribe dónde está tu servidor.");
    await user.click(within(bar).getByRole("button", { name: "Preparar mi servidor" }));
    expect(screen.getByText(/Escríbelo como usuario@equipo/)).toBeInTheDocument();
    await user.type(screen.getByLabelText("Administrador del servidor (usuario@equipo)"), "mael@vps.example.com");
    expect(what).toHaveTextContent("copysse@vps.example.com");
    await typeSpace(user, SPACE, "otra frase distinta");
    await user.click(within(bar).getByRole("button", { name: "Preparar mi servidor" }));
    expect(screen.getByRole("alert")).toHaveTextContent("Las dos frases de tu espacio no coinciden.");
    expect(setup).not.toHaveBeenCalled();
  });

  it("prepara: confirmación de peligro con «Entiendo el riesgo», la de sudo en un campo de contraseña y el éxito con lo siguiente", async () => {
    const bridge = createMockBridge({ delayMs: 0, noServer: true });
    const { user } = renderWithBridge(<ServerScreen onNavigate={() => {}} />, bridge);
    const setup = vi.spyOn(bridge, "StartServerSetup");
    await user.type(await screen.findByLabelText("Administrador del servidor (usuario@equipo)"), "mael@vps.example.com");
    await typeSpace(user, SPACE);
    await user.click(screen.getByRole("button", { name: "Preparar mi servidor" }));
    expect(setup).toHaveBeenCalledWith({ admin: "mael@vps.example.com", name: "", user: "", default: false, team: "", member: "", memberKey: "",
      removeMember: "" }, SPACE);
    const dialog = await screen.findByRole("dialog", { name: "Preparar mi servidor" });
    expect(await within(dialog).findByText(/Orden como root/)).toBeInTheDocument();
    const yes = await within(dialog).findByRole("button", { name: "Sí, continuar" });
    expect(yes).toBeDisabled();
    expect(within(dialog).getByRole("button", { name: "No" })).toHaveFocus();
    await user.click(within(dialog).getByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(yes);
    const sudo = await within(dialog).findByLabelText(/Contraseña de sudo del administrador/);
    expect(sudo).toHaveAttribute("type", "password");
    await user.type(sudo, SUDO);
    await user.click(within(dialog).getByRole("button", { name: "Enviar" }));
    expect(await screen.findByRole("heading", { name: "Tu servidor está listo" })).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "Terminado" })).toHaveTextContent(/copysse entra en vps como copysse@vps\.example\.com, sin contraseña ni sudo/);
    expect(screen.getByRole("region", { name: "Y ahora" })).toHaveTextContent(/la misma frase de tu espacio/);
    expectNowhere(SPACE);
    expectNowhere(SUDO);
    await user.click(screen.getByRole("button", { name: "Ver mi servidor" }));
    expect(await screen.findByRole("heading", { level: 1, name: "Mi servidor" })).toBeInTheDocument();
  });

  it("un servidor ya preparado: «Ya creé el usuario de copysse» lo conecta sin administrador", async () => {
    const bridge = createMockBridge({ delayMs: 0, noServer: true });
    const { user } = renderWithBridge(<ServerScreen onNavigate={() => {}} />, bridge);
    const add = vi.spyOn(bridge, "StartServerAdd");
    await user.click(await screen.findByRole("button", { name: "Opciones avanzadas" }));
    await user.click(screen.getByRole("checkbox", { name: "Ya creé el usuario de copysse en el servidor" }));
    expect(screen.queryByRole("region", { name: /Qué hará copysse/ })).toBeNull();
    await user.type(screen.getByLabelText("Usuario de copysse en el servidor (usuario@equipo)"), "copysse@casa.lan");
    await typeSpace(user, SPACE);
    await user.click(screen.getByRole("button", { name: "Conectar mi servidor" }));
    expect(add).toHaveBeenCalledWith("casa", "copysse@casa.lan", SPACE);
    expect(await screen.findByRole("heading", { name: "Tu servidor está listo" })).toBeInTheDocument();
  });

  it("con servidor: su estado como Diagnóstico, el arreglo de permisos con su confirmación y lo que se puede hacer", async () => {
    const onNavigate = vi.fn();
    const { user, bridge } = renderWithBridge(<ServerScreen onNavigate={onNavigate} />);
    const check = vi.spyOn(bridge, "StartServerCheck");
    expect(await screen.findByRole("heading", { level: 2, name: /^vps/ })).toBeInTheDocument();
    expect(screen.getByText("copysse@vps.example.com")).toBeInTheDocument();
    // Los servidores de un grupo (copysse-<grupo>) no son tuyos: van en Grupo, no aquí.
    expect(screen.queryByRole("group", { name: "Servidor" })).toBeNull();
    expect(screen.queryByText(/vps-acme|copysse-acme/)).toBeNull();
    const state = screen.getByRole("region", { name: "Estado del servidor" });
    expect(await within(state).findByRole("status")).toHaveTextContent("2 avisos que revisar.");
    const attention = within(state).getByRole("region", { name: "Requiere atención" });
    await user.click(within(attention).getByRole("button", { name: /^Corregir permisos: .*permisos abiertos/ }));
    expect(check).toHaveBeenCalledWith("vps");
    const dialog = await screen.findByRole("dialog", { name: "Revisar el servidor" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    expect(await within(dialog).findByText("✓ Permisos del almacén corregidos.")).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    expect(await within(state).findByRole("status")).toHaveTextContent("1 aviso que revisar.");
    await user.click(screen.getByRole("button", { name: /^Compartir mi sesión por el servidor/ }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "sendAccount", via: "server" });
  });

  it("quitarlo con «Borrar también…» pide la confirmación de peligro; sin servidores vuelve el asistente", async () => {
    const { user, bridge } = renderWithBridge(<ServerScreen onNavigate={() => {}} />);
    const remove = vi.spyOn(bridge, "StartServerRemove");
    await user.click(await screen.findByRole("button", { name: "Quitar vps de este equipo…" }));
    const options = await screen.findByRole("dialog", { name: "Quitar vps de este equipo" });
    await user.click(within(options).getByRole("checkbox", { name: "Borrar también todo lo que hay en el servidor" }));
    await user.click(within(options).getByRole("button", { name: "Continuar…" }));
    expect(remove).toHaveBeenCalledWith("vps", true);
    const dialog = await screen.findByRole("dialog", { name: "Quitar el servidor" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    const yes = await within(dialog).findByRole("button", { name: "Sí, continuar" });
    await user.click(within(dialog).getByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(yes);
    expect(await screen.findByRole("heading", { level: 1, name: "Preparar mi servidor" })).toBeInTheDocument();
    expect(await screen.findByText("Quitado vps de este equipo.")).toBeInTheDocument();
  });
});
