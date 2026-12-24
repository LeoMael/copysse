import { screen, waitFor, within } from "@testing-library/react";
import type { Bridge } from "../../bridge/api";
import { createMockBridge } from "../../bridge/mock";
import { LIVE_USAGE_KEY } from "../../lib/liveUsage";
import { renderWithBridge } from "../../test/render";
import { AccountsPanel } from "../accounts/AccountsPanel";
import { HomeUsage } from "./HomeUsage";

describe("Lo que les queda a las cuentas", () => {
  it("Inicio: primero las que tienen dato, con cada límite, cuándo se renueva y de cuándo es el dato", async () => {
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<HomeUsage onNavigate={onNavigate} />, createMockBridge({ delayMs: 0 }));
    const region = await screen.findByRole("region", { name: "Lo que te queda" });
    const items = await within(region).findAllByRole("listitem");
    // Con dato: Claude personal y clientes y la principal de Codex; en vivo: las dos de Antigravity; sin dato: los «trabajo».
    expect(items).toHaveLength(7);
    const [first, second, third, , , sixth] = items as HTMLElement[] as [HTMLElement, HTMLElement, HTMLElement, HTMLElement, HTMLElement, HTMLElement];
    expect(within(first).getByText("claude")).toBeInTheDocument();
    const meters = within(first).getAllByRole("meter");
    expect(meters.map((m) => m.getAttribute("aria-valuenow"))).toEqual(["77", "52"]);
    expect(meters[0]).toHaveAccessibleName("Lo que queda: 5 h");
    expect(meters[0]?.getAttribute("aria-valuetext")).toMatch(/^5 h: queda el 77 %\. Se renueva (?:mañana )?a las \d\d:\d\d\.$/);
    expect(within(first).getByText(/^Dato de hace 4 minutos$/)).toBeInTheDocument();
    // Casi sin semana: en rojo, y también la de Opus agotada.
    expect(within(second).getAllByRole("meter").map((m) => m.getAttribute("aria-valuenow"))).toEqual(["36", "7", "0"]);
    expect(within(second).getByText("Semana · Opus")).toBeInTheDocument();
    // El dato viejo de Codex ya se renovó: queda todo.
    expect(within(third).getAllByText("Ya se renovó")).toHaveLength(2);
    expect(within(third).getByText("Codex · plan plus")).toBeInTheDocument();
    expect(within(sixth).getByText("Aún sin dato de uso: aparece cuando uses la cuenta.")).toBeInTheDocument();
    await user.click(within(region).getByRole("button", { name: "Ir a Cuentas" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "manage", tab: "accounts" });
  });

  it("Antigravity, al pulsar: no pregunta hasta «Consultar ahora»; luego sus barras por grupo y «Volver a consultar»", async () => {
    const base = createMockBridge({ delayMs: 0 });
    const probe = vi.fn(base.AccountUsageProbe);
    const { user } = renderWithBridge(<HomeUsage onNavigate={() => {}} />, { ...base, AccountUsageProbe: probe });
    const ask = await screen.findByRole("button", { name: "Consultar lo que le queda a agy · cuenta principal" });
    expect(probe).not.toHaveBeenCalled();
    await user.click(ask);
    const again = await screen.findByRole("button", { name: "Volver a consultar lo que le queda a agy · cuenta principal" });
    expect(probe).toHaveBeenCalledWith("agy", "default");
    const card = again.closest("li") as HTMLElement;
    expect(within(card).getAllByRole("meter").map((m) => m.getAttribute("aria-label"))).toEqual([
      "Lo que queda: 5 h · Gemini", "Lo que queda: Semana · Gemini", "Lo que queda: 5 h · Claude y GPT", "Lo que queda: Semana · Claude y GPT"]);
    expect(within(card).getByText(/^Preguntado /)).toBeInTheDocument();
    await user.click(again);
    await waitFor(() => expect(probe).toHaveBeenCalledTimes(2));
    // La cuenta 2 falla: lo dice y deja reintentar.
    await user.click(screen.getByRole("button", { name: "Consultar lo que le queda a agy2 · cuenta 2" }));
    expect(await screen.findByText(/^No se pudo preguntar: Antigravity 1\.5\.16 no sabe/)).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Volver a consultar lo que le queda a agy2 · cuenta 2" })).toBeInTheDocument();
  });

  it("Antigravity, automático (Ajustes): pregunta solo, sin botón de consultar", async () => {
    localStorage.setItem(LIVE_USAGE_KEY, "auto");
    const base = createMockBridge({ delayMs: 0 });
    const probe = vi.fn(base.AccountUsageProbe);
    renderWithBridge(<HomeUsage onNavigate={() => {}} />, { ...base, AccountUsageProbe: probe });
    expect(await screen.findByRole("button", { name: "Volver a consultar lo que le queda a agy · cuenta principal" })).toBeInTheDocument();
    expect(probe).toHaveBeenCalledWith("agy", "default");
    expect(probe).toHaveBeenCalledWith("agy", "2");
    expect(screen.queryByRole("button", { name: /^Consultar lo que le queda/ })).toBeNull();
  });

  it("Claude: lo apuntado puede ir atrasado; «Consultar ahora» enseña lo real y, si falla, deja lo apuntado", async () => {
    const base = createMockBridge({ delayMs: 0 });
    const probe = vi.fn(base.AccountUsageProbe);
    const { user } = renderWithBridge(<HomeUsage onNavigate={() => {}} />, { ...base, AccountUsageProbe: probe });
    const ask = await screen.findByRole("button", { name: "Consultar lo que le queda a claude-clientes · mael@example.com" });
    const card = ask.closest("li") as HTMLElement;
    // Lo apuntado: aún le quedaba un 36 % de las 5 h.
    expect(within(card).getAllByRole("meter").map((m) => m.getAttribute("aria-valuenow"))).toEqual(["36", "7", "0"]);
    expect(probe).not.toHaveBeenCalled();
    await user.click(ask);
    await within(card).findByRole("button", { name: /^Volver a consultar/ });
    expect(probe).toHaveBeenCalledWith("claude", "clientes");
    // Lo real: ya no queda nada.
    expect(within(card).getAllByRole("meter").map((m) => m.getAttribute("aria-valuenow"))).toEqual(["0", "3", "0"]);
    expect(within(card).getByText(/^Preguntado /)).toBeInTheDocument();
    expect(within(card).queryByText(/^Dato de /)).toBeNull();
    // «trabajo»: la sesión caducó; lo dice y sigue lo apuntado.
    await user.click(screen.getByRole("button", { name: /^Consultar lo que le queda a claude-trabajo/ }));
    expect(await screen.findByText(/^No se pudo preguntar: La sesión guardada de Claude caducó/)).toBeInTheDocument();
  });

  it("«Consultar todas» pregunta a cada cuenta que se puede consultar", async () => {
    const base = createMockBridge({ delayMs: 0 });
    const probe = vi.fn(base.AccountUsageProbe);
    const { user } = renderWithBridge(<HomeUsage onNavigate={() => {}} />, { ...base, AccountUsageProbe: probe });
    await user.click(await screen.findByRole("button", { name: "Consultar ahora lo que le queda a cada cuenta" }));
    await waitFor(() => expect(probe).toHaveBeenCalledTimes(7));
    expect(new Set(probe.mock.calls.map(([tool]) => tool))).toEqual(new Set(["claude", "codex", "agy"]));
  });

  it("Inicio: si ninguna herramienta lo apunta, la sección no sale", async () => {
    const base = createMockBridge({ delayMs: 0 });
    const usage = vi.fn(async () => [{ tool: "agy", name: "default", state: "unsupported" as const, live: false, canProbe: false, readAt: "", plan: "", windows: [], error: "" }]);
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
