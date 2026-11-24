// Resumen del estado del equipo para Inicio (sin React: se prueba aparte).
import type { Account, Tool } from "../../bridge/types";
import { accountStatus } from "../../lib/accounts";
import { countText } from "../../lib/format";
import type { Status } from "../../lib/status";
import { usable } from "../../lib/tools";

export interface AccountGroup {
  tool: Tool;
  accounts: Account[];
}

/** Las cuentas agrupadas por herramienta, en el orden del backend (las herramientas sin cuentas no salen). */
export function accountGroups(tools: Tool[], accounts: Account[]): AccountGroup[] {
  return tools
    .filter((t) => usable(t, "accounts"))
    .map((t) => ({ tool: t, accounts: accounts.filter((a) => a.tool === t.id) }))
    .filter((g) => g.accounts.length > 0);
}

/** Cuentas que piden hacer algo (sin sesión o con la sesión cerrada aquí). */
export function accountsStatus(accounts: Account[]): Status {
  const n = accounts.filter((a) => accountStatus(a).tone === "warn").length;
  if (n === 0) return { label: "Todo en orden", tone: "ok" };
  return { label: countText(n, "cuenta sin sesión", "cuentas sin sesión"), tone: "warn" };
}
