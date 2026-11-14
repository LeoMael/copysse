import { screen, waitFor, within } from "@testing-library/react";
import { renderWithBridge } from "../../test/render";
import { AccountsScreen } from "./AccountsScreen";

const render = () => renderWithBridge(<AccountsScreen tool="claude" onNavigate={() => {}} />);
const card = async (name: string) => (await screen.findByRole("heading", { name })).closest("li")!;

describe("Mis cuentas", () => {
  it("tarjetas con correo, estado, conversaciones y con qué se abre", async () => {
    render();
    const personal = await card("personal");
    expect(personal).toHaveTextContent("mael@example.com");
    expect(personal).toHaveTextContent("Sesión iniciada");
    expect(personal).toHaveTextContent("4 conversaciones");
    expect(within(personal).getByText(/Se abre con/)).toHaveTextContent("Se abre con claude");
    expect(within(personal).queryByRole("button", { name: /Usar personal/ })).toBeNull();
  });

  it("usar por defecto cambia la cuenta activa", async () => {
    const { user } = render();
    await user.click(await screen.findByRole("button", { name: "Usar trabajo por defecto" }));
    const dialog = await screen.findByRole("dialog", { name: "Mis cuentas" });
    await user.click(await within(dialog).findByRole("button", { name: "Cerrar" }));
    await waitFor(async () => expect(await card("trabajo")).toHaveTextContent("Se abre con claude-trabajo"));
    expect(await card("personal")).not.toHaveTextContent("Se abre con");
  });

  it("añadir cuenta: asistente de 3 pasos", async () => {
    const { user, bridge } = render();
    const add = vi.spyOn(bridge, "StartAddAccount");
    await user.click(await screen.findByRole("button", { name: "Añadir cuenta" }));
    expect(screen.getByRole("heading", { name: /Paso 1 de 3/ })).toBeInTheDocument();
    await user.type(screen.getByLabelText("Nombre de la cuenta"), "pruebas");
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
    expect(await card("pruebas")).toHaveTextContent("Sin iniciar");
  });

  it("quitar pasa la casilla de logout y exige confirmar el peligro", async () => {
    const { user, bridge } = render();
    const rm = vi.spyOn(bridge, "StartRemoveAccount");
    await user.click(await screen.findByRole("button", { name: "Quitar trabajo" }));
    await user.click(screen.getByRole("checkbox", { name: /logout/ }));
    await user.click(screen.getByRole("button", { name: "Continuar…" }));
    expect(rm).toHaveBeenCalledWith("claude", "trabajo", true);
    const dialog = await screen.findByRole("dialog", { name: "Mis cuentas" });
    await user.click(await within(dialog).findByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(within(dialog).getByRole("button", { name: "Sí, continuar" }));
    expect(await within(dialog).findByText("Cuenta «trabajo» quitada.")).toBeInTheDocument();
  });
});
