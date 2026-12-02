// Lo que pide atención en Inicio (sin React: se prueba aparte).
import type { SetupItem } from "../../bridge/setupTypes";
import type { Server } from "../../bridge/serverTypes";
import type { Account, Check } from "../../bridge/types";
import { accountLabel, accountStatus } from "../../lib/accounts";
import { checksStatus, isProblem, problemSummary } from "../../lib/checks";
import { countText, listText } from "../../lib/format";
import type { StatusTone } from "../../lib/status";
import { pendingSetup, setupStatus } from "../setup/setupPlan";
import type { NavTarget } from "../types";

export interface Attention {
  id: "setup" | "accounts" | "checks" | "server";
  title: string;
  detail: string;
  tone: StatusTone;
  /** El botón, con lo que hace. */
  action: string;
  to: NavTarget;
}

const SHOWN = 3;

/** «a, b y 2 más». */
function some(names: string[]): string {
  const rest = names.length - SHOWN;
  return rest > 0 ? `${names.slice(0, SHOWN).join(", ")} y ${rest} más` : listText(names, "y");
}

function setupItem(items: SetupItem[]): Attention | null {
  const pending = pendingSetup(items);
  if (pending.length === 0) return null;
  return { id: "setup", title: `Preparar este equipo: ${setupStatus(items).label.toLowerCase()}`, detail: some(pending.map((s) => s.title)), tone: "warn",
    action: "Preparar", to: { screen: "device" } };
}

function accountsItem(accounts: Account[]): Attention | null {
  const bad = accounts.filter((a) => accountStatus(a).tone === "warn");
  if (bad.length === 0) return null;
  return { id: "accounts", title: countText(bad.length, "cuenta sin sesión", "cuentas sin sesión"), detail: some(bad.map((a) => accountLabel(a))), tone: "warn",
    action: "Ver cuentas", to: { screen: "manage", tab: "accounts" } };
}

function checksItem(checks: Check[]): Attention | null {
  const bad = checks.filter(isProblem);
  if (bad.length === 0) return null;
  return { id: "checks", title: `${problemSummary(checks)} en este equipo`, detail: some(bad.map((c) => c.title)), tone: checksStatus(checks).tone,
    action: "Revisar", to: { screen: "device" } };
}

/** El servidor: si no responde o lo que diga su revisión. */
export interface ServerHealthInput {
  server: Server | undefined;
  checks: Check[] | undefined;
  error: string | undefined;
}

function serverItem({ server, checks, error }: ServerHealthInput): Attention | null {
  if (!server) return null;
  const base = { id: "server", action: "Ver estado", to: { screen: "server", tab: "status" } } as const;
  if (error) return { ...base, title: `${server.name} no responde`, detail: error, tone: "danger" };
  const bad = (checks ?? []).filter(isProblem);
  if (bad.length === 0) return null;
  return { ...base, title: `${problemSummary(bad)} en ${server.name}`, detail: some(bad.map((c) => c.title)), tone: "warn" };
}

export interface AttentionInput {
  setup: SetupItem[] | undefined;
  accounts: Account[] | undefined;
  checks: Check[] | undefined;
  server: ServerHealthInput;
}

/** Lo que pide atención, lo más importante primero. Lo que aún no se sabe no sale. */
export function attention({ setup, accounts, checks, server }: AttentionInput): Attention[] {
  return [setupItem(setup ?? []), serverItem(server), accountsItem(accounts ?? []), checksItem(checks ?? [])].filter((a) => a !== null);
}
