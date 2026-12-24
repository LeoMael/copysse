import { screen, within } from "@testing-library/react";
import { App } from "./App";
import { renderWithBridge } from "./test/render";

const nav = () => within(screen.getByRole("navigation", { name: "Secciones" }));
const topBar = () => within(screen.getByRole("banner", { name: "Barra superior" }));
const title = (name: string) => screen.findByRole("heading", { level: 1, name });

describe("El menú, las pestañas y la barra superior", () => {
  it("cada entrada abre su pantalla, marcada como la actual y con su nombre arriba", async () => {
    const { user } = renderWithBridge(<App />);
    for (const [label, heading] of [["Gestión", "Gestión"], ["Llevar", "Llevar"], ["Traer", "Traer"], ["Servidor", "Servidor: vps"], ["Este equipo", "Este equipo"], ["Inicio", "Inicio"]] as const) {
      await user.click(nav().getByRole("button", { name: label }));
      expect(await title(heading)).toBeInTheDocument();
      expect(nav().getByRole("button", { name: label })).toHaveAttribute("aria-current", "page");
      expect(topBar().getByText(label)).toBeInTheDocument();
    }
  });

  it("arriba no se elige herramienta: dónde estás y el estado del diagnóstico, que lleva a Este equipo", async () => {
    const { user } = renderWithBridge(<App />);
    expect(screen.queryByRole("combobox", { name: "Herramienta" })).toBeNull();
    await user.click(await topBar().findByRole("button", { name: "Diagnóstico: 3 avisos" }));
    expect(await title("Este equipo")).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Diagnóstico" })).toBeInTheDocument();
  });

  it("las pestañas de Gestión, Traer y Servidor, con teclado (flechas, Inicio y Fin) y su panel", async () => {
    const { user } = renderWithBridge(<App />);
    const names = () => screen.getAllByRole("tab").map((t) => t.textContent?.trim());
    await user.click(nav().getByRole("button", { name: "Gestión" }));
    expect(names()).toEqual(["Cuentas", "Skills", "Conversaciones"]);
    expect(screen.getByRole("tab", { name: "Cuentas" })).toHaveAttribute("aria-selected", "true");
    screen.getByRole("tab", { name: "Cuentas" }).focus();
    await user.keyboard("{ArrowRight}");
    expect(screen.getByRole("tab", { name: "Skills" })).toHaveFocus();
    expect(screen.getByRole("tabpanel", { name: "Skills" })).toBeVisible();
    await user.keyboard("{End}");
    expect(screen.getByRole("tab", { name: "Conversaciones" })).toHaveAttribute("aria-selected", "true");
    await user.keyboard("{Home}");
    expect(screen.getByRole("tab", { name: "Cuentas" })).toHaveFocus();
    await user.click(nav().getByRole("button", { name: "Traer" }));
    await screen.findByRole("tab", { name: "De mi servidor" });
    expect(names()).toEqual(["De mi servidor", "De un archivo"]);
    await user.click(nav().getByRole("button", { name: "Servidor" }));
    await screen.findByRole("tab", { name: "Sesiones" });
    expect(names()).toEqual(["Resumen", "Workspaces", "Sesiones", "Conversaciones", "Skills", "Cuentas", "Estado", "Grupos"]);
  });

  it("la herramienta sale de la cuenta: Llevar lista las cuentas de todas, agrupadas", async () => {
    const { user } = renderWithBridge(<App />);
    await user.click(nav().getByRole("button", { name: "Llevar" }));
    await user.click(await screen.findByRole("radio", { name: /^Archivo/ }));
    const picker = await screen.findByRole("combobox", { name: "Cuenta" });
    expect(picker).toHaveTextContent("claude · mael@example.com (principal)");
    await user.click(picker);
    const listbox = await screen.findByRole("listbox");
    const groups = within(listbox).getAllByRole("group").map((g) => g.textContent);
    expect(groups).toEqual([expect.stringMatching(/^CCClaude Code/), expect.stringMatching(/^CXCodex/), expect.stringMatching(/^AGAntigravity.*experimental/)]);
    await user.click(within(listbox).getByRole("option", { name: "agy2 · cuenta 2, Antigravity" }));
    expect(screen.getByRole("combobox", { name: "Cuenta" })).toHaveTextContent("Antigravity");
  });

  it("Gestión → Cuentas → «Llevar a otro equipo» abre Llevar con esa cuenta", async () => {
    const { user } = renderWithBridge(<App />);
    await user.click(nav().getByRole("button", { name: "Gestión" }));
    await user.click(screen.getByRole("tab", { name: "Cuentas" }));
    const claude = within(await screen.findByRole("region", { name: "Claude Code" }));
    await user.click(claude.getByRole("button", { name: "Más acciones para claude-trabajo · mael@empresa.example" }));
    await user.click(await screen.findByRole("menuitem", { name: "Llevar a otro equipo" }));
    expect(await screen.findByRole("combobox", { name: "Cuenta" })).toHaveTextContent("claude-trabajo · mael@empresa.example");
    expect(screen.getByRole("checkbox", { name: "Cuenta" })).toBeChecked();
  });

  it("pasar el trabajo es una acción de Servidor (no del menú) y se vuelve con su enlace", async () => {
    const { user } = renderWithBridge(<App />);
    await user.click((await screen.findAllByRole("button", { name: /^Pasar «.*» al servidor$/ }))[0]!);
    expect(await title("Pasar el trabajo al servidor")).toBeInTheDocument();
    expect(nav().getByRole("button", { name: "Servidor" })).toHaveAttribute("aria-current", "page");
    await user.click(screen.getByRole("button", { name: "Servidor · Sesiones" }));
    expect(await title("Servidor: vps")).toBeInTheDocument();
    expect(await screen.findByRole("tab", { name: "Sesiones" })).toHaveAttribute("aria-selected", "true");
  });

  it("volver a una pantalla enseña lo guardado al instante: no vuelve a pedir herramientas ni cuentas", async () => {
    const { user, bridge } = renderWithBridge(<App />);
    const tools = vi.spyOn(bridge, "Tools");
    const accounts = vi.spyOn(bridge, "Accounts");
    const openAccounts = async () => {
      await user.click(nav().getByRole("button", { name: "Gestión" }));
      await user.click(screen.getByRole("tab", { name: "Cuentas" }));
    };
    await openAccounts();
    await within(await screen.findByRole("region", { name: "Claude Code" })).findByRole("listitem", { name: "claude · mael@example.com" });
    const calls = accounts.mock.calls.length;
    await user.click(nav().getByRole("button", { name: "Inicio" }));
    await openAccounts();
    expect(within(screen.getByRole("region", { name: "Claude Code" })).getByRole("listitem", { name: "claude · mael@example.com" })).toBeInTheDocument();
    await user.click(nav().getByRole("button", { name: "Llevar" }));
    await user.click(await screen.findByRole("checkbox", { name: "Cuenta" }));
    expect(await screen.findAllByRole("combobox", { name: "Cuenta" })).not.toHaveLength(0);
    expect(accounts.mock.calls.length).toBe(calls);
    expect(tools).not.toHaveBeenCalled();
  });
});
