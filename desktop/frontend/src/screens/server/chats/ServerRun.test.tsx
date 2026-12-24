import { screen, waitFor, within } from "@testing-library/react";
import { createMockBridge } from "../../../bridge/mock";
import { renderWithBridge } from "../../../test/render";
import { expectNowhere } from "../../../test/secrets";
import { ServerScreen } from "../ServerScreen";

const open = (tab: "chats" | "spaces" = "chats") => {
  const bridge = createMockBridge({ delayMs: 0, manySpaces: true });
  const start = vi.spyOn(bridge, "StartServerRun");
  return { start, ...renderWithBridge(<ServerScreen tab={tab} tool="claude" onNavigate={vi.fn()} />, bridge) };
};

describe("Usar en el servidor", () => {
  it("con su proyecto: pide la carpeta, se confirma y dice cómo ver el agente", async () => {
    const { user, start } = open();
    await user.click(await screen.findByRole("button", { name: "Usar en el servidor «Refactor del router»" }));
    const dialog = screen.getByRole("dialog", { name: "Usar «Refactor del router» en vps" });
    await user.click(within(dialog).getByRole("button", { name: "Usar en el servidor…" }));
    expect(within(dialog).getByRole("alert")).toHaveTextContent("Elige la carpeta del proyecto");
    expect(start).not.toHaveBeenCalled();
    await user.click(within(dialog).getByRole("button", { name: "Elegir la carpeta…" }));
    await within(dialog).findByRole("button", { name: "Cambiar de carpeta…" });
    await user.click(within(dialog).getByRole("button", { name: "Usar en el servidor…" }));
    expect(start.mock.calls[0]![0]).toMatchObject({ server: "vps", space: "personal", noProject: false, auth: "auto", replace: false });
    expect(start.mock.calls[0]![0].chat).toMatch(/^claude:/);
    expect(await screen.findByText(/¿Usar esta conversación en vps\?/)).toHaveTextContent("se guarda en el workspace personal");
    await user.click(screen.getByRole("button", { name: /^Sí/ }));
    expect(await screen.findByRole("heading", { name: "El trabajo sigue en vps" })).toBeVisible();
    expect(screen.getByRole("button", { name: "Copiar comando para ver el agente" })).toBeEnabled();
  });

  it("sin proyecto no pide carpeta, y se puede iniciar sesión allí", async () => {
    const { user, start } = open();
    await user.click(await screen.findByRole("button", { name: "Usar en el servidor «Refactor del router»" }));
    await user.click(screen.getByRole("radio", { name: /^Sin proyecto/ }));
    await user.click(screen.getByRole("radio", { name: /^Iniciaré sesión yo allí/ }));
    expect(screen.queryByRole("button", { name: "Elegir la carpeta…" })).toBeNull();
    await user.click(screen.getByRole("button", { name: "Usar en el servidor…" }));
    expect(start.mock.calls[0]![0]).toMatchObject({ project: "", noProject: true, auth: "login" });
  });

  it("en un grupo no se ofrece", async () => {
    const { user } = open();
    await user.click(await screen.findByRole("button", { name: "Grupo acme" }));
    await screen.findByRole("region", { name: "Grupo acme" });
    expect(screen.queryByRole("button", { name: /^Usar en el servidor/ })).toBeNull();
  });

  it("algo suelto con frase: se pide y no queda en ningún sitio", async () => {
    const { user, start } = open("spaces");
    const buttons = await screen.findAllByRole("button", { name: /^Usar en el servidor «/ });
    await user.click(buttons[0]!);
    await user.click(screen.getByRole("radio", { name: /^Sin proyecto/ }));
    await user.type(screen.getByLabelText("Su frase"), "una frase muy larga");
    await user.click(screen.getByRole("button", { name: "Usar en el servidor…" }));
    await waitFor(() => expect(start).toHaveBeenCalled());
    expect(start.mock.calls[0]![0]).toMatchObject({ space: "" });
    expect(start.mock.calls[0]![0].chat).toMatch(/^l-/);
    expect(start.mock.calls[0]![1]).toBe("una frase muy larga");
    expectNowhere("una frase muy larga");
  });
});
