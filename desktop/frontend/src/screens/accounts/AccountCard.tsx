import { ArrowDownToLine, CircleUserRound, Copy, KeyRound, LogIn, ShieldCheck } from "lucide-react";
import type { Account } from "../../bridge/types";
import { Badge } from "../../components/ui/badge";
import { Button } from "../../components/ui/button";
import { Tooltip } from "../../components/ui/tooltip";
import { accountLabel, accountStatus, emailViaToken, SESSION_CLOSED_HINT, VIA_TOKEN_HINT } from "../../lib/accounts";
import { cn } from "../../lib/cn";
import { AccountMenu, type AccountActions } from "./AccountMenu";

/** Lo que la herramienta permite hacer desde la app (de Tool.caps). */
export interface AccountCaps {
  /** Llevar y traer la cuenta (caps.auth). */
  auth: boolean;
  /** Iniciar sesión sola (caps.login). */
  login: boolean;
  /** Comprobar de verdad (caps.liveCheck). */
  liveCheck: boolean;
}

interface Props {
  account: Account;
  caps: AccountCaps;
  actions: Omit<AccountActions, "login" | "use" | "liveCheck" | "receive"> & {
    login: () => void; use: () => void; liveCheck: () => void; receive: () => void;
    /** Volver a copiar mi sesión: abre «Traer mi cuenta» con el selector de archivo. */
    recopy: () => void;
  };
}

function Avatar({ a }: { a: Account }) {
  const letter = (a.email || a.command || a.name).slice(0, 1).toUpperCase();
  return (
    <span aria-hidden="true" className={cn("flex size-9 shrink-0 items-center justify-center rounded-full text-sm font-semibold",
      a.active ? "bg-primary text-primary-foreground" : "bg-surface-muted text-muted-foreground ring-1 ring-border")}>{letter}</span>
  );
}

type Primary = "recopy" | "login" | "receive" | "use" | null;

/**
 * Acción principal según el estado: volver a copiar una sesión copiada que se cerró aquí; sin sesión,
 * iniciarla (si la herramienta sabe) o traer la cuenta de un archivo; con sesión, usarla por defecto.
 */
function primaryOf(a: Account, caps: AccountCaps): Primary {
  if (a.sessionClosed && caps.auth) return "recopy";
  if (!a.loggedIn && caps.login) return "login";
  if (!a.loggedIn && caps.auth) return "receive";
  return a.active ? null : "use";
}

export function AccountCard({ account: a, caps, actions }: Props) {
  const status = accountStatus(a);
  const title = accountLabel(a);
  const count = a.sessions < 0 ? "¿? conversaciones" : a.sessions === 1 ? "1 conversación" : `${a.sessions} conversaciones`;
  const primary = primaryOf(a, caps);
  // Una llave de la que solo se comprobó la forma: la comprobación real, bien a la vista.
  const checkFirst = caps.liveCheck && a.loggedIn && a.formatOnly;
  return (
    <li className="flex flex-col rounded-lg border border-border bg-surface shadow-xs" aria-label={title}>
      <div className="flex items-start gap-3 p-4">
        <Avatar a={a} />
        <div className="flex min-w-0 flex-1 flex-col gap-0.5">
          <h3 className="truncate text-sm font-semibold leading-5" title={title}>{title}</h3>
          <p className="truncate text-[12.5px] text-muted-foreground">
            {a.email ? <>Comando <code className="text-foreground">{a.command}</code></> : "Sin correo conocido"}{a.main && " · principal"}
          </p>
        </div>
        <AccountMenu title={title} a={{ ...actions, login: caps.login && primary !== "login" ? actions.login : null,
          use: primary !== "use" && !a.active ? actions.use : null,
          liveCheck: caps.liveCheck && a.loggedIn && !checkFirst ? actions.liveCheck : null,
          receive: caps.auth && primary !== "receive" ? actions.receive : null }} />
      </div>
      <div className="flex flex-wrap items-center gap-1.5 px-4 pb-4">
        <Badge tone={status.tone === "muted" ? "neutral" : status.tone}>{status.label}</Badge>
        {a.active && <Badge tone="accent">Se abre con {a.command}</Badge>}
        {emailViaToken(a) && !a.sessionClosed && (
          <Tooltip content="Esta cuenta entra con una llave de acceso, que no dice el correo: es el último conocido.">
            <Badge tabIndex={0}>{VIA_TOKEN_HINT}</Badge>
          </Tooltip>
        )}
        <span className="ml-auto text-xs text-muted-foreground">{count}</span>
      </div>
      {primary === "recopy" && <p className="px-4 pb-3 text-[13px] text-muted-foreground">{SESSION_CLOSED_HINT}</p>}
      <div className="mt-auto flex flex-wrap gap-2 border-t border-border px-4 py-3">
        {primary === "recopy" && <Button size="sm" variant="primary" onClick={actions.recopy} aria-label={`Volver a copiar mi sesión en ${title}`}><Copy aria-hidden="true" />Volver a copiar mi sesión</Button>}
        {primary === "login" && <Button size="sm" variant="primary" onClick={actions.login} aria-label={`Iniciar sesión en ${title}`}><LogIn aria-hidden="true" />Iniciar sesión</Button>}
        {primary === "receive" && <Button size="sm" variant="primary" onClick={actions.receive} aria-label={`Traer ${title} de un archivo`}><ArrowDownToLine aria-hidden="true" />Traer mi cuenta</Button>}
        {checkFirst && <Button size="sm" variant="primary" onClick={actions.liveCheck} aria-label={`Comprobar de verdad ${title}`}><ShieldCheck aria-hidden="true" />Comprobar de verdad</Button>}
        {primary === "use" && <Button size="sm" variant={checkFirst ? "secondary" : "primary"} onClick={actions.use} aria-label={`Usar ${title} por defecto`}><CircleUserRound aria-hidden="true" />Usar por defecto</Button>}
        {!primary && !checkFirst && <Button size="sm" onClick={actions.send} aria-label={`Llevar ${title} a otro equipo`}><KeyRound aria-hidden="true" />Llevar a otro equipo</Button>}
      </div>
    </li>
  );
}
