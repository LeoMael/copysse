import { useId, useState } from "react";
import type { Account } from "../../bridge/types";
import { accountLabel, accountStatus, type AccountStatus } from "../../lib/accounts";
import type { MenuActions } from "./AccountMenu";
import { helpFor, menuFlags, primaryOf, type AccountCaps, type PrimaryKind } from "./accountView";

/** Lo que hace cada acción de una cuenta (quitar no existe para la principal). */
export interface AccountHandlers {
  login: () => void;
  use: () => void;
  liveCheck: () => void;
  send: () => void;
  receive: () => void;
  /** Volver a copiar mi sesión: abre «Traer mi cuenta» con el selector de archivo. */
  recopy: () => void;
  details: () => void;
  remove: (() => void) | null;
}

export interface AccountItem {
  title: string;
  status: AccountStatus;
  /** La acción visible y lo que hace; null si no hay ninguna. */
  primary: { kind: PrimaryKind; run: () => void } | null;
  menu: MenuActions;
  /** «¿Qué hago?»: el texto (null si no hace falta), su id y si está abierto. */
  help: { text: string; id: string; open: boolean; toggle: () => void } | null;
}

/**
 * Lo que se enseña de una cuenta, igual en la vista de lista y en la de tarjetas: título, estado, una
 * acción visible, el resto en el menú «…» y la ayuda de «¿Qué hago?». Solo cambia el layout.
 */
export function useAccountItem(a: Account, caps: AccountCaps, h: AccountHandlers): AccountItem {
  const helpId = useId();
  const [open, setOpen] = useState(false);
  const kind = primaryOf(a, caps);
  const flags = menuFlags(a, caps, kind);
  const text = helpFor(a, caps);
  const run: Record<PrimaryKind, () => void> = { recopy: h.recopy, login: h.login, receive: h.receive, check: h.liveCheck, use: h.use, send: h.send };
  const pick = <T,>(on: boolean, fn: T) => (on ? fn : null);
  return {
    title: accountLabel(a),
    status: accountStatus(a),
    primary: kind && { kind, run: run[kind] },
    menu: { use: pick(flags.use, h.use), login: pick(flags.login, h.login), check: pick(flags.liveCheck, h.liveCheck),
      send: pick(flags.send, h.send), receive: pick(flags.receive, h.receive), details: h.details, remove: pick(flags.remove, h.remove) },
    help: text ? { text, id: helpId, open, toggle: () => setOpen((v) => !v) } : null,
  };
}
