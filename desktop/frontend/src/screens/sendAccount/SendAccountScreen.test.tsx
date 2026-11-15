import { screen, within } from "@testing-library/react";
import { renderWithBridge } from "../../test/render";
import { expectNowhere } from "../../test/secrets";
import { selectOption } from "../../test/ui";
import { SendAccountScreen } from "./SendAccountScreen";

const TOKEN = "sk-ant-oat01-LLAVE-SECRETA-123456789012";
const PASS = "frase de paso larga y secreta";
type User = ReturnType<typeof renderWithBridge>["user"];

const create = () => screen.getByRole("button", { name: "Crear archivo" });

async function confirmInDialog(user: User, name: string) {
  const dialog = await screen.findByRole("dialog", { name });
  await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
  return dialog;
}

/** Abre «Opciones avanzadas (requieren navegador)» y elige una de ellas. */
async function advanced(user: User, name: RegExp) {
  await user.click(await screen.findByRole("button", { name: "Opciones avanzadas (requieren navegador)" }));
  await user.click(screen.getByRole("radio", { name }));
}

async function typePass(user: User, a: string, b = a) {
  await user.type(screen.getByLabelText("Frase de paso"), a);
  await user.type(screen.getByLabelText("Repite la frase de paso"), b);
}

describe("Llevar mi cuenta: una pantalla, «Copiar mi sesión» elegido, un botón", () => {
  it("la cuenta principal y «Copiar mi sesión» (único recomendado) ya elegidos; lo que requiere navegador, plegado", async () => {
    const { bridge } = renderWithBridge(<SendAccountScreen tool="claude" onNavigate={() => {}} />);
    const exp = vi.spyOn(bridge, "StartAuthExport");
    expect(await screen.findByRole("combobox", { name: "Cuenta" })).toHaveTextContent("mael@example.com (principal)");
    expect(screen.queryByRole("radiogroup", { name: /seguir usando/ })).toBeNull();
    const how = screen.getByRole("radiogroup", { name: "Cómo llevar la cuenta" });
    const radios = within(how).getAllByRole("radio");
    expect(radios).toHaveLength(1);
    expect(radios[0]).toHaveAccessibleName(/^Copiar mi sesión.*Recomendado.*Sin navegador ni email en ningún equipo/);
    expect(radios[0]).toHaveAccessibleName(/Los dos equipos comparten la sesión: si uno se queda fuera, copysse te lo dirá en Mis cuentas y la vuelves a copiar/);
    expect(radios[0]).toBeChecked();
    expect(within(how).getByRole("button", { name: "Opciones avanzadas (requieren navegador)" })).toHaveAttribute("aria-expanded", "false");
    expect(screen.queryByRole("radio", { name: /Llave de acceso/ })).toBeNull();
    expect(await screen.findByDisplayValue("/home/mael/claude-personal-creds-2026-11-14.copysse-auth")).toBeInTheDocument();
    expect(screen.getByLabelText("Frase de paso")).toBeInTheDocument();
    expect(screen.queryByText(/uno de los dos equipos se cerrará/)).toBeNull();
    expect(exp).not.toHaveBeenCalled();
  });

  it("las opciones avanzadas no llevan «Recomendado» y dicen que requieren navegador", async () => {
    const { user } = renderWithBridge(<SendAccountScreen tool="claude" onNavigate={() => {}} />);
    await user.click(await screen.findByRole("button", { name: "Opciones avanzadas (requieren navegador)" }));
    const how = screen.getByRole("radiogroup", { name: "Cómo llevar la cuenta" });
    const recommended = within(how).getAllByRole("radio").filter((r) => within(r).queryByText("Recomendado"));
    expect(recommended).toHaveLength(1);
    expect(recommended[0]).toHaveAccessibleName(/^Copiar mi sesión/);
    expect(within(how).getByRole("radio", { name: /^Llave de acceso.*Requiere abrir el navegador en este equipo una vez/ })).not.toBeChecked();
    expect(within(how).getByRole("radio", { name: /^Iniciar sesión en el otro equipo.*Requiere abrir el navegador e iniciar sesión en el otro equipo/ }))
      .not.toBeChecked();
  });

  it("Copiar mi sesión (creds) sin tocar nada más: frases distintas no se envían; luego el archivo", async () => {
    const { user, bridge } = renderWithBridge(<SendAccountScreen tool="claude" onNavigate={() => {}} />);
    const exp = vi.spyOn(bridge, "StartAuthExport");
    const out = "/home/mael/claude-personal-creds-2026-11-14.copysse-auth";
    expect(await screen.findByDisplayValue(out)).toBeInTheDocument();
    await user.type(screen.getByLabelText("Frase de paso"), "corta");
    expect(screen.getByRole("meter", { name: "Longitud de la frase de paso" })).toHaveAttribute("aria-valuenow", "5");
    await user.type(screen.getByLabelText("Repite la frase de paso"), "otra");
    await user.click(create());
    expect(screen.getByRole("alert")).toHaveTextContent("no coinciden");
    expect(exp).not.toHaveBeenCalled();
    expect(screen.getByLabelText("Frase de paso")).toHaveValue("");

    await typePass(user, PASS);
    await user.click(create());
    expect(exp).toHaveBeenCalledWith("claude", "personal", "creds", out, PASS);
    const done = await screen.findByRole("region", { name: "Terminado" });
    expect(done).toHaveTextContent("Archivo cifrado listo");
    expect(done).toHaveTextContent(out);
    expect(done).toHaveTextContent("Abre copysse → Traer mi cuenta.");
    expect(done).toHaveTextContent("sin navegador ni iniciar sesión");
    expect(done).toHaveTextContent(/borra el archivo del USB/);
    expect(done).toHaveTextContent("Los dos equipos comparten la sesión");
    expect(done).not.toHaveTextContent(/No vuelvas a usar/);
    expectNowhere(PASS);
  });

  it("avanzada «Iniciar sesión en el otro equipo»: solo explica, no exporta nada", async () => {
    const onNavigate = vi.fn();
    const { user, bridge } = renderWithBridge(<SendAccountScreen tool="claude" onNavigate={onNavigate} />);
    const exp = vi.spyOn(bridge, "StartAuthExport");
    await advanced(user, /Iniciar sesión en el otro equipo/);
    expect(screen.getByRole("radio", { name: /Iniciar sesión en el otro equipo/ })).toBeChecked();
    const steps = screen.getByRole("region", { name: "En el otro equipo" });
    expect(steps).toHaveTextContent("Abre copysse → Mis cuentas.");
    expect(steps).toHaveTextContent("sesión independiente");
    expect(screen.queryByLabelText("Frase de paso")).toBeNull();
    await user.click(screen.getByRole("button", { name: "Entendido" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "home" });
    expect(exp).not.toHaveBeenCalled();
  });

  it("avanzada «Llave de acceso»: se crea en línea (a mano), se guarda y después se crea el archivo", async () => {
    const { user, bridge } = renderWithBridge(<SendAccountScreen tool="claude" onNavigate={() => {}} />);
    const install = vi.spyOn(bridge, "StartTokenInstall");
    const exp = vi.spyOn(bridge, "StartAuthExport");
    await advanced(user, /Llave de acceso.*Dura 1 año y no desconecta a nadie/);
    await user.click(await screen.findByRole("button", { name: "Prefiero hacerlo a mano" }));
    expect(screen.getByRole("group", { name: "Comando" })).toHaveTextContent("claude setup-token");
    expect(create()).toBeDisabled();
    const key = screen.getByLabelText("Pega la salida de claude setup-token (se extrae la llave)") as HTMLInputElement;
    expect(key).toHaveAttribute("type", "password");
    await user.type(key, TOKEN);
    await user.click(screen.getByRole("button", { name: "Guardar llave" }));
    expect(install).toHaveBeenCalledWith("claude", "personal", TOKEN);
    expect(key.value).toBe("");
    const dialog = await confirmInDialog(user, "Guardar la llave");
    await user.click(await within(dialog).findByRole("button", { name: "Cerrar" }));
    expect(await screen.findByText("Llave guardada.")).toBeInTheDocument();

    await typePass(user, PASS);
    await user.click(create());
    expect(exp).toHaveBeenCalledWith("claude", "personal", "token", "/home/mael/claude-personal-token-2026-11-14.copysse-auth", PASS);
    expect(await screen.findByRole("region", { name: "Terminado" })).toHaveTextContent("Archivo cifrado listo");
    expectNowhere(TOKEN);
    expectNowhere(PASS);
  });

  it("otra cuenta con llave guardada: lo dice y envía por SSH (plegado)", async () => {
    const { user, bridge } = renderWithBridge(<SendAccountScreen tool="claude" onNavigate={() => {}} />);
    const send = vi.spyOn(bridge, "StartAuthSend");
    await selectOption(user, "Cuenta", /mael@empresa\.example/);
    await advanced(user, /Llave de acceso/);
    expect(await screen.findByText("Llave guardada.")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Enviar directo por SSH, sin archivo" }));
    expect(screen.getByText(/sin escribir contraseña/)).toBeInTheDocument();
    expect(screen.queryByLabelText("Frase de paso")).toBeNull();
    await user.type(screen.getByLabelText("Otro equipo (usuario@equipo)"), "ana@portatil");
    await user.click(screen.getByRole("button", { name: "Enviar por SSH" }));
    expect(send).toHaveBeenCalledWith("claude", "trabajo", "ana@portatil", "", "token");
    await confirmInDialog(user, "Llevar mi cuenta");
    expect(await screen.findByText("Tu cuenta ya está en ana@portatil")).toBeInTheDocument();
  });

  it("si SSH falla explica los dos motivos probables; «Usa un archivo cifrado» vuelve al archivo", async () => {
    const { user } = renderWithBridge(<SendAccountScreen tool="claude" onNavigate={() => {}} />);
    await user.click(await screen.findByRole("button", { name: "Enviar directo por SSH, sin archivo" }));
    await user.click(screen.getByRole("button", { name: "Usa un archivo cifrado" }));
    expect(screen.getByLabelText("Frase de paso")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Enviar directo por SSH, sin archivo" }));
    await user.type(screen.getByLabelText("Otro equipo (usuario@equipo)"), "ana@sin-clave");
    await user.click(screen.getByRole("button", { name: "Enviar por SSH" }));
    const dialog = await screen.findByRole("dialog", { name: "Llevar mi cuenta" });
    expect(await within(dialog).findByText(/El otro equipo pide contraseña/)).toBeInTheDocument();
    expect(within(dialog).getByText(/copysse no está instalado en el otro equipo/)).toBeInTheDocument();
  });

  it("sin llaves (Codex, authModes = creds): no ofrece la llave y copia la sesión sin pedir TokenSetupInfo", async () => {
    const { user, bridge } = renderWithBridge(<SendAccountScreen tool="codex" onNavigate={() => {}} />);
    const setup = vi.spyOn(bridge, "TokenSetupInfo");
    const exp = vi.spyOn(bridge, "StartAuthExport");
    expect(await screen.findByRole("radio", { name: /^Copiar mi sesión.*Recomendado/ })).toBeChecked();
    await user.click(screen.getByRole("button", { name: "Opciones avanzadas (requieren navegador)" }));
    expect(screen.queryByRole("radio", { name: /Llave de acceso/ })).toBeNull();
    expect(screen.getByRole("radio", { name: /Iniciar sesión en el otro equipo/ })).not.toBeChecked();
    await screen.findByDisplayValue(/-creds-/);
    await typePass(user, PASS);
    await user.click(create());
    expect(exp).toHaveBeenCalledWith("codex", "principal", "creds", expect.stringContaining("-creds-"), PASS);
    expect(setup).not.toHaveBeenCalled();
  });

  it("una herramienta sin esa capacidad lo dice y ofrece cambiar", async () => {
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<SendAccountScreen tool="agy" onNavigate={onNavigate} />);
    expect(await screen.findByText("agy no permite llevar la cuenta a otro equipo.")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Usar Claude Code" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "sendAccount", tool: "claude" });
  });
});
