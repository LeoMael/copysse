import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../../bridge/mock";
import { renderWithBridge } from "../../../test/render";
import { expectNowhere } from "../../../test/secrets";
import { ServerNav } from "../../../test/serverNav";

const SPACE = "frase del espacio muy secreta";
const SUDO = "contraseña-sudo-SECRETA";
type User = ReturnType<typeof renderWithBridge>["user"];

async function typeSpace(user: User, a: string, b = a) {
  await user.type(screen.getByLabelText("Frase de tu espacio"), a);
  await user.type(screen.getByLabelText("Repite la frase de tu espacio"), b);
}

describe("Servidor: conectar un usuario o preparar el dedicado, y ver su estado", () => {
  it("sin servidor: el asistente explica el usuario dedicado y lo que falta, sin pedir nada todavía", async () => {
    const bridge = createMockBridge({ delayMs: 0, noServer: true });
    const { user } = renderWithBridge(<ServerNav start={{ flow: "setup" }} />, bridge);
    const setup = vi.spyOn(bridge, "StartServerSetup");
    expect(await screen.findByRole("heading", { level: 1, name: "Preparar mi servidor" })).toBeInTheDocument();
    const what = screen.getByRole("region", { name: "Qué hará copysse, paso 3, hecho" });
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
    const { user } = renderWithBridge(<ServerNav start={{ flow: "setup" }} />, bridge);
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
    expect(await screen.findByRole("heading", { level: 1, name: "Servidor: vps" })).toBeInTheDocument();
  });

  it("ofrece las dos opciones al mismo nivel, sin marcar ninguna como la buena para guardar", async () => {
    renderWithBridge(<ServerNav start={{ flow: "setup" }} />, createMockBridge({ delayMs: 0, noServer: true }));
    const group = await screen.findByRole("radiogroup", { name: "Con qué usuario entrará copysse" });
    const [use, create] = within(group).getAllByRole("radio");
    expect(use).toHaveAccessibleName(/^Usar un usuario que ya tengo.*Sin administrador.*el agente podrá leer todo lo de ese usuario/);
    expect(create).toHaveAccessibleName(/^Crear el usuario de copysse \(necesita administrador\).*Es lo recomendado si vas a pasar el trabajo/);
    expect(screen.queryByText(/Ya creé el usuario/)).toBeNull();
  });

  it("«Usar un usuario que ya tengo» lo conecta con su llave, sin administrador, y dice el riesgo de cada cosa", async () => {
    const bridge = createMockBridge({ delayMs: 0, noServer: true });
    const { user } = renderWithBridge(<ServerNav start={{ flow: "setup" }} />, bridge);
    const use = vi.spyOn(bridge, "StartServerUse");
    const setup = vi.spyOn(bridge, "StartServerSetup");
    await user.type(await screen.findByLabelText("Administrador del servidor (usuario@equipo)"), "root@casa.lan");
    await user.click(screen.getByRole("radio", { name: /^Usar un usuario que ya tengo/ }));
    const target = screen.getByLabelText("Tu usuario en el servidor (usuario@equipo)");
    expect(target).toHaveValue("");
    await user.type(target, "mael@casa.lan");
    const what = screen.getByRole("region", { name: /^Qué hará copysse/ });
    expect(what).toHaveTextContent(/Entra como mael@casa\.lan con tu llave ssh, sin administrador/);
    expect(what).toHaveTextContent(/bajo riesgo: van cifradas .* no se ejecuta nada/);
    expect(what).toHaveTextContent(/podría leer todo lo suyo \(llaves, otros proyectos\).*se recomienda el usuario dedicado/);
    expect(what).toHaveTextContent(/lo marcará como peligro/);
    await user.click(screen.getByRole("button", { name: "Opciones avanzadas" }));
    await user.click(screen.getByRole("button", { name: "Elegir…" }));
    expect(await screen.findByDisplayValue("/home/mael/.ssh/vps_ed25519")).toBe(screen.getByLabelText("Tu llave ssh (opcional)"));
    await typeSpace(user, SPACE);
    await user.click(screen.getByRole("button", { name: "Conectar mi servidor" }));
    expect(use).toHaveBeenCalledWith({ name: "casa", target: "mael@casa.lan", identity: "/home/mael/.ssh/vps_ed25519" }, SPACE);
    expect(setup).not.toHaveBeenCalled();
    expect(await screen.findByRole("heading", { name: "Tu servidor está listo" })).toBeInTheDocument();
    const done = screen.getByRole("region", { name: "Terminado" });
    expect(done).toHaveTextContent(/si pasas el trabajo, el agente podrá leer todo lo de ese usuario/);
    expect(done).not.toHaveTextContent(/sin contraseña ni sudo/);
    expectNowhere(SPACE);
  });

  it("con servidor: su estado como Diagnóstico, el arreglo de permisos con su confirmación y añadir otro", async () => {
    const onNavigate = vi.fn();
    const { user, bridge } = renderWithBridge(<ServerNav start={{ tab: "status" }} onNavigate={onNavigate} />);
    const check = vi.spyOn(bridge, "StartServerCheck");
    expect(await screen.findByRole("heading", { level: 2, name: /^vps/ })).toBeInTheDocument();
    expect(screen.getByText("copysse@vps.example.com")).toBeInTheDocument();
    // Los servidores de un grupo (copysse-<grupo>) no son tuyos: van en Grupos, no aquí.
    expect(screen.queryByRole("group", { name: "Qué servidor" })).toBeNull();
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
    await user.click(screen.getByRole("button", { name: "Añadir servidor" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "server", flow: "setup" });
    expect(await screen.findByRole("heading", { level: 1, name: "Preparar mi servidor" })).toBeInTheDocument();
  });

  it("quitarlo con «Borrar también…» pide la confirmación de peligro; sin servidores, cómo empezar", async () => {
    const { user, bridge } = renderWithBridge(<ServerNav start={{ tab: "status" }} />);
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
    expect(await screen.findByText("Aquí hace falta un servidor tuyo.")).toBeInTheDocument();
    expect(await screen.findByText("Quitado vps de este equipo.")).toBeInTheDocument();
  });
});
