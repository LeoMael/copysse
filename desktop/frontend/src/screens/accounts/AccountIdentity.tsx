import type { Account } from "../../bridge/types";
import { AccountName } from "../../components/account/AccountName";
import { Badge } from "../../components/ui/badge";
import { Tooltip } from "../../components/ui/tooltip";
import { emailViaToken, VIA_TOKEN_HINT } from "../../lib/accounts";
import { sessionsText } from "./accountView";

/**
 * Quién es la cuenta: su comando y su correo (AccountName) con «Principal» o «Por defecto», y debajo sus
 * conversaciones. Como mucho una insignia: la principal ya es la de por defecto mientras no se elija otra.
 */
export function AccountIdentity({ account: a, title }: { account: Account; title: string }) {
  const count = sessionsText(a.sessions);
  const via = emailViaToken(a) && !a.sessionClosed;
  return (
    <div className="flex min-w-0 flex-col">
      <div className="flex min-w-0 items-center gap-2">
        <h3 className="flex min-w-0 text-sm leading-5" title={title}><AccountName account={a} /></h3>
        {a.main && <Badge>Principal</Badge>}
        {a.active && !a.main && <Badge tone="accent">Por defecto</Badge>}
      </div>
      <p className="flex min-w-0 flex-wrap items-center gap-x-1.5 text-[0.78125rem] leading-5 text-muted-foreground">
        {!a.email && <span className="truncate">Sin correo conocido</span>}
        {!a.email && count && <span aria-hidden="true">·</span>}
        {count && <span className="shrink-0">{count}</span>}
        {via && (
          <>
            {count && <span aria-hidden="true">·</span>}
            <Tooltip content="Esta cuenta entra con una llave de acceso, que no dice el correo: es el último conocido.">
              <span tabIndex={0} className="shrink-0 cursor-help rounded-sm underline decoration-dotted underline-offset-2">{VIA_TOKEN_HINT}</span>
            </Tooltip>
          </>
        )}
      </p>
    </div>
  );
}
