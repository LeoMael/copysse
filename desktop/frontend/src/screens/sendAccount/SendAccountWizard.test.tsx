import { screen, within } from "@testing-library/react";
import { renderWithBridge } from "../../test/render";
import { expectNowhere } from "../../test/secrets";
import { SendAccountWizard } from "./SendAccountWizard";

const TOKEN = "sk-ant-oat01-LLAVE-SECRETA-123456";
const PASS = "frase de paso larga y secreta";
type User = ReturnType<typeof renderWithBridge>["user"];

const next = (user: User) => user.click(screen.getByRole("button", { name: /Siguiente/ }));
const step = (re: RegExp) => screen.findByRole("heading", { name: re });

async function confirmInDialog(user: User, name: string) {
  const dialog = await screen.findByRole("dialog", { name });
  await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
  return dialog;
}

describe("Asistente A: llevar mi cuenta", () => {
  it("sin llave guardada: crea la llave, la guarda y crea el archivo cifrado", async () => {
    const { user, bridge } = renderWithBridge(<SendAccountWizard tool="claude" onNavigate={() => {}} />);
    const install = vi.spyOn(bridge, "StartTokenInstall");
    const exp = vi.spyOn(bridge, "StartAuthExport");
    expect(await screen.findByRole("radio", { name: /mael@example\.com \(principal\).*Se abre con claude.*Sesión iniciada/ })).toBeChecked();
    expect(await step(/Paso 1 de 5/)).toBeInTheDocument();
    await next(user);

    expect(await step(/Paso 2 de 5.*Cómo/)).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: /Llave de acceso.*Recomendado/ })).toBeChecked();
    expect(screen.getByText("Dura 1 año y es la forma oficial.")).toBeInTheDocument();
    await next(user);

    expect(await step(/Paso 3 de 5.*Crear la llave/)).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Crear la llave automáticamente" })).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Prefiero hacerlo a mano" }));
    expect(screen.getByRole("group", { name: "Comando" })).toHaveTextContent("claude setup-token");
    expect(screen.getByRole("button", { name: /Siguiente/ })).toBeDisabled();
    const key = screen.getByLabelText("Pega la llave") as HTMLInputElement;
    expect(key).toHaveAttribute("type", "password");
    await user.type(key, TOKEN);
    await user.click(screen.getByRole("button", { name: "Guardar llave" }));
    expect(install).toHaveBeenCalledWith("claude", "personal", TOKEN);
    expect(key.value).toBe("");
    const dialog = await confirmInDialog(user, "Guardar la llave");
    await user.click(await within(dialog).findByRole("button", { name: "Cerrar" }));
    expect(await screen.findByText(/Llave guardada/)).toBeInTheDocument();
    await next(user);

    expect(await step(/Paso 4 de 5.*Cómo llevarla/)).toBeInTheDocument();
    const out = "/home/mael/claude-personal-token-2026-11-14.copysse-auth";
    expect(await screen.findByDisplayValue(out)).toBeInTheDocument();
    await user.type(screen.getByLabelText("Frase de paso"), "corta");
    expect(screen.getByRole("meter", { name: "Longitud de la frase de paso" })).toHaveAttribute("aria-valuenow", "5");
    await user.type(screen.getByLabelText("Repite la frase de paso"), "otra");
    await user.click(screen.getByRole("button", { name: "Crear archivo cifrado" }));
    expect(screen.getByRole("alert")).toHaveTextContent("no coinciden");
    expect(exp).not.toHaveBeenCalled();

    await user.type(screen.getByLabelText("Frase de paso"), PASS);
    await user.type(screen.getByLabelText("Repite la frase de paso"), PASS);
    await user.click(screen.getByRole("button", { name: "Crear archivo cifrado" }));
    expect(exp).toHaveBeenCalledWith("claude", "personal", "token", out, PASS);
    expect(await step(/Paso 5 de 5.*Listo/)).toBeInTheDocument();
    const done = screen.getByRole("region", { name: "Terminado" });
    expect(done).toHaveTextContent("Archivo cifrado listo");
    expect(done).toHaveTextContent(out);
    expect(done).toHaveTextContent("Abre copysse → Traer mi cuenta.");
    expect(done).toHaveTextContent(/borra el archivo del USB/);
    expectNowhere(TOKEN);
    expectNowhere(PASS);
  });

  it("con llave guardada: se salta el paso y envía por SSH", async () => {
    const { user, bridge } = renderWithBridge(<SendAccountWizard tool="claude" account="trabajo" onNavigate={() => {}} />);
    const send = vi.spyOn(bridge, "StartAuthSend");
    expect(await screen.findByRole("radio", { name: /mael@empresa\.example/ })).toBeChecked();
    await next(user);
    expect(await screen.findByText(/Ya tienes una llave guardada/)).toBeInTheDocument();
    expect(await step(/Paso 2 de 4/)).toBeInTheDocument();
    await next(user);
    expect(await step(/Paso 3 de 4.*Cómo llevarla/)).toBeInTheDocument();
    expect(screen.getByText("✓ Ya tienes una llave guardada.")).toBeInTheDocument();
    await user.click(screen.getByRole("radio", { name: /Directo por SSH/ }));
    expect(screen.getByText(/sin escribir contraseña/)).toBeInTheDocument();
    await user.type(screen.getByLabelText("Otro equipo (usuario@equipo)"), "ana@portatil");
    await user.click(screen.getByRole("button", { name: "Enviar por SSH" }));
    expect(send).toHaveBeenCalledWith("claude", "trabajo", "ana@portatil", "", "token");
    await confirmInDialog(user, "Llevar mi cuenta");
    expect(await screen.findByText("Tu cuenta ya está en ana@portatil")).toBeInTheDocument();
  });

  it("si SSH falla explica los dos motivos probables; el enlace vuelve al archivo cifrado", async () => {
    const { user } = renderWithBridge(<SendAccountWizard tool="claude" account="trabajo" onNavigate={() => {}} />);
    await screen.findByRole("radio", { name: /mael@empresa\.example/ });
    await next(user);
    await screen.findByText(/Ya tienes una llave guardada/);
    await next(user);
    await user.click(await screen.findByRole("radio", { name: /Directo por SSH/ }));
    await user.click(screen.getByRole("button", { name: "Usa un archivo cifrado" }));
    expect(screen.getByRole("radio", { name: /Archivo cifrado/ })).toBeChecked();
    await user.click(screen.getByRole("radio", { name: /Directo por SSH/ }));
    await user.type(screen.getByLabelText("Otro equipo (usuario@equipo)"), "ana@sin-clave");
    await user.click(screen.getByRole("button", { name: "Enviar por SSH" }));
    const dialog = await screen.findByRole("dialog", { name: "Llevar mi cuenta" });
    expect(await within(dialog).findByText(/El otro equipo pide contraseña/)).toBeInTheDocument();
    expect(within(dialog).getByText(/copysse no está instalado en el otro equipo/)).toBeInTheDocument();
  });

  it("Atrás no pierde lo elegido; copiar la sesión avisa en amarillo", async () => {
    const { user } = renderWithBridge(<SendAccountWizard tool="claude" onNavigate={() => {}} />);
    await screen.findByRole("radio", { name: /mael@example\.com/ });
    await next(user);
    await user.click(await screen.findByRole("radio", { name: /Copiar mi sesión actual/ }));
    expect(screen.getByText(/no es oficial/)).toBeInTheDocument();
    await next(user);
    expect(await step(/Paso 3 de 4.*Cómo llevarla/)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: /Atrás/ }));
    expect(await screen.findByRole("radio", { name: /Copiar mi sesión actual/ })).toBeChecked();
  });

  it("sin llaves (Codex, authModes = creds): explica que se mueve el inicio de sesión y no pide la llave", async () => {
    const { user, bridge } = renderWithBridge(<SendAccountWizard tool="codex" onNavigate={() => {}} />);
    const setup = vi.spyOn(bridge, "TokenSetupInfo");
    const exp = vi.spyOn(bridge, "StartAuthExport");
    await screen.findByRole("radio", { name: /principal/ });
    await next(user);
    expect(await screen.findByText(/Se mueve tu inicio de sesión/)).toBeInTheDocument();
    expect(screen.queryByRole("radio", { name: /Llave de acceso/ })).toBeNull();
    await next(user);
    expect(await step(/Paso 3 de 4.*Cómo llevarla/)).toBeInTheDocument();
    await user.type(screen.getByLabelText("Frase de paso"), PASS);
    await user.type(screen.getByLabelText("Repite la frase de paso"), PASS);
    await user.click(screen.getByRole("button", { name: "Crear archivo cifrado" }));
    expect(exp).toHaveBeenCalledWith("codex", "principal", "creds", expect.stringContaining("-creds-"), PASS);
    expect(setup).not.toHaveBeenCalled();
  });
});
