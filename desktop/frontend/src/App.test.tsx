import { screen, within } from "@testing-library/react";
import { App } from "./App";
import { renderWithBridge } from "./test/render";
import { menuAction, selectOption } from "./test/ui";

const nav = () => within(screen.getByRole("navigation", { name: "Secciones" }));

describe("Inicio y la barra superior", () => {
  it("pregunta qué quieres hacer, con tarjetas y el resumen del diagnóstico", async () => {
    renderWithBridge(<App />);
    expect(screen.getByRole("heading", { name: "¿Qué quieres hacer?" })).toBeInTheDocument();
    const main = within(screen.getByRole("main"));
    expect(await main.findByRole("button", { name: /Llevar mi cuenta a otro equipo.*Claude Code en otro PC/ })).toBeEnabled();
    expect(main.getByRole("button", { name: /Traer conversaciones a este equipo/ })).toBeInTheDocument();
    expect(await main.findByRole("button", { name: /Diagnóstico.*3 avisos/ })).toBeInTheDocument();
    expect(await nav().findByRole("button", { name: "Diagnóstico: 3 avisos" })).toBeInTheDocument();
  });

  it("el selector de herramienta de arriba cambia todas las pantallas; lo que no se puede, desactivado", async () => {
    const { user } = renderWithBridge(<App />);
    expect(await screen.findByRole("combobox", { name: "Herramienta" })).toHaveTextContent("Claude Code");
    await selectOption(user, "Herramienta", /agy/);
    expect(screen.getByText("experimental", { selector: "span" })).toBeInTheDocument();
    const main = within(screen.getByRole("main"));
    expect(main.getByRole("button", { name: /Llevar mi cuenta.*agy no lo permite/ })).toBeDisabled();
    await user.click(nav().getByRole("button", { name: "Mis cuentas" }));
    expect(await screen.findByText("agy no permite tener varias cuentas.")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Usar Claude Code" }));
    expect(await screen.findByRole("listitem", { name: "mael@example.com" })).toBeInTheDocument();
    expect(screen.getByRole("combobox", { name: "Herramienta" })).toHaveTextContent("Claude Code");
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

  it("Mis cuentas → «Llevar a otro equipo» abre «Llevar mi cuenta» con esa cuenta", async () => {
    const { user } = renderWithBridge(<App />);
    await user.click(nav().getByRole("button", { name: "Mis cuentas" }));
    await menuAction(user, "Más acciones para mael@empresa.example", "Llevar a otro equipo");
    expect(await screen.findByRole("combobox", { name: "Cuenta" })).toHaveTextContent("mael@empresa.example");
  });

  it("volver a una pantalla enseña lo guardado al instante: no vuelve a pedir herramientas ni cuentas", async () => {
    const { user, bridge } = renderWithBridge(<App />);
    const tools = vi.spyOn(bridge, "Tools");
    const accounts = vi.spyOn(bridge, "Accounts");
    await user.click(nav().getByRole("button", { name: "Mis cuentas" }));
    await screen.findByRole("listitem", { name: "mael@example.com" });
    const calls = accounts.mock.calls.length;
    await user.click(nav().getByRole("button", { name: "Inicio" }));
    await user.click(nav().getByRole("button", { name: "Mis cuentas" }));
    expect(screen.getByRole("listitem", { name: "mael@example.com" })).toBeInTheDocument();
    await user.click(nav().getByRole("button", { name: "Llevar mi cuenta" }));
    expect(await screen.findByRole("combobox", { name: "Cuenta" })).toBeInTheDocument();
    expect(accounts.mock.calls.length).toBe(calls);
    expect(tools).not.toHaveBeenCalled();
  });
});
