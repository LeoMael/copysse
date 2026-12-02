// Cómo se muestran y se nombran las cuentas en la UI (sin lógica de negocio).
import type { Account } from "../bridge/types";
import type { Status } from "./status";

/** Lo que hace falta para nombrar una cuenta. Una de otro equipo (el servidor) no tiene comando aquí: `command = ""`. */
export type AccountNamed = Pick<Account, "email" | "command" | "name">;

/** El nombre de una cuenta en palabras: «cuenta principal» (`""` o `default`) o «cuenta 2». */
export function accountNameText(name: string): string {
  return name === "" || name === "default" ? "cuenta principal" : `cuenta ${name}`;
}

/**
 * Las dos partes con las que se muestra una cuenta. Lo que la distingue es su comando (`claude2`): varias cuentas pueden
 * tener el mismo correo. Al lado, en secundario, el correo o, sin él, su nombre. Una cuenta de otro equipo (`device`), sin
 * comando aquí, se nombra por su nombre y el equipo.
 */
export function accountParts(a: AccountNamed, device = ""): { command: string; detail: string } {
  if (!a.command && device) return { command: "", detail: `${accountNameText(a.name)} de ${device}` };
  return { command: a.command, detail: a.email || accountNameText(a.name) };
}

/** La cuenta en una línea de texto: «claude2 · ana@x.es», «claude2 · cuenta 2» o «cuenta 2 de servidor». */
export function accountLabel(a: AccountNamed, device = ""): string {
  const { command, detail } = accountParts(a, device);
  return command ? `${command} · ${detail}` : detail;
}

/** La cuenta `name` de `tool` en este equipo (`""` o `default`: la principal); undefined si no se conoce. */
export function findAccount<T extends Pick<Account, "tool" | "name" | "main">>(accounts: T[] | undefined, tool: string, name: string): T | undefined {
  const mine = accounts?.filter((a) => a.tool === tool) ?? [];
  return mine.find((a) => a.name === name) ?? (name === "" || name === "default" ? mine.find((a) => a.main) : undefined);
}

/** Una cuenta de la que solo se sabe el nombre (la de otro equipo, o una que aquí no está): sin comando ni correo. */
export function namedOnly(name: string): AccountNamed {
  return { command: "", email: "", name };
}

/** Para nombrar una cuenta de la que solo se sabe herramienta y nombre: la de este equipo si se conoce y, si no, su nombre. */
export function accountOf(accounts: Account[] | undefined, tool: string, name: string): AccountNamed {
  return findAccount(accounts, tool, name) ?? namedOnly(name);
}

/** Las herramientas con más de una cuenta: solo en ellas hace falta decir de cuál es algo. */
export function toolsWithManyAccounts(accounts: Pick<Account, "tool">[] | undefined): Set<string> {
  const seen = new Set<string>();
  return new Set((accounts ?? []).filter((a) => seen.has(a.tool) || !seen.add(a.tool)).map((a) => a.tool));
}

/** Pista junto al correo cuando no lo dio la llave de acceso con la que entra la cuenta. */
export const VIA_TOKEN_HINT = "vía llave de acceso";

/** El correo no sale de la sesión en uso (una llave de acceso), sino de la guardada o del último conocido. */
export function emailViaToken(a: Pick<Account, "email" | "emailSource">): boolean {
  return a.email !== "" && (a.emailSource === "stored" || a.emailSource === "remembered");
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

export type AccountStatus = Status<"ok" | "warn" | "muted">;

/** Estado de una cuenta cuya sesión copiada («Copiar mi sesión») se cerró en este equipo. */
export const SESSION_CLOSED = "Sesión cerrada en este equipo";

/** Qué hacer con una sesión cerrada, en una línea: en el otro equipo se vuelve a copiar y aquí se trae. */
export const SESSION_CLOSED_HINT = "En el otro equipo: Llevar → Cuenta → Copiar mi sesión. Aquí: Traer → De un archivo, con ese archivo.";

type StatusFields = Pick<Account, "loggedIn" | "formatOnly" | "sessionClosed"> & Partial<Pick<Account, "tool" | "main">>;

/** Antigravity: la principal es la sesión habitual de agy, que copysse no gestiona. */
function agyStatus(a: StatusFields): AccountStatus | null {
  if (a.tool !== "agy") return null;
  if (a.main) return { label: "Sesión gestionada por Antigravity", tone: "muted" };
  if (a.loggedIn && a.formatOnly) return { label: "Sesión guardada (sin comprobar)", tone: "muted" };
  return null;
}

/**
 * Estado para mostrar. Con una llave de la que solo se comprobó la forma (formatOnly) no se dice
 * "Sesión iniciada": una llave caducada o revocada tiene la misma forma (StartLiveCheck lo comprueba).
 * Una sesión copiada que ya no vale aquí (sessionClosed) lo dice tal cual.
 */
export function accountStatus(a: StatusFields): AccountStatus {
  const agy = agyStatus(a);
  if (agy) return agy;
  if (a.sessionClosed) return { label: SESSION_CLOSED, tone: "warn" };
  if (!a.loggedIn) return { label: "Sin iniciar", tone: "warn" };
  if (a.formatOnly) return { label: "Llave guardada (sin comprobar)", tone: "muted" };
  return { label: "Sesión iniciada", tone: "ok" };
}

/**
 * Nombres que tendrán `count` cuentas nuevas numeradas seguidas (claude2, claude3…), saltando los que ya
 * están en uso. Solo es la vista previa: los nombres de verdad los dice el backend al crearlas.
 */
export function previewAccounts(tool: string, accounts: Pick<Account, "tool" | "name" | "command">[], count: number) {
  const out: { name: string; command: string }[] = [];
  for (let i = 0; i < count; i++) out.push(suggestAccount(tool, [...accounts, ...out.map((p) => ({ tool, ...p }))]));
  return out;
}
