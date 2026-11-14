// Cómo se muestran y se nombran las cuentas en la UI (sin lógica de negocio).
import type { Account } from "../bridge/types";

/** Cada cuenta se muestra por su correo cuando se conoce y, si no, por su comando. */
export function accountLabel(a: Pick<Account, "email" | "command" | "name">): string {
  return a.email || a.command || a.name;
}

/**
 * Comando que tendrá una cuenta nueva si no se escribe uno: las numeradas se abren con
 * `<herramienta><n>` (claude2) y las de nombre propio con `<herramienta>-<nombre>`.
 */
export function defaultCommand(tool: string, name: string): string {
  return /^\d+$/.test(name) ? `${tool}${name}` : `${tool}-${name}`;
}

/**
 * Siguiente número libre para una cuenta nueva de `tool` (2, 3…): ni el nombre ni el comando
 * pueden estar ya en uso. La principal es la 1 y se abre con `claude`.
 */
export function suggestAccount(tool: string, accounts: Pick<Account, "tool" | "name" | "command">[]): { name: string; command: string } {
  const mine = accounts.filter((a) => a.tool === tool);
  const names = new Set(mine.map((a) => a.name));
  const commands = new Set(mine.map((a) => a.command));
  for (let n = 2; ; n++) {
    const name = String(n);
    const command = defaultCommand(tool, name);
    if (!names.has(name) && !commands.has(command)) return { name, command };
  }
}
