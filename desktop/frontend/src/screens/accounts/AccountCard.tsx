import { CircleUserRound, KeyRound, LogIn, ShieldCheck } from "lucide-react";
import type { Account } from "../../bridge/types";
import { Badge } from "../../components/ui/badge";
import { Button } from "../../components/ui/button";
import { Tooltip } from "../../components/ui/tooltip";
import { accountLabel, accountStatus, emailViaToken, VIA_TOKEN_HINT } from "../../lib/accounts";
import { cn } from "../../lib/cn";
import { AccountMenu, type AccountActions } from "./AccountMenu";

interface Props {
  account: Account;
  /** La herramienta permite iniciar sesión y comprobar desde la app. */
  canAuth: boolean;
  actions: Omit<AccountActions, "login" | "use" | "liveCheck"> & { login: () => void; use: () => void; liveCheck: () => void };
}

function Avatar({ a }: { a: Account }) {
  const letter = (a.email || a.command || a.name).slice(0, 1).toUpperCase();
  return (
    <span aria-hidden="true" className={cn("flex size-9 shrink-0 items-center justify-center rounded-full text-sm font-semibold",
      a.active ? "bg-primary text-primary-foreground" : "bg-surface-muted text-muted-foreground ring-1 ring-border")}>{letter}</span>
  );
}

/** Acción principal según el estado: iniciar sesión si no hay sesión; si no, usarla por defecto. */
function primaryOf(a: Account, canAuth: boolean): "login" | "use" | null {
  if (!a.loggedIn && canAuth) return "login";
  return a.active ? null : "use";
}

export function AccountCard({ account: a, canAuth, actions }: Props) {
  const status = accountStatus(a);
  const title = accountLabel(a);
  const count = a.sessions < 0 ? "¿? conversaciones" : a.sessions === 1 ? "1 conversación" : `${a.sessions} conversaciones`;
  const primary = primaryOf(a, canAuth);
  // Una llave de la que solo se comprobó la forma: la comprobación real, bien a la vista.
  const checkFirst = canAuth && a.loggedIn && a.formatOnly;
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
        <AccountMenu title={title} a={{ ...actions, login: canAuth && primary !== "login" ? actions.login : null,
          use: primary !== "use" && !a.active ? actions.use : null, liveCheck: canAuth && a.loggedIn && !checkFirst ? actions.liveCheck : null }} />
      </div>
      <div className="flex flex-wrap items-center gap-1.5 px-4 pb-4">
        <Badge tone={status.tone === "muted" ? "neutral" : status.tone}>{status.label}</Badge>
        {a.active && <Badge tone="accent">Se abre con {a.command}</Badge>}
        {emailViaToken(a) && (
          <Tooltip content="Esta cuenta entra con una llave de acceso, que no dice el correo: es el último conocido.">
            <Badge tabIndex={0}>{VIA_TOKEN_HINT}</Badge>
          </Tooltip>
        )}
        <span className="ml-auto text-xs text-muted-foreground">{count}</span>
      </div>
      <div className="mt-auto flex flex-wrap gap-2 border-t border-border px-4 py-3">
        {primary === "login" && <Button size="sm" variant="primary" onClick={actions.login} aria-label={`Iniciar sesión en ${title}`}><LogIn aria-hidden="true" />Iniciar sesión</Button>}
        {checkFirst && <Button size="sm" variant="primary" onClick={actions.liveCheck} aria-label={`Comprobar de verdad ${title}`}><ShieldCheck aria-hidden="true" />Comprobar de verdad</Button>}
        {primary === "use" && <Button size="sm" variant={checkFirst ? "secondary" : "primary"} onClick={actions.use} aria-label={`Usar ${title} por defecto`}><CircleUserRound aria-hidden="true" />Usar por defecto</Button>}
        {!primary && !checkFirst && <Button size="sm" onClick={actions.send} aria-label={`Llevar ${title} a otro equipo`}><KeyRound aria-hidden="true" />Llevar a otro equipo</Button>}
      </div>
    </li>
  );
}
