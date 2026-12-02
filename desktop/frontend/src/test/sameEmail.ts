import type { Bridge } from "../bridge/api";
import { createMockBridge } from "../bridge/mock";

/** Un puente donde todas las cuentas de Claude Code tienen el mismo correo: solo el comando las distingue. */
export function sameEmailBridge(email = "mael@example.com"): Bridge {
  const base = createMockBridge({ delayMs: 0 });
  return { ...base, Accounts: async (t: string) => (await base.Accounts(t)).map((a) => (a.tool === "claude" ? { ...a, email } : a)) };
}
