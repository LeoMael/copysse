import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { AccountsPanel } from "./AccountsPanel";

const base = () => createMockBridge({ delayMs: 0 });

describe("Gestión → Cuentas: estados vacíos", () => {
  it("una herramienta con solo la principal explica para qué sirve añadir otra", async () => {
    const b = base();
    renderWithBridge(<AccountsPanel tool="" onNavigate={() => {}} />,
      { ...b, Accounts: async (t: string) => (await b.Accounts(t)).filter((a) => !(a.tool === "codex" && !a.main)) });
    const codex = within(await screen.findByRole("region", { name: "Codex" }));
    expect(await codex.findAllByRole("listitem")).toHaveLength(1);
    expect(codex.getByText(/Solo tienes la principal\. Añade otra para usar dos cuentas de Codex/)).toBeInTheDocument();
    expect(within(screen.getByRole("region", { name: "Claude Code" })).queryByText(/Solo tienes la principal/)).toBeNull();
  });

  it("una herramienta sin cuentas lo dice y ofrece añadir la primera", async () => {
    const b = base();
    const { user } = renderWithBridge(<AccountsPanel tool="" onNavigate={() => {}} />,
      { ...b, Accounts: async (t: string) => (await b.Accounts(t)).filter((a) => a.tool !== "agy") });
    const agy = within(await screen.findByRole("region", { name: "Antigravity" }));
    expect(await agy.findByText("Todavía no hay cuentas de Antigravity.")).toBeInTheDocument();
    await user.click(agy.getByRole("button", { name: "Añadir cuentas" }));
    expect(within(screen.getByRole("region", { name: "Añadir cuentas" })).getByRole("radio", { name: /Antigravity/ })).toBeChecked();
  });

  it("sin herramientas con cuentas: lo explica y lleva a Este equipo", async () => {
    const b = base();
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<AccountsPanel tool="" onNavigate={onNavigate} />,
      { ...b, Tools: async () => (await b.Tools()).map((t) => ({ ...t, caps: { ...t.caps, accounts: false } })) });
    expect(await screen.findByText("Ninguna herramienta de este equipo admite varias cuentas.")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Añadir cuentas" })).toBeNull();
    await user.click(screen.getByRole("button", { name: "Ver el diagnóstico" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "device" });
  });
});
