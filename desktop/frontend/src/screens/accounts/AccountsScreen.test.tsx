import { screen, waitFor, within } from "@testing-library/react";
import { renderWithBridge } from "../../test/render";
import { AccountsScreen } from "./AccountsScreen";

const render = () => renderWithBridge(<AccountsScreen tool="claude" onNavigate={() => {}} />);
const card = async (name: string) => (await screen.findByRole("heading", { name })).closest("li")!;

describe("Mis cuentas", () => {
  it("cada cuenta se muestra por su correo y, sin correo, por su comando", async () => {
    render();
    const personal = await card("mael@example.com");
    expect(personal).toHaveTextContent("Comando claude");
    expect(personal).toHaveTextContent("Sesión iniciada");
    expect(personal).toHaveTextContent("4 conversaciones");
    expect(within(personal).getByText(/Se abre con/)).toHaveTextContent("Se abre con claude");
    expect(within(personal).queryByRole("button", { name: /Usar mael@example\.com/ })).toBeNull();
    expect(await card("mael@empresa.example")).toHaveTextContent("Comando claude-trabajo");
  });

  it("el correo que no da la llave de acceso lleva la pista «vía llave de acceso»", async () => {
    render();
    expect(within(await card("mael@empresa.example")).getByText("vía llave de acceso")).toBeInTheDocument();
    expect(within(await card("mael@example.com")).queryByText("vía llave de acceso")).toBeNull();
  });

  it("usar por defecto cambia la cuenta activa", async () => {
    const { user } = render();
    await user.click(await screen.findByRole("button", { name: "Usar mael@empresa.example por defecto" }));
    const dialog = await screen.findByRole("dialog", { name: "Mis cuentas" });
    await user.click(await within(dialog).findByRole("button", { name: "Cerrar" }));
    await waitFor(async () => expect(await card("mael@empresa.example")).toHaveTextContent("Se abre con claude-trabajo"));
    expect(await card("mael@example.com")).not.toHaveTextContent("Se abre con");
  });

  it("añadir cuenta: asistente de 3 pasos con un nombre propio", async () => {
    const { user, bridge } = render();
    const add = vi.spyOn(bridge, "StartAddAccount");
    await user.click(await screen.findByRole("button", { name: "Añadir cuenta" }));
    expect(screen.getByRole("heading", { name: /Paso 1 de 3/ })).toBeInTheDocument();
    const nameField = screen.getByLabelText("Nombre de la cuenta");
    await user.clear(nameField);
    await user.type(nameField, "pruebas");
    expect(screen.getByText(/Se abrirá con/)).toHaveTextContent("Se abrirá con claude-pruebas.");
    await user.click(screen.getByRole("button", { name: /Siguiente/ }));
    expect(await screen.findByRole("checkbox", { name: "settings.json" })).toBeChecked();
    expect(screen.getByRole("checkbox", { name: "hooks" })).not.toBeChecked();
    await user.click(screen.getByRole("button", { name: /Atrás/ }));
    expect(screen.getByLabelText("Nombre de la cuenta")).toHaveValue("pruebas");
    await user.click(screen.getByRole("button", { name: /Siguiente/ }));
    await user.click(await screen.findByRole("button", { name: "Crear cuenta" }));
    expect(add).toHaveBeenCalledWith({ tool: "claude", name: "pruebas", command: "", copy: ["settings.json", "CLAUDE.md", "agents", "commands"] });
    const dialog = await screen.findByRole("dialog", { name: "Añadir cuenta" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    expect(await screen.findByRole("heading", { name: /Paso 3 de 3.*Iniciar sesión/ })).toBeInTheDocument();
    expect(screen.getByText("Cuenta «pruebas» creada")).toBeInTheDocument();
    expect(screen.getByText(/Inicia sesión con: claude-pruebas/)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Terminar" }));
    expect(await card("claude-pruebas")).toHaveTextContent("Sin iniciar");
  });

  it("quitar pasa la casilla de logout y exige confirmar el peligro", async () => {
    const { user, bridge } = render();
    const rm = vi.spyOn(bridge, "StartRemoveAccount");
    await user.click(await screen.findByRole("button", { name: "Quitar mael@empresa.example" }));
    await user.click(screen.getByRole("checkbox", { name: /logout/ }));
    await user.click(screen.getByRole("button", { name: "Continuar…" }));
    expect(rm).toHaveBeenCalledWith("claude", "trabajo", true);
    const dialog = await screen.findByRole("dialog", { name: "Mis cuentas" });
    await user.click(await within(dialog).findByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(within(dialog).getByRole("button", { name: "Sí, continuar" }));
    expect(await within(dialog).findByText("Cuenta «trabajo» quitada.")).toBeInTheDocument();
  });

  it("añadir cuenta propone el siguiente número libre (claude2), editable, y se muestra por su comando", async () => {
    const { user, bridge } = render();
    const add = vi.spyOn(bridge, "StartAddAccount");
    await user.click(await screen.findByRole("button", { name: "Añadir cuenta" }));
    expect(screen.getByLabelText("Nombre de la cuenta")).toHaveValue("2");
    expect(screen.getByText(/Se abrirá con/)).toHaveTextContent("Se abrirá con claude2.");
    await user.click(screen.getByRole("button", { name: /Siguiente/ }));
    await user.click(await screen.findByRole("button", { name: "Crear cuenta" }));
    expect(add).toHaveBeenCalledWith(expect.objectContaining({ tool: "claude", name: "2", command: "" }));
    const dialog = await screen.findByRole("dialog", { name: "Añadir cuenta" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    expect(await screen.findByText("Cuenta «claude2» creada")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Terminar" }));
    expect(await card("claude2")).toHaveTextContent("Sin correo conocido");
    // La siguiente propuesta ya es la 3.
    await user.click(screen.getByRole("button", { name: "Añadir cuenta" }));
    expect(screen.getByLabelText("Nombre de la cuenta")).toHaveValue("3");
  });
});
