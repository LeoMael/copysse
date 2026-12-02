import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { expectNowhere } from "../../test/secrets";
import { selectOption } from "../../test/ui";
import { SendScreen } from "../send/SendScreen";

const TOKEN = "sk-ant-oat01-LLAVE-SECRETA-123456789012";
const PASS = "frase de paso larga y secreta";
const OUT_NAME = "claude-personal-creds-2026-11-14.copysse-auth";
type User = ReturnType<typeof renderWithBridge>["user"];

const create = () => screen.getByRole("button", { name: "Crear archivo cifrado" });
const actions = () => screen.getByRole("group", { name: "Acciones" });

async function confirmInDialog(user: User, name: string) {
  const dialog = await screen.findByRole("dialog", { name });
  await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
  return dialog;
}

/** Abre «Cómo llevarla» (plegado con «Copiar mi sesión») y elige una de las opciones avanzadas. */
async function advanced(user: User, name: RegExp) {
  await user.click(await screen.findByRole("button", { name: "Cambiar (Cómo llevarla)" }));
  await user.click(screen.getByRole("radio", { name }));
}

/** Cambia «A dónde». */
async function to(user: User, name: RegExp) {
  const dest = await screen.findByRole("radiogroup", { name: "A dónde llevarlo" });
  await user.click(within(dest).getByRole("radio", { name }));
}

async function typePass(user: User, a: string, b = a) {
  await user.type(screen.getByLabelText("Frase de paso"), a);
  await user.type(screen.getByLabelText("Repite la frase de paso"), b);
}

describe("Llevar mi cuenta: apartados numerados, «Copiar mi sesión» elegido, un botón", () => {
  it("la cuenta principal y «Copiar mi sesión» (recomendado) ya elegidos y resumidos; lo que requiere navegador, aparte", async () => {
    const { user, bridge } = renderWithBridge(<SendScreen what="account" via="file" tool="claude" onNavigate={() => {}} />);
    const exp = vi.spyOn(bridge, "StartAuthExport");
    expect(await screen.findByRole("combobox", { name: "Cuenta" })).toHaveTextContent("claude · mael@example.com (principal)");
    expect(screen.queryByRole("radiogroup", { name: /seguir usando/ })).toBeNull();
    // «Cómo llevarla» ya está hecho: plegado con su resumen y el aviso honesto.
    const how = screen.getByRole("region", { name: "Cómo llevarla, paso 4, hecho" });
    expect(how).toHaveTextContent(/Copiar mi sesión\s*Recomendado/);
    expect(how).toHaveTextContent("Los dos equipos comparten la sesión: si uno se queda fuera, copysse te lo dirá en Gestión → Cuentas y la vuelves a copiar.");
    expect(screen.queryByRole("radiogroup", { name: "Cómo llevar la cuenta" })).toBeNull();
    const change = within(how).getByRole("button", { name: "Cambiar (Cómo llevarla)" });
    expect(change).toHaveAttribute("aria-expanded", "false");
    await user.click(change);
    const radios = within(screen.getByRole("radiogroup", { name: "Cómo llevar la cuenta" })).getAllByRole("radio");
    expect(radios[0]).toHaveAccessibleName(/^Copiar mi sesión.*Recomendado.*Sin navegador ni email en ningún equipo/);
    expect(radios[0]).toBeChecked();
    expect(how).toHaveTextContent("Opciones avanzadas (requieren navegador)");
    expect(screen.getByRole("region", { name: "Archivo cifrado y frase de paso, paso 5, en curso" })).toBeInTheDocument();
    expect(await screen.findByText(OUT_NAME)).toBeInTheDocument();
    expect(screen.getByLabelText("Frase de paso")).toBeInTheDocument();
    expect(screen.getByRole("complementary", { name: "Resumen" })).toHaveTextContent(
      /Cuenta.*claude · mael@example\.com \(principal\).*Cómo.*Copiar mi sesión.*Archivo.*claude-personal-creds-2026-11-14\.copysse-auth.*En el otro equipo.*Traer → De un archivo/);
    expect(screen.queryByText(/uno de los dos equipos se cerrará/)).toBeNull();
    expect(exp).not.toHaveBeenCalled();
  });

  it("las opciones avanzadas no llevan «Recomendado» y dicen que requieren navegador", async () => {
    const { user } = renderWithBridge(<SendScreen what="account" via="file" tool="claude" onNavigate={() => {}} />);
    await user.click(await screen.findByRole("button", { name: "Cambiar (Cómo llevarla)" }));
    const how = screen.getByRole("radiogroup", { name: "Cómo llevar la cuenta" });
    const recommended = within(how).getAllByRole("radio").filter((r) => within(r).queryByText("Recomendado"));
    expect(recommended).toHaveLength(1);
    expect(recommended[0]).toHaveAccessibleName(/^Copiar mi sesión/);
    expect(within(how).getByRole("radio", { name: /^Llave de acceso.*Requiere abrir el navegador en este equipo una vez/ })).not.toBeChecked();
    expect(within(how).getByRole("radio", { name: /^Iniciar sesión en el otro equipo.*Requiere abrir el navegador e iniciar sesión en el otro equipo/ }))
      .not.toBeChecked();
    // «Hecho» lo pliega otra vez, con el resumen de lo elegido.
    await user.click(within(how).getByRole("radio", { name: /^Llave de acceso/ }));
    await user.click(screen.getByRole("button", { name: "Hecho (Cómo llevarla)" }));
    expect(screen.getByRole("region", { name: "Cómo llevarla, paso 4, hecho" })).toHaveTextContent(/Llave de acceso\s*Requiere navegador/);
  });

  it("Copiar mi sesión: frase corta o distinta no se envía (lo escrito se queda y se dice junto a los campos); luego el archivo", async () => {
    const { user, bridge } = renderWithBridge(<SendScreen what="account" via="file" tool="claude" onNavigate={() => {}} />);
    const exp = vi.spyOn(bridge, "StartAuthExport");
    const out = `/home/mael/${OUT_NAME}`;
    expect(await screen.findByText(OUT_NAME)).toBeInTheDocument();
    expect(screen.getByRole("group", { name: "Dónde se guarda" })).toHaveTextContent("en /home/mael");
    expect(actions()).toHaveTextContent("Falta la frase de paso.");
    await user.type(screen.getByLabelText("Frase de paso"), "corta");
    expect(screen.getByRole("meter", { name: "Longitud de la frase de paso" })).toHaveAttribute("aria-valuenow", "5");
    expect(actions()).toHaveTextContent("La frase de paso necesita 12 caracteres como mínimo.");
    await user.type(screen.getByLabelText("Repite la frase de paso"), "otra");
    expect(screen.getByText("Aún no coinciden.")).toBeInTheDocument();
    await user.click(create());
    expect(screen.getByRole("alert")).toHaveTextContent("La frase de paso necesita 12 caracteres como mínimo.");
    expect(exp).not.toHaveBeenCalled();
    expect(screen.getByLabelText("Frase de paso")).toHaveValue("corta");
    expect(screen.getByLabelText("Frase de paso")).toHaveFocus();

    await user.clear(screen.getByLabelText("Frase de paso"));
    await user.clear(screen.getByLabelText("Repite la frase de paso"));
    await typePass(user, PASS, `${PASS}!`);
    await user.click(create());
    expect(screen.getByRole("alert")).toHaveTextContent("Las dos frases de paso no coinciden.");
    expect(screen.getByLabelText("Repite la frase de paso")).toHaveFocus();
    expect(exp).not.toHaveBeenCalled();
    await user.type(screen.getByLabelText("Repite la frase de paso"), "{Backspace}");
    expect(screen.getByText("Coinciden.")).toBeInTheDocument();
    expect(screen.queryByRole("alert")).toBeNull();
    expect(screen.getByRole("region", { name: "Archivo cifrado y frase de paso, paso 5, hecho" })).toBeInTheDocument();
    expect(actions()).toHaveTextContent("Todo listo para crear el archivo cifrado.");

    await user.click(create());
    expect(exp).toHaveBeenCalledWith("claude", "personal", "creds", out, PASS);
    const done = await screen.findByRole("region", { name: "Terminado" });
    expect(done).toHaveTextContent("Archivo cifrado listo");
    expect(within(done).getByRole("heading", { name: "Archivo cifrado listo" })).toHaveFocus();
    expect(within(done).getByRole("group", { name: "Archivo creado" })).toHaveTextContent(OUT_NAME);
    expect(done).toHaveTextContent("Abre copysse → Traer → De un archivo.");
    expect(done).toHaveTextContent("sin navegador ni iniciar sesión");
    expect(done).toHaveTextContent(/borra el archivo del USB/);
    expect(done).toHaveTextContent("Los dos equipos comparten la sesión");
    expect(done).not.toHaveTextContent(/No vuelvas a usar/);
    await user.click(within(done).getByRole("button", { name: "Copiar ruta" }));
    expect(await navigator.clipboard.readText()).toBe(out);
    expectNowhere(PASS);
  });

  it("avanzada «Iniciar sesión en el otro equipo»: solo explica, no exporta nada", async () => {
    const onNavigate = vi.fn();
    const { user, bridge } = renderWithBridge(<SendScreen what="account" via="file" tool="claude" onNavigate={onNavigate} />);
    const exp = vi.spyOn(bridge, "StartAuthExport");
    await advanced(user, /Iniciar sesión en el otro equipo/);
    expect(screen.getByRole("radio", { name: /Iniciar sesión en el otro equipo/ })).toBeChecked();
    const steps = screen.getByRole("region", { name: "En el otro equipo, paso 5, en curso" });
    expect(steps).toHaveTextContent("Abre copysse → Gestión → Cuentas.");
    expect(steps).toHaveTextContent("sesión independiente");
    expect(screen.queryByLabelText("Frase de paso")).toBeNull();
    expect(actions()).toHaveTextContent("No hay nada que llevar");
    await user.click(screen.getByRole("button", { name: "Entendido" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "home" });
    expect(exp).not.toHaveBeenCalled();
  });

  it("avanzada «Llave de acceso»: el destino espera a la llave; se crea en línea (a mano), se guarda y después el archivo", async () => {
    const { user, bridge } = renderWithBridge(<SendScreen what="account" via="file" tool="claude" onNavigate={() => {}} />);
    const install = vi.spyOn(bridge, "StartTokenInstall");
    const exp = vi.spyOn(bridge, "StartAuthExport");
    await advanced(user, /Llave de acceso.*Dura 1 año y no desconecta a nadie/);
    // Hasta guardar la llave, el destino está pendiente: sin campos todavía.
    expect(screen.getByRole("region", { name: "Archivo cifrado y frase de paso, paso 6, pendiente" })).toBeInTheDocument();
    expect(screen.queryByLabelText("Frase de paso")).toBeNull();
    await user.click(await screen.findByRole("button", { name: "Prefiero hacerlo a mano" }));
    expect(screen.getByRole("group", { name: "Comando" })).toHaveTextContent("claude setup-token");
    expect(create()).toBeDisabled();
    expect(actions()).toHaveTextContent("Primero, crea la llave.");
    const key = screen.getByLabelText("Pega la salida de claude setup-token (se extrae la llave)") as HTMLInputElement;
    expect(key).toHaveAttribute("type", "password");
    await user.type(key, TOKEN);
    await user.click(screen.getByRole("button", { name: "Guardar llave" }));
    expect(install).toHaveBeenCalledWith("claude", "personal", TOKEN);
    expect(key.value).toBe("");
    const dialog = await confirmInDialog(user, "Guardar la llave");
    await user.click(await within(dialog).findByRole("button", { name: "Cerrar" }));
    expect(await screen.findByText("Llave guardada.")).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "Crear la llave, paso 5, hecho" })).toBeInTheDocument();

    await typePass(user, PASS);
    await user.click(create());
    expect(exp).toHaveBeenCalledWith("claude", "personal", "token", "/home/mael/claude-personal-token-2026-11-14.copysse-auth", PASS);
    expect(await screen.findByRole("region", { name: "Terminado" })).toHaveTextContent("Archivo cifrado listo");
    expectNowhere(TOKEN);
    expectNowhere(PASS);
  });

  it("otra cuenta con llave guardada: lo dice y envía por SSH (plegado)", async () => {
    const { user, bridge } = renderWithBridge(<SendScreen what="account" via="file" tool="claude" onNavigate={() => {}} />);
    const send = vi.spyOn(bridge, "StartAuthSend");
    await selectOption(user, "Cuenta", "claude-trabajo · mael@empresa.example, Claude Code");
    await advanced(user, /Llave de acceso/);
    expect(await screen.findByText("Llave guardada.")).toBeInTheDocument();
    await to(user, /SSH/);
    expect(screen.getByText(/sin escribir contraseña/)).toBeInTheDocument();
    expect(screen.getByLabelText("Frase de paso")).not.toBeVisible();
    expect(screen.getByRole("button", { name: "Enviar por SSH" })).toBeDisabled();
    await user.type(screen.getByLabelText("Otro equipo (usuario@equipo)"), "ana@portatil");
    await user.click(screen.getByRole("button", { name: "Enviar por SSH" }));
    expect(send).toHaveBeenCalledWith("claude", "trabajo", "ana@portatil", "", "token");
    await confirmInDialog(user, "Llevar mi cuenta");
    expect(await screen.findByText("Tu cuenta ya está en ana@portatil")).toBeInTheDocument();
  });

  it("si SSH falla explica los dos motivos probables; «Usa un archivo cifrado» vuelve al archivo", async () => {
    const { user } = renderWithBridge(<SendScreen what="account" via="file" tool="claude" onNavigate={() => {}} />);
    await to(user, /SSH/);
    await user.click(screen.getByRole("button", { name: "Usa un archivo cifrado" }));
    expect(screen.getByLabelText("Frase de paso")).toBeVisible();
    await to(user, /SSH/);
    await user.type(screen.getByLabelText("Otro equipo (usuario@equipo)"), "ana@sin-clave");
    await user.click(screen.getByRole("button", { name: "Enviar por SSH" }));
    const dialog = await screen.findByRole("dialog", { name: "Llevar mi cuenta" });
    expect(await within(dialog).findByText(/El otro equipo pide contraseña/)).toBeInTheDocument();
    expect(within(dialog).getByText(/copysse no está instalado en el otro equipo/)).toBeInTheDocument();
  });

  it("sin llaves (Codex, authModes = creds): no ofrece la llave y copia la sesión sin pedir TokenSetupInfo", async () => {
    const { user, bridge } = renderWithBridge(<SendScreen what="account" via="file" tool="codex" onNavigate={() => {}} />);
    const setup = vi.spyOn(bridge, "TokenSetupInfo");
    const exp = vi.spyOn(bridge, "StartAuthExport");
    await user.click(await screen.findByRole("button", { name: "Cambiar (Cómo llevarla)" }));
    expect(screen.getByRole("radio", { name: /^Copiar mi sesión.*Recomendado/ })).toBeChecked();
    expect(screen.queryByRole("radio", { name: /Llave de acceso/ })).toBeNull();
    expect(screen.getByRole("radio", { name: /Iniciar sesión en el otro equipo/ })).not.toBeChecked();
    await screen.findByText(/codex-principal-creds/);
    await typePass(user, PASS);
    await user.click(create());
    expect(exp).toHaveBeenCalledWith("codex", "principal", "creds", expect.stringContaining("-creds-"), PASS);
    expect(setup).not.toHaveBeenCalled();
  });

  it("al llegar con una herramienta que no lo permite (Antigravity), empieza con la principal de la primera que sí", async () => {
    renderWithBridge(<SendScreen what="account" via="file" tool="agy" onNavigate={() => {}} />);
    const picker = await screen.findByRole("combobox", { name: "Cuenta" });
    expect(picker).toHaveTextContent("claude · mael@example.com (principal)");
    expect(picker).toHaveTextContent("Claude Code");
  });

  it("elegir una cuenta de Codex cambia también la herramienta (sin selector aparte)", async () => {
    const { user, bridge } = renderWithBridge(<SendScreen what="account" via="file" onNavigate={() => {}} />);
    const setup = vi.spyOn(bridge, "TokenSetupInfo");
    const exp = vi.spyOn(bridge, "StartAuthExport");
    await selectOption(user, "Cuenta", "codex · mael@example.com (principal), Codex");
    expect(screen.getByRole("combobox", { name: "Cuenta" })).toHaveTextContent("Codex");
    expect(await screen.findByText(/codex-principal-creds/)).toBeInTheDocument();
    await typePass(user, PASS);
    await user.click(create());
    expect(exp).toHaveBeenCalledWith("codex", "principal", "creds", expect.stringContaining("codex-principal-creds"), PASS);
    expect(setup).not.toHaveBeenCalled();
  });

  it("nunca se pierde lo escrito: la frase sigue al pasar a SSH y volver, y al cambiar de cuenta", async () => {
    const { user } = renderWithBridge(<SendScreen what="account" via="file" tool="claude" onNavigate={() => {}} />);
    await screen.findByText(OUT_NAME);
    await typePass(user, PASS);
    await to(user, /SSH/);
    await user.type(screen.getByLabelText("Otro equipo (usuario@equipo)"), "ana@portatil");
    expect(actions()).toHaveTextContent("Se envía a ana@portatil; antes lo confirmas.");
    await to(user, /^Archivo/);
    expect(screen.getByLabelText("Frase de paso")).toHaveValue(PASS);
    expect(actions()).toHaveTextContent("Todo listo para crear el archivo cifrado.");
    await selectOption(user, "Cuenta", "claude-trabajo · mael@empresa.example, Claude Code");
    expect(screen.getByLabelText("Frase de paso")).toHaveValue(PASS);
    expect(await screen.findByText("claude-trabajo-creds-2026-11-14.copysse-auth")).toBeInTheDocument();
  });

  it("no avisa de preparar el equipo: llevar una cuenta no lo necesita", async () => {
    renderWithBridge(<SendScreen what="account" via="file" tool="claude" onNavigate={() => {}} />);
    await screen.findByText(OUT_NAME);
    expect(screen.queryByText(/necesita prepararse/)).toBeNull();
    expect(screen.queryByRole("region", { name: "Preparar este equipo" })).toBeNull();
  });

  it("si ninguna herramienta detectada lo permite, lo dice", async () => {
    const base = createMockBridge({ delayMs: 0 });
    const bridge = { ...base, Tools: async () => (await base.Tools()).filter((t) => t.id === "agy") };
    renderWithBridge(<SendScreen what="account" via="file" onNavigate={() => {}} />, bridge);
    expect(await screen.findByText("Ninguna herramienta de este equipo permite llevar la cuenta a otro equipo.")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Crear archivo cifrado" })).toBeNull();
  });
});
