import { screen, within } from "@testing-library/react";
import { App } from "./App";
import { renderWithBridge } from "./test/render";

describe("Inicio", () => {
  it("pregunta qué quieres hacer, con tarjetas y el resumen del diagnóstico", async () => {
    const { user } = renderWithBridge(<App />);
    expect(screen.getByRole("heading", { name: "¿Qué quieres hacer?" })).toBeInTheDocument();
    const cards = screen.getByRole("main");
    expect(await within(cards).findByRole("button", { name: /Llevar mi cuenta a otro equipo.*Claude Code en otro PC/ })).toBeEnabled();
    expect(within(cards).getByRole("button", { name: /Traer conversaciones a este equipo/ })).toBeInTheDocument();
    expect(await within(cards).findByRole("button", { name: /Diagnóstico.*3 avisos/ })).toBeInTheDocument();
    await user.selectOptions(screen.getByLabelText("Herramienta"), "agy");
    expect(screen.getByText("experimental", { selector: ".badge" })).toBeInTheDocument();
    expect(within(cards).getByRole("button", { name: /Llevar mi cuenta.*agy no lo permite/ })).toBeDisabled();
  });

  it("las tarjetas y la barra lateral llevan a los asistentes", async () => {
    const { user } = renderWithBridge(<App />);
    await user.click(await screen.findByRole("button", { name: /Llevar mi cuenta a otro equipo/ }));
    expect(await screen.findByRole("heading", { name: /Paso 1 de 5.*Qué cuenta/ })).toBeInTheDocument();
    await user.click(within(screen.getByRole("navigation")).getByRole("button", { name: "Traer conversaciones" }));
    expect(screen.getByRole("heading", { name: "Traer conversaciones a este equipo" })).toBeInTheDocument();
  });

  it("Mis cuentas → Llevar a otro equipo abre el asistente A con esa cuenta", async () => {
    const { user } = renderWithBridge(<App />);
    await user.click(within(screen.getByRole("navigation")).getByRole("button", { name: "Mis cuentas" }));
    await user.click(await screen.findByRole("button", { name: "Llevar mael@empresa.example a otro equipo" }));
    expect(await screen.findByRole("radio", { name: /mael@empresa\.example/ })).toBeChecked();
  });
});
