import { screen, within } from "@testing-library/react";
import { App } from "./App";
import { renderWithBridge } from "./test/render";

const nav = () => within(screen.getByRole("navigation", { name: "Secciones" }));

const topBar = () => within(screen.getByRole("banner", { name: "Barra superior" }));

describe("Inicio y la barra superior", () => {
  it("pregunta qué quieres hacer, con tarjetas y el estado del equipo (cuentas, diagnóstico y preparación)", async () => {
    renderWithBridge(<App />);
    expect(screen.getByRole("heading", { name: "¿Qué quieres hacer?" })).toBeInTheDocument();
    const main = within(screen.getByRole("main"));
    expect(await main.findByRole("button", { name: /Llevar mi cuenta a otro equipo.*Para usar Claude Code o Codex en otro PC/ })).toBeEnabled();
    const accounts = await main.findByRole("region", { name: "Tus cuentas" });
    expect(await within(accounts).findByRole("list", { name: "Cuentas de Codex" })).toBeInTheDocument();
    expect(accounts).toHaveTextContent("2 cuentas sin sesión");
    expect(main.getByRole("button", { name: /Traer conversaciones a este equipo/ })).toBeInTheDocument();
    expect(await main.findByRole("button", { name: /Diagnóstico.*3 avisos/ })).toBeInTheDocument();
    expect(await main.findByRole("button", { name: /Preparar este equipo.*Falta 1 paso/ })).toBeInTheDocument();
  });

  it("arriba no se elige herramienta: dónde estás y el estado del diagnóstico, que lleva a Diagnóstico", async () => {
    const { user } = renderWithBridge(<App />);
    expect(screen.queryByRole("combobox", { name: "Herramienta" })).toBeNull();
    expect(topBar().getByText("Inicio")).toBeInTheDocument();
    // El estado está solo arriba (no también al pie de la barra lateral).
    expect(nav().queryByRole("button", { name: /Diagnóstico:/ })).toBeNull();
    await user.click(await topBar().findByRole("button", { name: "Diagnóstico: 3 avisos" }));
    expect(await screen.findByRole("heading", { name: "Diagnóstico" })).toBeInTheDocument();
    expect(topBar().getByText("Diagnóstico")).toBeInTheDocument();
  });

  it("la herramienta sale de la cuenta: «Llevar conversaciones» lista las cuentas de todas, agrupadas", async () => {
    const { user } = renderWithBridge(<App />);
    await user.click(nav().getByRole("button", { name: "Llevar conversaciones" }));
    const picker = await screen.findByRole("combobox", { name: "Cuenta" });
    expect(picker).toHaveTextContent("mael@example.com (principal)");
    await user.click(picker);
    const listbox = await screen.findByRole("listbox");
    const groups = within(listbox).getAllByRole("group").map((g) => g.textContent);
    expect(groups).toEqual([expect.stringMatching(/^CCClaude Code/), expect.stringMatching(/^CXCodex/), expect.stringMatching(/^AGAntigravity.*experimental/)]);
    await user.click(within(listbox).getByRole("option", { name: "agy2, Antigravity" }));
    expect(screen.getByRole("combobox", { name: "Cuenta" })).toHaveTextContent("Antigravity");
  });

  it("las tarjetas y la barra lateral llevan a cada pantalla (una sola pantalla por tarea)", async () => {
    const { user } = renderWithBridge(<App />);
    await user.click(await screen.findByRole("button", { name: /Llevar mi cuenta a otro equipo/ }));
    expect(await screen.findByRole("heading", { name: "Llevar mi cuenta a otro equipo" })).toBeInTheDocument();
    expect(nav().getByRole("button", { name: "Llevar mi cuenta" })).toHaveAttribute("aria-current", "page");
    await user.click(nav().getByRole("button", { name: "Traer conversaciones" }));
    expect(screen.getByRole("heading", { name: "Traer conversaciones a este equipo" })).toBeInTheDocument();
    await user.click(nav().getByRole("button", { name: "Llevar conversaciones" }));
    expect(screen.getByRole("heading", { name: "Llevar conversaciones a otro equipo" })).toBeInTheDocument();
  });

  it("«Tu servidor» en la barra lateral: Mi servidor y sus tareas llevan a cada pantalla con el servidor ya elegido", async () => {
    const { user } = renderWithBridge(<App />);
    await user.click(nav().getByRole("button", { name: "Mi servidor" }));
    expect(await screen.findByRole("heading", { level: 1, name: "Mi servidor" })).toBeInTheDocument();
    expect(topBar().getByText("Mi servidor")).toBeInTheDocument();
    await user.click(await screen.findByRole("button", { name: /^Traer mi cuenta desde el servidor/ }));
    expect(await screen.findByRole("button", { name: "Desde mi servidor (vps)" })).toHaveAttribute("aria-pressed", "true");
    await user.click(nav().getByRole("button", { name: "Conversaciones en tu servidor" }));
    expect(await screen.findByRole("heading", { name: "Conversaciones en tu servidor" })).toBeInTheDocument();
  });

  it("«En tu servidor» se abre desde la barra lateral, Inicio y Mi servidor", async () => {
    const { user } = renderWithBridge(<App />);
    const opened = () => screen.findByRole("heading", { level: 1, name: "En tu servidor" });
    await user.click(nav().getByRole("button", { name: "En tu servidor" }));
    expect(await opened()).toBeInTheDocument();
    expect(topBar().getByText("En tu servidor")).toBeInTheDocument();
    for (const link of ["Ver todo lo que hay allí", "Ver lo que hay en tu servidor"]) {
      await user.click(nav().getByRole("button", { name: "Inicio" }));
      await user.click(await screen.findByRole("button", { name: link }));
      expect(await opened()).toBeInTheDocument();
    }
    await user.click(nav().getByRole("button", { name: "Mi servidor" }));
    await user.click(await screen.findByRole("button", { name: /^Lo que hay en tu servidor/ }));
    expect(await opened()).toBeInTheDocument();
  });

  it("Mis cuentas → «Llevar a otro equipo» abre «Llevar mi cuenta» con esa cuenta", async () => {
    const { user } = renderWithBridge(<App />);
    await user.click(nav().getByRole("button", { name: "Mis cuentas" }));
    const claudeSec = within(await screen.findByRole("region", { name: "Claude Code" }));
    await user.click(claudeSec.getByRole("button", { name: "Más acciones para mael@empresa.example" }));
    await user.click(await screen.findByRole("menuitem", { name: "Llevar a otro equipo" }));
    expect(await screen.findByRole("combobox", { name: "Cuenta" })).toHaveTextContent("mael@empresa.example");
  });

  it("volver a una pantalla enseña lo guardado al instante: no vuelve a pedir herramientas ni cuentas", async () => {
    const { user, bridge } = renderWithBridge(<App />);
    const tools = vi.spyOn(bridge, "Tools");
    const accounts = vi.spyOn(bridge, "Accounts");
    await user.click(nav().getByRole("button", { name: "Mis cuentas" }));
    await within(await screen.findByRole("region", { name: "Claude Code" })).findByRole("listitem", { name: "mael@example.com" });
    const calls = accounts.mock.calls.length;
    await user.click(nav().getByRole("button", { name: "Inicio" }));
    await user.click(nav().getByRole("button", { name: "Mis cuentas" }));
    expect(within(screen.getByRole("region", { name: "Claude Code" })).getByRole("listitem", { name: "mael@example.com" })).toBeInTheDocument();
    await user.click(nav().getByRole("button", { name: "Llevar mi cuenta" }));
    expect(await screen.findByRole("combobox", { name: "Cuenta" })).toBeInTheDocument();
    expect(accounts.mock.calls.length).toBe(calls);
    expect(tools).not.toHaveBeenCalled();
  });
});
