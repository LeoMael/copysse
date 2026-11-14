// Estado en memoria del puente simulado. Nunca guarda secretos.
import type { Account, Session, SessionList, Tool } from "../types";
import { initialAccounts, initialSessions, initialTools, SESSION_WARNINGS } from "./data";
import { initialChecks } from "./checks";
import { initialSetup } from "./setupOps";

export class MockState {
  tools: Tool[] = initialTools();
  accounts: Account[] = initialAccounts();
  sessions: Record<string, Session[]> = initialSessions();
  checks = initialChecks();
  setup = initialSetup();
  /** FirstRun(): true hasta preparar el equipo (por omisión, false). */
  firstRun = false;
  /** Cuentas con llave guardada ("herramienta/cuenta"). Solo el hecho, nunca la llave. */
  tokens = new Set<string>(["claude/trabajo"]);

  accountsOf(tool: string): Account[] {
    return this.accounts
      .filter((a) => tool === "" || a.tool === tool)
      .map((a) => ({ ...a, sessions: this.sessions[`${a.tool}/${a.name}`]?.length ?? 0 }));
  }

  findAccount(tool: string, name: string): Account | undefined {
    return this.accounts.find((a) => a.tool === tool && a.name === name);
  }

  /** "" = la cuenta principal de la herramienta (o ninguna si no tiene cuentas). */
  resolveAccount(tool: string, account: string): string {
    if (account) return account;
    return this.accounts.find((a) => a.tool === tool && a.main)?.name ?? "";
  }

  sessionKey(tool: string, account: string): string {
    return `${tool}/${this.resolveAccount(tool, account)}`;
  }

  listSessions(tool: string, account: string, project: string, all: boolean): SessionList {
    const key = this.sessionKey(tool, account);
    const items = (this.sessions[key] ?? []).filter((s) => all || !project || s.cwd === project);
    return { items, warnings: SESSION_WARNINGS[key] ?? [] };
  }

  addSessions(key: string, items: Session[]): void {
    const current = this.sessions[key] ?? [];
    const ids = new Set(items.map((s) => s.id));
    this.sessions[key] = [...items, ...current.filter((s) => !ids.has(s.id))];
  }

  useAccount(tool: string, name: string): void {
    this.accounts = this.accounts.map((a) => (a.tool === tool ? { ...a, active: a.name === name } : a));
  }

  removeAccount(tool: string, name: string): void {
    this.accounts = this.accounts.filter((a) => !(a.tool === tool && a.name === name));
    delete this.sessions[`${tool}/${name}`];
  }
}
