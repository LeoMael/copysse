import { screen, waitFor, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { PICKS } from "../../bridge/mock/data";
import { renderWithBridge } from "../../test/render";
import { menuAction } from "../../test/ui";
import { AccountsPanel } from "./AccountsPanel";

const render = (bridge = createMockBridge({ delayMs: 0 }), tool?: string) =>
  renderWithBridge(<AccountsPanel tool={tool} onNavigate={() => {}} />, bridge);
const section = async (toolName: string) => within(await screen.findByRole("region", { name: toolName }));
const cardIn = async (toolName: string, name: string) => (await section(toolName)).findByRole("listitem", { name });
type User = ReturnType<typeof renderWithBridge>["user"];

async function confirm(user: User, name: string) {
  const dialog = await screen.findByRole("dialog", { name });
  await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
  return dialog;
}

describe("Gestión → Cuentas: todas las herramientas a la vista", () => {
  it("muestra Claude Code, Codex y Antigravity a la vez, cada una con su icono, y permite filtrar con un clic", async () => {
    const { user } = render();
    expect(await cardIn("Claude Code", "claude · mael@example.com")).toBeInTheDocument();
    expect(await cardIn("Codex", "codex-trabajo · mael@empresa.example")).toBeInTheDocument();
    expect(await cardIn("Antigravity", "agy2 · cuenta 2")).toBeInTheDocument();
    expect(screen.queryByRole("region", { name: /^agy/ })).toBeNull();
    // Cada herramienta con su monograma y su tono (sin logotipos).
    const header = (name: string) => screen.getByRole("heading", { name, level: 2 }).parentElement!;
    expect(header("Claude Code").querySelector("[data-tool-tone=claude]")).toHaveTextContent("CC");
    expect(header("Codex").querySelector("[data-tool-tone=codex]")).toHaveTextContent("CX");
    expect(header("Antigravity").querySelector("[data-tool-tone=agy]")).toHaveTextContent("AG");
    expect(within(header("Antigravity")).getByText("experimental")).toBeInTheDocument();

    const filters = within(screen.getByRole("group", { name: "Filtrar por herramienta" }));
    await user.click(filters.getByRole("button", { name: /^Antigravity/ }));
    expect(screen.queryByRole("region", { name: "Claude Code" })).toBeNull();
    expect(screen.getByRole("region", { name: "Antigravity" })).toBeInTheDocument();

    await user.click(filters.getByRole("button", { name: /^Todas/ }));
    expect(screen.getByRole("region", { name: "Claude Code" })).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "Codex" })).toBeInTheDocument();
  });

  it("permite elegir la herramienta al añadir cuentas o pulsar «Añadir» directo en una sección", async () => {
    const { user, bridge } = render();
    const add = vi.spyOn(bridge, "StartAddAccounts");
    await user.click(await screen.findByRole("button", { name: "Añadir cuenta de Antigravity" }));
    const panel = screen.getByRole("region", { name: "Añadir cuentas" });
    expect(within(panel).getByRole("list", { name: "Nombres de las cuentas nuevas" })).toHaveTextContent("agy3");
    await user.click(within(panel).getByRole("radio", { name: /Codex/ }));
    expect(within(panel).getByRole("list", { name: "Nombres de las cuentas nuevas" })).toHaveTextContent("codex2");
    await user.click(within(panel).getByRole("button", { name: "Crear la cuenta" }));
    expect(add).toHaveBeenCalledWith("codex", 1);
  });
});

describe("Gestión → Cuentas: vista «Lista» o «Tarjetas»", () => {
  it("las tarjetas tienen la misma información y la misma regla (una acción visible y «…»); la elección se recuerda", async () => {
    const { user, unmount } = render();
    const views = within(await screen.findByRole("group", { name: "Vista" }));
    expect(views.getByRole("button", { name: "Lista" })).toHaveAttribute("aria-pressed", "true");
    await user.click(views.getByRole("button", { name: "Tarjetas" }));
    expect(views.getByRole("button", { name: "Tarjetas" })).toHaveAttribute("aria-pressed", "true");
    const trabajo = await cardIn("Claude Code", "claude-trabajo · mael@empresa.example");
    expect(trabajo).toHaveTextContent(/claude-trabajo.*Llave guardada \(sin comprobar\)/);
    expect(within(trabajo).getByRole("button", { name: "Comprobar claude-trabajo · mael@empresa.example" })).toHaveAttribute("data-variant", "secondary");
    await user.click(within(trabajo).getByRole("button", { name: "Más acciones para claude-trabajo · mael@empresa.example" }));
    await user.click(await screen.findByRole("menuitem", { name: "Detalles" }));
    expect(await screen.findByRole("dialog", { name: "claude-trabajo · mael@empresa.example" })).toBeInTheDocument();
    unmount();
    render();
    expect(within(await screen.findByRole("group", { name: "Vista" })).getByRole("button", { name: "Tarjetas" })).toHaveAttribute("aria-pressed", "true");
  });

  it("sin almacenamiento (o con un valor que ya no vale) empieza en «Lista» y no falla", async () => {
    localStorage.setItem("copysse.accounts.view", "mosaico");
    const first = render();
    expect(within(await screen.findByRole("group", { name: "Vista" })).getByRole("button", { name: "Lista" })).toHaveAttribute("aria-pressed", "true");
    first.unmount();
    const spy = vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => { throw new Error("bloqueado"); });
    const set = vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => { throw new Error("bloqueado"); });
    const { user } = render();
    const views = within(await screen.findByRole("group", { name: "Vista" }));
    expect(views.getByRole("button", { name: "Lista" })).toHaveAttribute("aria-pressed", "true");
    await user.click(views.getByRole("button", { name: "Tarjetas" }));
    expect(views.getByRole("button", { name: "Tarjetas" })).toHaveAttribute("aria-pressed", "true");
    spy.mockRestore();
    set.mockRestore();
  });

  it("desde Inicio, con una herramienta, se abre filtrada por ella", async () => {
    render(undefined, "codex");
    expect(await screen.findByRole("region", { name: "Codex" })).toBeInTheDocument();
    expect(screen.queryByRole("region", { name: "Claude Code" })).toBeNull();
  });
});

describe("Gestión → Cuentas: una fila por cuenta con la acción que toca", () => {
  it("cada cuenta por su correo (o su comando), con su comando, estado, conversaciones y si es la principal", async () => {
    render();
    const personal = await cardIn("Claude Code", "claude · mael@example.com");
    expect(within(personal).getByText("claude", { selector: "code" })).toBeInTheDocument();
    expect(personal).toHaveTextContent("Sesión iniciada");
    expect(personal).toHaveTextContent("4 conversaciones");
    expect(personal).toHaveTextContent("Principal");
    expect(personal).not.toHaveTextContent("Por defecto");
    expect(within(personal).queryByRole("button", { name: /Usar claude · mael@example\.com/ })).toBeNull();
    const trabajo = await cardIn("Claude Code", "claude-trabajo · mael@empresa.example");
    expect(within(trabajo).getByText("claude-trabajo", { selector: "code" })).toBeInTheDocument();
    expect(trabajo).not.toHaveTextContent("Principal");
    // El mismo correo que la principal: se distingue por su comando.
    const clientes = await cardIn("Claude Code", "claude-clientes · mael@example.com");
    expect(within(clientes).getByText("claude-clientes", { selector: "code" })).toBeInTheDocument();
    expect(within(clientes).getByText("mael@example.com")).toBeInTheDocument();
  });

  it("cada fila tiene como mucho una acción a la vista, siempre secundaria, y el resto en «…»", async () => {
    render();
    const rows = await (await section("Claude Code")).findAllByRole("listitem");
    for (const row of rows) {
      // «Consultar lo que le queda» es de las barras de uso (un enlace), no una acción de la cuenta.
      const visible = within(row).getAllByRole("button").filter((b) => !/^Más acciones|¿Qué hago\?|lo que le queda a /.test(b.getAttribute("aria-label") ?? b.textContent ?? ""));
      expect(visible.length).toBeLessThanOrEqual(1);
      visible.forEach((b) => expect(b).toHaveAttribute("data-variant", "secondary"));
    }
  });

  it("con llave guardada: «Llave guardada (sin comprobar)» (no «Sesión iniciada»), «vía llave de acceso» y «Comprobar» a la vista", async () => {
    const { user } = render();
    const trabajo = await cardIn("Claude Code", "claude-trabajo · mael@empresa.example");
    expect(trabajo).toHaveTextContent("Llave guardada (sin comprobar)");
    expect(trabajo).not.toHaveTextContent("Sesión iniciada");
    expect(within(trabajo).getByText(/vía llave de acceso/)).toBeInTheDocument();
    expect(within(trabajo).getByRole("button", { name: "Comprobar claude-trabajo · mael@empresa.example" })).toBeInTheDocument();
    const help = within(trabajo).getByRole("button", { name: "¿Qué hago?" });
    expect(help).toHaveAttribute("aria-expanded", "false");
    expect(within(trabajo).getByText(/Solo se comprobó la forma de la llave/)).not.toBeVisible();
    await user.click(help);
    expect(help).toHaveAttribute("aria-expanded", "true");
    expect(within(trabajo).getByText(/Solo se comprobó la forma de la llave/)).toBeVisible();
    const personal = await cardIn("Claude Code", "claude · mael@example.com");
    expect(within(personal).queryByText(/vía llave de acceso/)).toBeNull();
    expect(within(personal).queryByRole("button", { name: "¿Qué hago?" })).toBeNull();
    expect(within(personal).getByRole("button", { name: "Llevar claude · mael@example.com a otro equipo" })).toBeInTheDocument();
    expect(within(personal).queryByRole("button", { name: /^Comprobar/ })).toBeNull();
    expect(document.body).not.toHaveTextContent(/Verificad/);
  });

  it("acción principal «Usar por defecto» cambia la cuenta activa (y la vista se actualiza sola)", async () => {
    const { user } = render();
    await user.click(await screen.findByRole("button", { name: "Usar claude-clientes · mael@example.com por defecto" }));
    const dialog = await screen.findByRole("dialog", { name: "Usar claude-clientes · mael@example.com por defecto" });
    await user.click(await within(dialog).findByRole("button", { name: "Cerrar" }));
    await waitFor(async () => expect(await cardIn("Claude Code", "claude-clientes · mael@example.com")).toHaveTextContent("Por defecto"));
    expect(await cardIn("Claude Code", "claude · mael@example.com")).not.toHaveTextContent("Por defecto");
    expect(within(await cardIn("Claude Code", "claude · mael@example.com")).getByRole("button", { name: "Usar claude · mael@example.com por defecto" })).toBeInTheDocument();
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
    const c3 = await cardIn("Claude Code", "claude3 · cuenta 3");
    expect(c3).toHaveTextContent("Sin iniciar");
    expect(within(c3).getByRole("button", { name: "Iniciar sesión en claude3 · cuenta 3" })).toBeInTheDocument();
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
    expect(await cardIn("Claude Code", "claude-pruebas · cuenta pruebas")).toHaveTextContent("Sin iniciar");
  });

  it("quitar (menú «…») pasa la casilla de logout y exige confirmar el peligro", async () => {
    const { user, bridge } = render();
    const rm = vi.spyOn(bridge, "StartRemoveAccount");
    const claude = await section("Claude Code");
    await user.click(claude.getByRole("button", { name: "Más acciones para claude-trabajo · mael@empresa.example" }));
    await user.click(await screen.findByRole("menuitem", { name: "Quitar…" }));
    await user.click(screen.getByRole("checkbox", { name: /logout/ }));
    await user.click(screen.getByRole("button", { name: "Continuar…" }));
    expect(rm).toHaveBeenCalledWith("claude", "trabajo", true);
    const dialog = await screen.findByRole("dialog", { name: "Quitar claude-trabajo · mael@empresa.example" });
    const yes = await within(dialog).findByRole("button", { name: "Sí, continuar" });
    expect(yes).toBeDisabled();
    await user.click(within(dialog).getByRole("checkbox", { name: "Entiendo el riesgo" }));
    await user.click(yes);
    expect(await within(dialog).findByText("Cuenta «trabajo» quitada.")).toBeInTheDocument();
  });

  it("la principal no se puede quitar; «Detalles» enseña la carpeta fuera de la tarjeta", async () => {
    const { user } = render();
    const claude = await section("Claude Code");
    await user.click(claude.getByRole("button", { name: "Más acciones para claude · mael@example.com" }));
    expect(screen.queryByRole("menuitem", { name: "Quitar…" })).toBeNull();
    await user.click(screen.getByRole("menuitem", { name: "Detalles" }));
    const dialog = await screen.findByRole("dialog", { name: "claude · mael@example.com" });
    expect(dialog).toHaveTextContent("/home/mael/.claude");
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("«Llevar a otro equipo» y «Traer de un archivo» llevan a su pantalla con esa cuenta", async () => {
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<AccountsPanel tool="claude" onNavigate={onNavigate} />);
    const claude = await section("Claude Code");
    await user.click(claude.getByRole("button", { name: "Más acciones para claude-trabajo · mael@empresa.example" }));
    await user.click(await screen.findByRole("menuitem", { name: "Llevar a otro equipo" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "send", what: "account", tool: "claude", account: "trabajo" });
    await menuAction(user, "Más acciones para claude-clientes · mael@example.com", "Traer de un archivo");
    expect(onNavigate).toHaveBeenCalledWith({ screen: "receive", tab: "file", what: "account", tool: "claude", account: "clientes" });
  });
});

describe("Gestión → Cuentas: sesión copiada que se cerró en este equipo (cualquier herramienta)", () => {
  it("lo dice claro, explica en una línea qué hacer y «Volver a copiar mi sesión» abre el archivo y lleva a «Traer mi cuenta»", async () => {
    const onNavigate = vi.fn();
    const bridge = createMockBridge({ delayMs: 0 });
    const pick = vi.spyOn(bridge, "PickFile");
    const { user } = renderWithBridge(<AccountsPanel tool="codex" onNavigate={onNavigate} />, bridge);
    const closed = await cardIn("Codex", "codex-trabajo · mael@empresa.example");
    expect(closed).toHaveTextContent("Sesión cerrada en este equipo");
    await user.click(within(closed).getByRole("button", { name: "¿Qué hago?" }));
    expect(within(closed).getByText(/^En el otro equipo: Llevar → Cuenta → Copiar mi sesión\. Aquí: Traer → De un archivo/)).toBeVisible();
    expect(closed).not.toHaveTextContent(/vía llave de acceso/);
    expect(within(closed).queryByRole("button", { name: /Iniciar sesión/ })).toBeNull();
    const cta = within(closed).getByRole("button", { name: "Volver a copiar mi sesión en codex-trabajo · mael@empresa.example" });
    expect(cta).toHaveAttribute("data-variant", "secondary");
    await user.click(cta);
    expect(pick).toHaveBeenCalledWith(expect.any(String), "*.copysse-auth");
    await waitFor(() => expect(onNavigate).toHaveBeenCalledWith({ screen: "receive", tab: "file", what: "account", tool: "codex", account: "trabajo", path: PICKS.authFile }));
  });

  it("si no eliges archivo, abre igualmente «Traer mi cuenta» con esa cuenta", async () => {
    const onNavigate = vi.fn();
    const bridge = { ...createMockBridge({ delayMs: 0 }), PickFile: async () => "" };
    const { user } = renderWithBridge(<AccountsPanel tool="codex" onNavigate={onNavigate} />, bridge);
    const codex = await section("Codex");
    await user.click(codex.getByRole("button", { name: "Volver a copiar mi sesión en codex-trabajo · mael@empresa.example" }));
    await waitFor(() => expect(onNavigate).toHaveBeenCalledWith({ screen: "receive", tab: "file", what: "account", tool: "codex", account: "trabajo" }));
  });

  it("una herramienta que no sabe iniciar sesión sola (Codex) no ofrece «Iniciar sesión»: sin sesión, «Traer mi cuenta»", async () => {
    const onNavigate = vi.fn();
    const base = createMockBridge({ delayMs: 0 });
    const bridge = { ...base, Accounts: async (t: string) => (await base.Accounts(t)).map((a) => (a.tool === "codex" && a.name === "trabajo" ? { ...a, sessionClosed: false, auth: "sin sesión" } : a)) };
    const { user } = renderWithBridge(<AccountsPanel tool="codex" onNavigate={onNavigate} />, bridge);
    const c = await cardIn("Codex", "codex-trabajo · mael@empresa.example");
    expect(c).toHaveTextContent("Sin iniciar");
    expect(within(c).queryByRole("button", { name: /Iniciar sesión/ })).toBeNull();
    await user.click(within(c).getByRole("button", { name: "Traer codex-trabajo · mael@empresa.example de un archivo" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "receive", tab: "file", what: "account", tool: "codex", account: "trabajo" });
    await user.click(within(await cardIn("Codex", "codex · mael@example.com")).getByRole("button", { name: "Más acciones para codex · mael@example.com" }));
    expect(screen.queryByRole("menuitem", { name: /Iniciar sesión/ })).toBeNull();
    expect(screen.queryByRole("menuitem", { name: /Comprobar/ })).toBeNull();
  });
});
