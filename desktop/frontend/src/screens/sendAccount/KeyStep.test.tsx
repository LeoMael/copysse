import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { expectNowhere } from "../../test/secrets";
import { SendScreen } from "../send/SendScreen";

const CODE = "codigo-navegador-SECRETO-98765";
const URL = "https://claude.ai/oauth/authorize?code=true&client_id=copysse-simulado&state=abc123";
type User = ReturnType<typeof renderWithBridge>["user"];

async function toKey(user: User) {
  await user.click(await screen.findByRole("button", { name: "Cambiar (Cómo llevarla)" }));
  await user.click(screen.getByRole("radio", { name: /Llave de acceso/ }));
  return screen.findByRole("region", { name: "Método automático" });
}

describe("Llave de acceso en línea: método automático", () => {
  it("no abre el navegador solo (solo con «Abrir enlace»), pide el código (secreto, una vez, campo vaciado) y guarda la llave", async () => {
    const { user, bridge } = renderWithBridge(<SendScreen what="account" via="file" tool="claude" onNavigate={() => {}} />);
    const start = vi.spyOn(bridge, "StartTokenSetup");
    const input = vi.spyOn(bridge, "Input");
    const open = vi.spyOn(bridge, "openURL");
    const auto = await toKey(user);
    expect(within(auto).getByText("experimental")).toBeInTheDocument();
    const note = screen.getByRole("region", { name: "Dónde se abre el navegador" });
    expect(note).toHaveTextContent(/^Se abre el navegador en este equipo, una sola vez, para autorizar la llave/);
    expect(note).toHaveTextContent("En el otro equipo no hará falta navegador: solo importarás el archivo.");
    expect(note).toHaveTextContent("sin email ni códigos por correo");
    expect(note).not.toHaveTextContent(/inicia sesión/i);
    await user.click(within(auto).getByRole("button", { name: "Crear la llave automáticamente" }));
    expect(start).toHaveBeenCalledWith("claude", "personal");

    const link = await screen.findByRole("group", { name: "Enlace" });
    expect(open).not.toHaveBeenCalled();
    expect(link).toHaveTextContent(URL);
    expect(within(auto).getByText("Si no se abrió el navegador solo, pulsa Abrir enlace.")).toBeInTheDocument();
    await user.click(within(link).getByRole("button", { name: "Abrir enlace" }));
    expect(open).toHaveBeenCalledExactlyOnceWith(URL);

    const field = (await screen.findByLabelText("Pega el código que muestra el navegador")) as HTMLInputElement;
    expect(field).toHaveAttribute("type", "password");
    await user.type(field, CODE);
    await user.click(screen.getByRole("button", { name: "Enviar" }));
    expect(input).toHaveBeenCalledWith("op-1", expect.any(String), CODE);
    expect(field.value).toBe("");
    expect(await screen.findByText("Llave guardada.")).toBeInTheDocument();
    expect((await bridge.TokenSetupInfo("claude", "personal")).hasToken).toBe(true);
    expectNowhere(CODE);
  });

  it("si falla con fallback, muestra el método manual explicado", async () => {
    const bridge = createMockBridge({ delayMs: 0, tokenSetup: "fallback" });
    const { user } = renderWithBridge(<SendScreen what="account" via="file" tool="claude" onNavigate={() => {}} />, bridge);
    const install = vi.spyOn(bridge, "StartTokenInstall");
    await toKey(user);
    await user.click(screen.getByRole("button", { name: "Crear la llave automáticamente" }));
    const manual = await screen.findByRole("region", { name: "Crear la llave a mano" });
    expect(manual).toHaveTextContent(/No se pudo crear la llave automáticamente\. Hazlo a mano/);
    expect(within(manual).getByRole("group", { name: "Comando" })).toHaveTextContent("claude setup-token");
    const key = within(manual).getByLabelText("Pega la salida de claude setup-token (se extrae la llave)") as HTMLInputElement;
    expect(screen.getByRole("button", { name: "Probar el método automático" })).toBeInTheDocument();
    await user.type(key, "sk-ant-oat01-MANUAL-1234567890abcdef");
    await user.click(within(manual).getByRole("button", { name: "Guardar llave" }));
    expect(install).toHaveBeenCalledWith("claude", "personal", "sk-ant-oat01-MANUAL-1234567890abcdef");
    expect(key.value).toBe("");
  });

  it("«Prefiero hacerlo a mano» siempre disponible; en marcha cancela el automático", async () => {
    const { user, bridge } = renderWithBridge(<SendScreen what="account" via="file" tool="claude" onNavigate={() => {}} />);
    const cancel = vi.spyOn(bridge, "Cancel");
    await toKey(user);
    await user.click(screen.getByRole("button", { name: "Crear la llave automáticamente" }));
    const auto = screen.getByRole("region", { name: "Método automático" });
    expect(await within(auto).findByRole("status")).toHaveTextContent("Esperando al navegador… autoriza el acceso con la cuenta claude · mael@example.com.");
    await screen.findByLabelText("Pega el código que muestra el navegador");
    await user.click(screen.getByRole("button", { name: "Prefiero hacerlo a mano" }));
    expect(cancel).toHaveBeenCalledWith("op-1");
    expect(screen.getByRole("region", { name: "Crear la llave a mano" })).not.toHaveTextContent(/No se pudo/);
    expect(screen.queryByLabelText("Pega el código que muestra el navegador")).toBeNull();
    await user.click(screen.getByRole("button", { name: "Probar el método automático" }));
    expect(screen.getByRole("button", { name: "Crear la llave automáticamente" })).toBeInTheDocument();
  });

  it("si el backend rechaza lo pegado, su mensaje sale junto al campo y se puede volver a pegar", async () => {
    const { user, bridge } = renderWithBridge(<SendScreen what="account" via="file" tool="claude" onNavigate={() => {}} />);
    const install = vi.spyOn(bridge, "StartTokenInstall");
    await toKey(user);
    await user.click(screen.getByRole("button", { name: "Prefiero hacerlo a mano" }));
    const manual = screen.getByRole("region", { name: "Crear la llave a mano" });
    const key = within(manual).getByLabelText("Pega la salida de claude setup-token (se extrae la llave)") as HTMLInputElement;
    await user.type(key, "Esto no es una llave");
    await user.click(within(manual).getByRole("button", { name: "Guardar llave" }));
    expect(install).toHaveBeenCalledWith("claude", "personal", "Esto no es una llave");
    expect(await within(manual).findByRole("alert")).toHaveTextContent(
      "Lo que pegaste no contiene una llave válida. Pega la salida completa de claude setup-token; la llave empieza por sk-ant-oat.");
    expect(key.value).toBe("");
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.getByRole("button", { name: "Crear archivo cifrado" })).toBeDisabled();

    await user.type(key, "Tu llave: sk-ant-oat01-ABCDEFGHIJKLMNOPQRSTUVWXYZ Guárdala bien.");
    await user.click(within(manual).getByRole("button", { name: "Guardar llave" }));
    const dialog = await screen.findByRole("dialog", { name: "Guardar la llave" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    expect(await within(dialog).findByText("Token instalado.")).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    expect(await screen.findByText("Llave guardada.")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Crear archivo cifrado" })).toBeEnabled();
  });
});
