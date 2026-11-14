import { screen, waitFor, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { menuAction } from "../../test/ui";
import { AccountsScreen } from "./AccountsScreen";

const render = (bridge = createMockBridge({ delayMs: 0 })) => renderWithBridge(<AccountsScreen tool="claude" onNavigate={() => {}} />, bridge);
const card = async (name: string) => screen.findByRole("listitem", { name });
type User = ReturnType<typeof renderWithBridge>["user"];

async function confirm(user: User, name: string) {
  const dialog = await screen.findByRole("dialog", { name });
  await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
  return dialog;
}

describe("Mis cuentas: tarjetas con la acción que toca", () => {
  it("cada cuenta por su correo (o su comando), con estado, conversaciones y cuál se abre por defecto", async () => {
    render();
    const personal = await card("mael@example.com");
    expect(personal).toHaveTextContent("Comando claude");
    expect(personal).toHaveTextContent("Sesión iniciada");
    expect(personal).toHaveTextContent("4 conversaciones");
    expect(personal).toHaveTextContent("Se abre con claude");
    expect(within(personal).queryByRole("button", { name: /Usar mael@example\.com/ })).toBeNull();
    expect(await card("mael@empresa.example")).toHaveTextContent("Comando claude-trabajo");
  });

  it("con llave guardada: «Llave guardada (sin comprobar)» (no «Sesión iniciada»), «vía llave de acceso» y «Comprobar de verdad» a la vista", async () => {
    render();
    const trabajo = await card("mael@empresa.example");
    expect(trabajo).toHaveTextContent("Llave guardada (sin comprobar)");
    expect(trabajo).not.toHaveTextContent("Sesión iniciada");
    expect(within(trabajo).getByText(/vía llave de acceso/)).toBeInTheDocument();
    expect(within(trabajo).getByRole("button", { name: "Comprobar de verdad mael@empresa.example" })).toBeInTheDocument();
    const personal = await card("mael@example.com");
    expect(within(personal).queryByText(/vía llave de acceso/)).toBeNull();
    expect(within(personal).getByRole("button", { name: "Llevar mael@example.com a otro equipo" })).toBeInTheDocument();
    expect(within(personal).queryByRole("button", { name: /Comprobar de verdad/ })).toBeNull();
    expect(document.body).not.toHaveTextContent(/Verificad/);
  });

  it("acción principal «Usar por defecto» cambia la cuenta activa (y la vista se actualiza sola)", async () => {
    const { user } = render();
    await user.click(await screen.findByRole("button", { name: "Usar mael@clientes.example por defecto" }));
    const dialog = await screen.findByRole("dialog", { name: "Usar mael@clientes.example por defecto" });
    await user.click(await within(dialog).findByRole("button", { name: "Cerrar" }));
    await waitFor(async () => expect(await card("mael@clientes.example")).toHaveTextContent("Se abre con claude-clientes"));
    expect(await card("mael@example.com")).not.toHaveTextContent("Se abre con");
    expect(within(await card("mael@example.com")).getByRole("button", { name: "Usar mael@example.com por defecto" })).toBeInTheDocument();
  });

  it("«Añadir cuentas»: cuántas en línea (1 por omisión), una confirmación y luego «Iniciar sesión» en cada tarjeta", async () => {
    const { user, bridge } = render();
    const add = vi.spyOn(bridge, "StartAddAccounts");
    await user.click(await screen.findByRole("button", { name: "Añadir cuentas" }));
    const panel = screen.getByRole("region", { name: "Añadir cuentas" });
    expect(within(panel).getByRole("list", { name: "Nombres de las cuentas nuevas" })).toHaveTextContent("claude2");
    await user.click(within(panel).getByRole("button", { name: "Una más" }));
    await user.click(within(panel).getByRole("button", { name: "Una más" }));
    expect(within(panel).getAllByRole("listitem").map((li) => li.textContent)).toEqual(["claude2", "claude3", "claude4"]);
    await user.click(within(panel).getByRole("button", { name: "Crear 3 cuentas" }));
    expect(add).toHaveBeenCalledWith("claude", 3);
    await confirm(user, "Añadir cuentas");
    expect(await screen.findByRole("status", { name: "Cuentas creadas" })).toHaveTextContent("Cuenta creada: claude4");
    const c3 = await card("claude3");
    expect(c3).toHaveTextContent("Sin iniciar");
    expect(within(c3).getByRole("button", { name: "Iniciar sesión en claude3" })).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Listo" }));
    expect(screen.queryByRole("status", { name: "Cuentas creadas" })).toBeNull();
  });

  it("una sola cuenta con nombre propio (plegado) usa la configuración por defecto de la principal", async () => {
    const { user, bridge } = render();
    const add = vi.spyOn(bridge, "StartAddAccount");
    await user.click(await screen.findByRole("button", { name: "Añadir cuentas" }));
    await user.click(screen.getByRole("button", { name: "Ponerle un nombre propio" }));
    await user.type(screen.getByLabelText("Nombre de la cuenta (opcional)"), "pruebas");
    expect(screen.getByRole("list", { name: "Nombres de las cuentas nuevas" })).toHaveTextContent("claude-pruebas");
    await user.click(screen.getByRole("button", { name: "Crear la cuenta" }));
    expect(add).toHaveBeenCalledWith({ tool: "claude", name: "pruebas", command: "", copy: ["settings.json", "CLAUDE.md", "agents", "commands"] });
    await confirm(user, "Añadir cuentas");
    expect(await card("claude-pruebas")).toHaveTextContent("Sin iniciar");
  });

  it("quitar (menú «…») pasa la casilla de logout y exige confirmar el peligro", async () => {
    const { user, bridge } = render();
    const rm = vi.spyOn(bridge, "StartRemoveAccount");
    await menuAction(user, "Más acciones para mael@empresa.example", "Quitar…");
    await user.click(screen.getByRole("checkbox", { name: /logout/ }));
    await user.click(screen.getByRole("button", { name: "Continuar…" }));
    expect(rm).toHaveBeenCalledWith("claude", "trabajo", true);
    const dialog = await screen.findByRole("dialog", { name: "Quitar mael@empresa.example" });
    const yes = await within(dialog).findByRole("button", { name: "Sí, continuar" });
    expect(yes).toBeDisabled();
    await user.click(within(dialog).getByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(yes);
    expect(await within(dialog).findByText("Cuenta «trabajo» quitada.")).toBeInTheDocument();
  });

  it("la principal no se puede quitar; «Detalles» enseña la carpeta fuera de la tarjeta", async () => {
    const { user } = render();
    await user.click(await screen.findByRole("button", { name: "Más acciones para mael@example.com" }));
    expect(screen.queryByRole("menuitem", { name: "Quitar…" })).toBeNull();
    await user.click(screen.getByRole("menuitem", { name: "Detalles" }));
    const dialog = await screen.findByRole("dialog", { name: "mael@example.com" });
    expect(dialog).toHaveTextContent("/home/mael/.claude");
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("«Llevar a otro equipo» y «Traer de un archivo» llevan a su pantalla con esa cuenta", async () => {
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<AccountsScreen tool="claude" onNavigate={onNavigate} />);
    await menuAction(user, "Más acciones para mael@empresa.example", "Llevar a otro equipo");
    expect(onNavigate).toHaveBeenCalledWith({ screen: "sendAccount", tool: "claude", account: "trabajo" });
    await menuAction(user, "Más acciones para mael@clientes.example", "Traer de un archivo");
    expect(onNavigate).toHaveBeenCalledWith({ screen: "receiveAccount", tool: "claude", account: "clientes" });
  });
});
