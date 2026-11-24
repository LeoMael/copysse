import { screen, within } from "@testing-library/react";
import { createMockBridge } from "../../bridge/mock";
import type { Account } from "../../bridge/types";
import { renderWithBridge } from "../../test/render";
import { HomeScreen } from "./HomeScreen";

describe("Inicio: lo frecuente arriba, tus cuentas y el estado del equipo", () => {
  it("primero las tareas entre equipos y soltar un archivo; después tus cuentas y «Este equipo»", async () => {
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<HomeScreen onNavigate={onNavigate} />);
    const [between, , accounts, device] = screen.getAllByRole("region");
    expect(between).toHaveAccessibleName("Entre equipos");
    expect(within(between!).getByRole("region", { name: "Importar archivo" })).toHaveTextContent("Suelta aquí cualquier archivo de copysse");
    expect(accounts).toHaveAccessibleName("Tus cuentas");
    expect(device).toHaveAccessibleName("Este equipo");
    expect(await within(device!).findByRole("button", { name: /^Diagnóstico.*3 avisos$/ })).toBeInTheDocument();
    expect(await within(device!).findByRole("button", { name: /^Preparar este equipo.*Falta 1 paso$/ })).toBeInTheDocument();
    await user.click(await within(accounts!).findByRole("button", { name: "Ver todas (7)" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "accounts" });
  });

  it("las cuentas en sí, agrupadas por herramienta (correo, comando y estado); pulsar una abre Mis cuentas", async () => {
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<HomeScreen onNavigate={onNavigate} />);
    const accounts = within(screen.getByRole("region", { name: "Tus cuentas" }));
    expect(await accounts.findByText("2 cuentas sin sesión")).toBeInTheDocument();
    const claude = within(await accounts.findByRole("list", { name: "Cuentas de Claude Code" }));
    expect(claude.getAllByRole("listitem")).toHaveLength(3);
    const trabajo = claude.getByRole("button", { name: /mael@empresa\.example.*claude-trabajo.*Llave guardada/ });
    expect(accounts.getByRole("list", { name: "Cuentas de Codex" })).toBeInTheDocument();
    expect(accounts.getByRole("list", { name: "Cuentas de Antigravity" })).toBeInTheDocument();
    await user.click(trabajo);
    expect(onNavigate).toHaveBeenCalledWith({ screen: "accounts", tool: "claude", account: "trabajo" });
  });

  it("con muchas cuentas enseña las primeras y «y N más» lleva a Mis cuentas filtrada", async () => {
    const base = createMockBridge({ delayMs: 0 });
    const one = (await base.Accounts("")).find((a) => a.tool === "claude")!;
    const many: Account[] = Array.from({ length: 5 }, (_, i) => ({ ...one, name: `n${i}`, command: `claude-n${i}`, email: `n${i}@example.com` }));
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<HomeScreen onNavigate={onNavigate} />, { ...base, Accounts: async () => many });
    const claude = within(await screen.findByRole("list", { name: "Cuentas de Claude Code" }));
    expect(claude.getAllByRole("listitem")).toHaveLength(3);
    await user.click(screen.getByRole("button", { name: "y 2 más de Claude Code" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "accounts", tool: "claude", account: undefined });
  });

  it("mientras comprueba lo dice, y sin herramientas con cuentas lo explica en lugar de la lista", async () => {
    const base = createMockBridge({ delayMs: 0 });
    const never = new Promise<never>(() => {});
    renderWithBridge(<HomeScreen onNavigate={() => {}} />, {
      ...base, DoctorChecks: () => never,
      Tools: async () => (await base.Tools()).map((t) => ({ ...t, caps: { ...t.caps, accounts: false } })),
    });
    const device = screen.getByRole("region", { name: "Este equipo" });
    expect(within(device).getByRole("button", { name: /^Diagnóstico.*Comprobando…$/ })).toBeEnabled();
    expect(await screen.findByText("Ninguna herramienta de este equipo permite tener varias cuentas.")).toBeInTheDocument();
  });
});
