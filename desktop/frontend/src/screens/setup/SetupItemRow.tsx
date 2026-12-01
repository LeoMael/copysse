import { Lock, ShieldAlert } from "lucide-react";
import type { SetupItem } from "../../bridge/setupTypes";
import { CheckField } from "../../components/form/CheckField";
import { Badge } from "../../components/ui/badge";
import { Disclosure } from "../../components/ui/collapsible";

interface Props {
  item: SetupItem;
  checked: boolean;
  onToggle: (on: boolean) => void;
}

/** Un paso bloqueado (p. ej., por una política): no se puede elegir; el porqué, plegado. */
function BlockedItem({ item: s }: { item: SetupItem }) {
  return (
    <div className="flex items-start gap-2.5">
      <Lock className="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
      <div className="flex min-w-0 flex-col">
        <p className="text-sm font-medium leading-5 text-muted-foreground">{s.title}</p>
        <p className="text-xs leading-5 text-muted-foreground">{s.detail}</p>
        <Disclosure label="Por qué no se puede" className="mt-1">
          <p className="max-w-prose text-[0.8125rem] leading-5 text-muted-foreground">{s.blocked}</p>
        </Disclosure>
      </div>
    </div>
  );
}

/** Un paso de «Preparar este equipo»: una casilla con su explicación (o, si está bloqueado, el porqué). */
export function SetupItemRow({ item: s, checked, onToggle }: Props) {
  return (
    <li className="px-5 py-4">
      {s.blocked ? <BlockedItem item={s} /> : (
        <CheckField checked={checked} onChange={onToggle} hint={s.detail}
          label={<span className="inline-flex flex-wrap items-center gap-2">{s.title}{s.needsAdmin && <Badge tone="warn"><ShieldAlert aria-hidden="true" />administrador</Badge>}</span>} />
      )}
    </li>
  );
}
