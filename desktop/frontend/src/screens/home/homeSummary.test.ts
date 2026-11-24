import { initialAccounts, initialTools } from "../../bridge/mock/data";
import type { SetupItem } from "../../bridge/setupTypes";
import type { Check } from "../../bridge/types";
import { setupStatus } from "../setup/setupPlan";
import { checksStatus } from "../../lib/checks";
import { accountGroups, accountsStatus } from "./homeSummary";

const item = (needed: boolean, blocked = ""): SetupItem => ({ id: "x", title: "x", detail: "", needed, needsAdmin: false, blocked });

describe("Inicio: resumen del equipo", () => {
  it("cuentas por herramienta, sin las herramientas que no tienen ninguna", () => {
    const counts = accountGroups(initialTools(), initialAccounts()).map((g) => [g.tool.id, g.accounts.length]);
    expect(counts).toEqual([["claude", 3], ["codex", 2], ["agy", 2]]);
    expect(accountGroups(initialTools(), [])).toEqual([]);
  });

  it("cuentas que piden algo: sin sesión o con la sesión cerrada aquí (no la principal de Antigravity)", () => {
    expect(accountsStatus(initialAccounts())).toEqual({ label: "2 cuentas sin sesión", tone: "warn" });
    expect(accountsStatus(initialAccounts().filter((a) => a.loggedIn))).toEqual({ label: "Todo en orden", tone: "ok" });
  });

  it("diagnóstico y preparación en pocas palabras", () => {
    const warn = { level: "warn" } as Check;
    expect(checksStatus([warn])).toEqual({ label: "1 aviso", tone: "warn" });
    expect(checksStatus([])).toEqual({ label: "Todo bien", tone: "ok" });
    expect(setupStatus([item(false)])).toEqual({ label: "Listo", tone: "ok" });
    expect(setupStatus([item(true), item(true), item(false)])).toEqual({ label: "Faltan 2 pasos", tone: "warn" });
    expect(setupStatus([item(true, "política")])).toEqual({ label: "Hecho lo posible", tone: "muted" });
  });
});
