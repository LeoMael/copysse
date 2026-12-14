// Lecturas del puente con su clave de caché. Las claves empiezan por el grupo que invalida una operación
// (MUTABLE_QUERIES): "accounts", "sessions", "tokenSetup", "checks", "setupPlan"…
import { useBridge } from "../bridge/context";
import type { Account, AuthExportMode, BundleSummary, Check, FileKind, ProvisionItems, SessionList, TokenSetup, Tool } from "../bridge/types";
import type { SetupItem } from "../bridge/setupTypes";
import type { AccountUsage } from "../bridge/usageTypes";
import { useQuery, type Query } from "./useQuery";

const MINUTE = 60_000;

/** Las herramientas no cambian mientras la app está abierta. */
export function useTools(): Query<Tool[]> {
  const bridge = useBridge();
  return useQuery("tools", () => bridge.Tools(), Infinity);
}

/**
 * Todas las cuentas de todas las herramientas en una sola lectura cacheada: cada pantalla filtra lo suyo
 * (p. ej., useAccountChoice agrupa por herramienta).
 */
export function useAllAccounts(): Query<Account[]> {
  const bridge = useBridge();
  return useQuery("accounts", () => bridge.Accounts(""), MINUTE);
}

/**
 * Los límites de uso de todas las cuentas: solo lo que cada herramienta dejó en disco, así que es barato. Empieza por
 * "accounts" para que cualquier operación con cuentas lo vuelva a leer.
 */
export function useAccountsUsage(): Query<AccountUsage[]> {
  const bridge = useBridge();
  return useQuery("accounts:usage", () => bridge.AccountsUsage(""), MINUTE);
}

export function useSessions(tool: string, account: string): Query<SessionList> {
  const bridge = useBridge();
  return useQuery(tool ? `sessions:${tool}:${account}` : null, () => bridge.Sessions(tool, account, "", true), MINUTE);
}

export function useChecks(): Query<Check[]> {
  const bridge = useBridge();
  return useQuery("checks", () => bridge.DoctorChecks(), 5 * MINUTE);
}

export function useSetupPlan(): Query<SetupItem[]> {
  const bridge = useBridge();
  return useQuery("setupPlan", () => bridge.SetupPlan(), 5 * MINUTE);
}

export function useTokenSetup(tool: string, account: string, enabled: boolean): Query<TokenSetup> {
  const bridge = useBridge();
  return useQuery(tool && enabled ? `tokenSetup:${tool}:${account}` : null, () => bridge.TokenSetupInfo(tool, account), MINUTE);
}

export function useAuthExportPath(tool: string, account: string, mode: AuthExportMode, enabled = true): Query<string> {
  const bridge = useBridge();
  return useQuery(tool && enabled ? `authPath:${tool}:${account}:${mode}` : null, () => bridge.DefaultAuthExportPath(tool, account, mode), MINUTE);
}

export function useExportPath(tool: string, account: string, project: string): Query<string> {
  const bridge = useBridge();
  return useQuery(tool ? `exportPath:${tool}:${account}:${project}` : null, () => bridge.DefaultExportPath(tool, account, project), MINUTE);
}

export function useProvisionItems(tool: string): Query<ProvisionItems> {
  const bridge = useBridge();
  return useQuery(tool ? `provision:${tool}` : null, () => bridge.ProvisionItems(tool), Infinity);
}

/** Qué contiene un archivo (por su contenido). El mismo archivo puede cambiar: caduca enseguida. */
export function useFileKind(path: string): Query<FileKind> {
  const bridge = useBridge();
  return useQuery(path ? `detect:${path}` : null, () => bridge.DetectFile(path), 2_000);
}

export function useBundle(path: string, enabled: boolean): Query<BundleSummary> {
  const bridge = useBridge();
  return useQuery(path && enabled ? `inspect:${path}` : null, () => bridge.InspectBundle(path), 2_000);
}
