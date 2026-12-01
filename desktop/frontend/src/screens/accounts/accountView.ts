// Qué se muestra de cada cuenta en Gestión → Cuentas: la acción visible según su estado, el resto para el menú
// «…», la inicial del avatar y la ayuda de «¿Qué hago?». Sin React: se prueba aparte.
import type { Account } from "../../bridge/types";
import { SESSION_CLOSED_HINT } from "../../lib/accounts";
import { conversationsText } from "../../lib/format";

/** Lo que la herramienta permite hacer desde la app (de Tool.caps). */
export interface AccountCaps {
  /** Llevar y traer la cuenta (caps.auth). */
  auth: boolean;
  /** Iniciar sesión sola (caps.login). */
  login: boolean;
  /** Comprobar la sesión con el servicio (caps.liveCheck). */
  liveCheck: boolean;
}

/** La única acción a la vista de una cuenta. */
export type PrimaryKind = "recopy" | "login" | "receive" | "check" | "use" | "send";

type Fields = Pick<Account, "loggedIn" | "formatOnly" | "sessionClosed" | "active" | "main">;

/**
 * La acción más útil según el estado, en este orden: volver a copiar una sesión copiada que se cerró aquí;
 * sin sesión, iniciarla (si la herramienta sabe) o traerla de un archivo; con una llave sin comprobar,
 * comprobarla; si no es la de por defecto, usarla por defecto; y si ya lo es, llevarla a otro equipo.
 */
export function primaryOf(a: Fields, caps: AccountCaps): PrimaryKind | null {
  if (a.sessionClosed && caps.auth) return "recopy";
  if (!a.loggedIn) return caps.login ? "login" : caps.auth ? "receive" : null;
  if (a.formatOnly && caps.liveCheck) return "check";
  if (!a.active) return "use";
  return caps.auth ? "send" : null;
}

/** Qué va en el menú «…» (lo que se puede hacer y no está ya a la vista). */
export interface MenuFlags {
  use: boolean;
  login: boolean;
  liveCheck: boolean;
  send: boolean;
  receive: boolean;
  remove: boolean;
}

export function menuFlags(a: Fields, caps: AccountCaps, primary: PrimaryKind | null): MenuFlags {
  const shown = (k: PrimaryKind) => primary === k;
  return {
    use: !a.active && !shown("use"),
    login: caps.login && !shown("login"),
    liveCheck: caps.liveCheck && a.loggedIn && !shown("check"),
    send: caps.auth && !shown("send"),
    receive: caps.auth && !shown("receive") && !shown("recopy"),
    remove: !a.main,
  };
}

/**
 * Letra del avatar. El correo suele empezar igual en todas las cuentas de una persona, así que se usa el
 * nombre de la cuenta («trabajo» → T, «2» → 2); la principal sin nombre propio («default»), su correo o
 * su comando.
 */
export function avatarText(a: Pick<Account, "name" | "email" | "command">): string {
  if (/^\d+$/.test(a.name)) return a.name.slice(0, 2);
  const source = a.name && a.name !== "default" ? a.name : a.email || a.command || a.name;
  return (source.match(/[\p{L}\p{N}]/u)?.[0] ?? "?").toUpperCase();
}

/** Ayuda de «¿Qué hago?» para los estados que piden hacer algo; null si no hace falta. */
export function helpFor(a: Fields, caps: AccountCaps): string | null {
  if (a.sessionClosed) return SESSION_CLOSED_HINT;
  if (a.loggedIn && a.formatOnly && caps.liveCheck) {
    return "Solo se comprobó la forma de la llave: una caducada o revocada se ve igual. «Comprobar» lo confirma con el servicio y gasta un poco de cuota.";
  }
  if (a.loggedIn) return null;
  if (caps.login) return "Pulsa «Iniciar sesión»: se abre el navegador para entrar en esta cuenta.";
  if (caps.auth) return SESSION_CLOSED_HINT;
  return null;
}

/** "4 conversaciones"; vacío si la herramienta no lo sabe (sessions < 0). */
export function sessionsText(n: number): string {
  return n < 0 ? "" : conversationsText(n);
}
