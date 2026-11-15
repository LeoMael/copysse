import { screen, waitFor, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { expectNowhere } from "../../test/secrets";
import { menuAction } from "../../test/ui";
import { AccountsScreen } from "./AccountsScreen";

const CODE = "codigo-login-SECRETO-4242";
const URL = "https://claude.ai/oauth/authorize?code=true&client_id=copysse-login-simulado&state=xyz789";
const card = async (name: string) => screen.findByRole("listitem", { name });

/** La cuenta «clientes» sin sesión: su acción principal es «Iniciar sesión». */
function withoutSession() {
  const base = createMockBridge({ delayMs: 0 });
  return { ...base, Accounts: async (t: string) => (await base.Accounts(t)).map((a) => (a.name === "clientes" ? { ...a, loggedIn: false, formatOnly: false, auth: "sin sesión" } : a)) };
}

describe("Mis cuentas: iniciar sesión y comprobar de verdad", () => {
  it("sin sesión la acción principal es «Iniciar sesión» y no se ofrece «Comprobar de verdad»", async () => {
    const { user } = renderWithBridge(<AccountsScreen tool="claude" onNavigate={() => {}} />, withoutSession());
    const clientes = await card("mael@clientes.example");
    expect(clientes).toHaveTextContent("Sin iniciar");
    expect(within(clientes).getByRole("button", { name: "Iniciar sesión en mael@clientes.example" })).toHaveAttribute("data-variant", "primary");
    expect(within(clientes).queryByRole("button", { name: /Comprobar de verdad/ })).toBeNull();
    await user.click(within(clientes).getByRole("button", { name: "Más acciones para mael@clientes.example" }));
    expect(screen.queryByRole("menuitem", { name: /Comprobar de verdad/ })).toBeNull();
  });

  it("iniciar sesión: enseña el enlace sin abrirlo, pide el código y vacía el campo", async () => {
    const { user, bridge } = renderWithBridge(<AccountsScreen tool="claude" onNavigate={() => {}} />);
    const start = vi.spyOn(bridge, "StartAccountLogin");
    const open = vi.spyOn(bridge, "openURL");
    const input = vi.spyOn(bridge, "Input");
    await menuAction(user, "Más acciones para mael@clientes.example", "Iniciar sesión de nuevo");
    expect(start).toHaveBeenCalledWith("claude", "clientes");
    const dialog = await screen.findByRole("dialog", { name: "Iniciar sesión en mael@clientes.example" });
    const link = await within(dialog).findByRole("group", { name: "Enlace" });
    expect(link).toHaveTextContent(URL);
    expect(open).not.toHaveBeenCalled();
    await user.click(within(link).getByRole("button", { name: "Abrir enlace" }));
    expect(open).toHaveBeenCalledExactlyOnceWith(URL);

    const field = (await within(dialog).findByLabelText("Pega el código que muestra el navegador")) as HTMLInputElement;
    expect(field).toHaveAttribute("type", "password");
    await user.type(field, CODE);
    await user.click(within(dialog).getByRole("button", { name: "Enviar" }));
    expect(input).toHaveBeenCalledWith(expect.any(String), expect.any(String), CODE);
    expect(field.value).toBe("");
    expect(await within(dialog).findByText("Sesión iniciada en la cuenta claude-clientes.")).toBeInTheDocument();
    expectNowhere(CODE);
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    await waitFor(async () => expect(await card("mael@clientes.example")).toHaveTextContent("Sesión iniciada"));
  });

  it("si no se puede iniciar sesión desde la app (fallback), explica cómo hacerlo en una terminal", async () => {
    const { user } = renderWithBridge(<AccountsScreen tool="claude" onNavigate={() => {}} />, withoutSession());
    await user.click(await screen.findByRole("button", { name: "Iniciar sesión en mael@clientes.example" }));
    const dialog = await screen.findByRole("dialog", { name: "Iniciar sesión en mael@clientes.example" });
    await user.type(await within(dialog).findByLabelText("Pega el código que muestra el navegador"), "fallo-123");
    await user.click(within(dialog).getByRole("button", { name: "Enviar" }));
    expect(await within(dialog).findByText(/^No se pudo iniciar sesión desde la app\. Ve a Mis cuentas → Iniciar sesión/)).toBeInTheDocument();
    expect(within(dialog).getByText(/O hazlo en una terminal/)).toBeInTheDocument();
    expect(within(dialog).getByRole("group", { name: "Comando" })).toHaveTextContent("claude-clientes");
  });

  it("«Comprobar de verdad» explica que gasta cuota y no hace nada sin confirmar; luego enseña las líneas tal cual", async () => {
    const { user, bridge } = renderWithBridge(<AccountsScreen tool="claude" onNavigate={() => {}} />);
    const live = vi.spyOn(bridge, "StartLiveCheck");
    await user.click(await screen.findByRole("button", { name: "Comprobar de verdad mael@empresa.example" }));
    let confirm = screen.getByRole("dialog", { name: "Comprobar de verdad mael@empresa.example" });
    expect(confirm).toHaveTextContent(/Gasta un poco de la cuota/);
    await user.click(within(confirm).getByRole("button", { name: "Cancelar" }));
    expect(live).not.toHaveBeenCalled();

    await user.click(screen.getByRole("button", { name: "Comprobar de verdad mael@empresa.example" }));
    confirm = screen.getByRole("dialog", { name: "Comprobar de verdad mael@empresa.example" });
    await user.click(within(confirm).getByRole("button", { name: "Comprobar" }));
    expect(live).toHaveBeenCalledWith("claude", "trabajo");
    const result = await screen.findByRole("dialog", { name: "Comprobar de verdad" });
    expect(await within(result).findByText("El servicio rechazó la llave guardada (401): no funciona. Vuelve a iniciar sesión.")).toBeInTheDocument();
    expect(result).not.toHaveTextContent(/Verificad/);
  });

  it("una cuenta con sesión de verdad tiene «Comprobar de verdad» en el menú «…»", async () => {
    const { user, bridge } = renderWithBridge(<AccountsScreen tool="claude" onNavigate={() => {}} />);
    const live = vi.spyOn(bridge, "StartLiveCheck");
    await menuAction(user, "Más acciones para mael@clientes.example", "Comprobar de verdad");
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Comprobar" }));
    expect(live).toHaveBeenCalledWith("claude", "clientes");
  });
});
