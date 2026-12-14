import { screen, waitFor, within } from "@testing-library/react";
import type { Bridge } from "../../bridge/api";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { AccountsPanel } from "../accounts/AccountsPanel";
import { HomeUsage } from "./HomeUsage";

describe("Lo que les queda a las cuentas", () => {
  it("Inicio: primero las que tienen dato, con cada límite, cuándo se renueva y de cuándo es el dato", async () => {
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<HomeUsage onNavigate={onNavigate} />, createMockBridge({ delayMs: 0 }));
    const region = await screen.findByRole("region", { name: "Lo que te queda" });
    const items = await within(region).findAllByRole("listitem");
    // Claude personal y clientes y la principal de Codex tienen dato; Claude trabajo y Codex trabajo, no; Antigravity no sale.
    expect(items).toHaveLength(5);
    const [first, second, third, fourth] = items as [HTMLElement, HTMLElement, HTMLElement, HTMLElement];
    expect(within(first).getByText("claude")).toBeInTheDocument();
    const meters = within(first).getAllByRole("meter");
    expect(meters.map((m) => m.getAttribute("aria-valuenow"))).toEqual(["77", "52"]);
    expect(meters[0]).toHaveAccessibleName("Lo que queda: 5 h");
    expect(meters[0]?.getAttribute("aria-valuetext")).toMatch(/^5 h: queda el 77 %\. Se renueva a las \d\d:\d\d\.$/);
    expect(within(first).getByText(/^Dato de hace 4 minutos$/)).toBeInTheDocument();
    // Casi sin semana: en rojo, y también la de Opus agotada.
    expect(within(second).getAllByRole("meter").map((m) => m.getAttribute("aria-valuenow"))).toEqual(["36", "7", "0"]);
    expect(within(second).getByText("Semana · Opus")).toBeInTheDocument();
    // El dato viejo de Codex ya se renovó: queda todo.
    expect(within(third).getAllByText("Ya se renovó")).toHaveLength(2);
    expect(within(third).getByText("Codex · plan plus")).toBeInTheDocument();
    expect(within(fourth).getByText("Aún sin dato de uso: aparece cuando uses la cuenta.")).toBeInTheDocument();
    await user.click(within(region).getByRole("button", { name: "Ir a Cuentas" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "manage", tab: "accounts" });
  });

  it("Inicio: si ninguna herramienta lo apunta, la sección no sale", async () => {
    const base = createMockBridge({ delayMs: 0 });
    const usage = vi.fn(async () => [{ tool: "agy", name: "default", state: "unsupported" as const, readAt: "", plan: "", windows: [], error: "" }]);
    const bridge: Bridge = { ...base, AccountsUsage: usage };
    renderWithBridge(<HomeUsage onNavigate={() => {}} />, bridge);
    await waitFor(() => expect(usage).toHaveBeenCalled());
    await waitFor(() => expect(screen.queryByRole("region", { name: "Lo que te queda" })).toBeNull());
  });

  it("Gestión → Cuentas: cada cuenta con sus barras; las de Antigravity, sin nada", async () => {
    renderWithBridge(<AccountsPanel onNavigate={() => {}} />, createMockBridge({ delayMs: 0 }));
    const claude = within(await screen.findByRole("region", { name: "Claude Code" }));
    const personal = await claude.findByRole("listitem", { name: "claude · mael@example.com" });
    expect((await within(personal).findAllByRole("meter")).map((m) => m.getAttribute("aria-valuenow"))).toEqual(["77", "52"]);
    const agy = within(await screen.findByRole("region", { name: "Antigravity" }));
    expect(within(await agy.findByRole("listitem", { name: "agy2 · cuenta 2" })).queryByRole("meter")).toBeNull();
  });
});
