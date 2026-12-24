import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../../bridge/mock";
import { renderWithBridge } from "../../../test/render";
import { expectNowhere } from "../../../test/secrets";
import { selectOption } from "../../../test/ui";
import { ServerNav } from "../../../test/serverNav";

const PASSWORD = "contraseña-del-servidor-SECRETA";
const NEW = { name: "casa", target: "mael@casa.lan", port: 0, identity: "" };

function open(bridge = createMockBridge({ delayMs: 0 })) {
  return renderWithBridge(<ServerNav start={{ flow: "connect" }} />, bridge);
}

async function fill(user: ReturnType<typeof open>["user"], host = "casa.lan", as = "mael") {
  await user.type(await screen.findByLabelText("Equipo"), host);
  await user.type(screen.getByLabelText("Usuario"), as);
}

const connect = () => screen.getByRole("button", { name: "Conectar" });

describe("Conectar un servidor", () => {
  it("un alias de ~/.ssh/config lo rellena todo; el que copysse ya tiene no se ofrece; cambiar algo deja de ser el alias", async () => {
    const { user, bridge } = open();
    const start = vi.spyOn(bridge, "StartServerConnect");
    expect(await screen.findByRole("button", { name: /^vps ya está en copysse/ })).toBeDisabled();
    expect(connect()).toBeDisabled();
    await user.click(screen.getByRole("button", { name: /^casa mael@192\.168\.1\.20/ }));
    expect(screen.getByLabelText("Equipo")).toHaveValue("192.168.1.20");
    expect(screen.getByLabelText("Puerto")).toHaveValue("2222");
    expect(screen.getByRole("group", { name: "Acciones" })).toHaveTextContent("Se entra en casa y se guarda como «casa».");
    await user.type(screen.getByLabelText("Puerto"), "2");
    expect(screen.getByRole("button", { name: /^casa mael/ })).toHaveAttribute("aria-pressed", "false");
    await user.click(screen.getByRole("button", { name: /^casa mael/ }));
    await user.click(connect());
    expect(start).toHaveBeenCalledWith({ name: "casa", target: "casa", port: 0, identity: "" }, "");
    expect(await screen.findByRole("heading", { name: "Conectado con casa" })).toBeInTheDocument();
    expect(screen.queryByText("No volver a pedir la contraseña")).toBeNull();
  });

  it("dice qué falta y no acepta un puerto o un nombre imposibles", async () => {
    const { user } = open();
    const bar = () => screen.getByRole("group", { name: "Acciones" });
    await screen.findByLabelText("Equipo");
    expect(bar()).toHaveTextContent("Escribe dónde está tu servidor.");
    await user.type(screen.getByLabelText("Equipo"), "casa.lan");
    expect(bar()).toHaveTextContent("Falta el usuario.");
    await user.type(screen.getByLabelText("Usuario"), "mael");
    await user.type(screen.getByLabelText("Puerto"), "99999");
    expect(bar()).toHaveTextContent("El puerto es un número del 1 al 65535.");
    await user.clear(screen.getByLabelText("Puerto"));
    await user.type(screen.getByLabelText("Nombre (opcional)"), "Mi Casa");
    expect(bar()).toHaveTextContent("El nombre solo puede llevar minúsculas, números y guiones.");
    expect(connect()).toBeDisabled();
  });

  it("con contraseña: la huella nueva se confirma, no queda en ningún sitio y se ofrece no volver a pedirla", async () => {
    const { user, bridge } = open();
    const start = vi.spyOn(bridge, "StartServerConnect");
    const install = vi.spyOn(bridge, "StartServerInstallKey");
    await fill(user);
    await user.click(screen.getByRole("radio", { name: /^Con contraseña/ }));
    await user.click(connect());
    expect(screen.getByRole("alert")).toHaveTextContent("Falta la contraseña.");
    expect(start).not.toHaveBeenCalled();
    await user.type(screen.getByLabelText("Contraseña del servidor"), PASSWORD);
    await user.click(connect());
    expect(start).toHaveBeenCalledWith(NEW, PASSWORD);
    const dialog = await screen.findByRole("dialog", { name: "Conectar un servidor" });
    expect(await within(dialog).findByText(/Huella ED25519: SHA256:/)).toBeInTheDocument();
    await user.click(await within(dialog).findByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(within(dialog).getByRole("button", { name: "Sí, continuar" }));
    expect(await screen.findByRole("heading", { name: "Conectado con casa" })).toBeInTheDocument();
    expectNowhere(PASSWORD);
    await user.click(screen.getByRole("button", { name: "Usar una llave…" }));
    expect(install).toHaveBeenCalledWith("casa", "");
    await user.click(await screen.findByRole("button", { name: "Sí" }));
    expect(await screen.findByText("Este equipo ya no pide la contraseña")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Ver mi servidor" }));
    expect(await screen.findByRole("heading", { level: 1, name: "Servidor: casa" })).toBeInTheDocument();
  });

  it("con una llave de la lista o elegida del disco; si no entra, dice qué probar", async () => {
    const { user, bridge } = open();
    const start = vi.spyOn(bridge, "StartServerConnect").mockRejectedValue({ message: "no se pudo conectar" });
    await fill(user);
    await selectOption(user, "Llave", /^id_ed25519/);
    await user.click(connect());
    expect(start).toHaveBeenLastCalledWith({ ...NEW, identity: "/home/mael/.ssh/id_ed25519" }, "");
    const dialog = await screen.findByRole("dialog", { name: "Conectar un servidor" });
    expect(await within(dialog).findByText(/prueba «Con contraseña» o elige otra llave/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    await user.click(screen.getByRole("button", { name: "Elegir otra…" }));
    await vi.waitFor(() => expect(screen.getByRole("combobox", { name: "Llave" })).toHaveTextContent("vps_ed25519"));
  });

  it("sin la conexión abierta (Windows), para poner la llave hace falta la contraseña otra vez", async () => {
    const base = createMockBridge({ delayMs: 0 });
    const { user, bridge } = open({ ...base, Servers: async () => (await base.Servers()).map((s) => ({ ...s, connection: "unknown" as const })) });
    const install = vi.spyOn(bridge, "StartServerInstallKey");
    await user.click(await screen.findByRole("button", { name: /^casa mael/ }));
    await user.click(screen.getByRole("radio", { name: /^Con contraseña/ }));
    await user.type(screen.getByLabelText("Contraseña del servidor"), PASSWORD);
    await user.click(connect());
    const offer = await screen.findByRole("form", { name: "No volver a pedir la contraseña" });
    await user.click(within(offer).getByRole("button", { name: "Usar una llave…" }));
    expect(within(offer).getByRole("alert")).toHaveTextContent("Falta la contraseña.");
    await user.type(within(offer).getByLabelText("Contraseña del servidor"), PASSWORD);
    await user.click(within(offer).getByRole("button", { name: "Usar una llave…" }));
    expect(install).toHaveBeenCalledWith("casa", PASSWORD);
    expectNowhere(PASSWORD);
  });
});
