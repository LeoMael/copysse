import { ArrowDownToLine, Trash2 } from "lucide-react";
import type { Delivery, DeliveryState } from "../../../bridge/serverTypes";
import { ToolIcon } from "../../../components/tool/ToolIcon";
import { Badge, type BadgeTone } from "../../../components/ui/badge";
import { Button } from "../../../components/ui/button";
import { accountNameText } from "../../../lib/accounts";
import { formatDate, formatRelative } from "../../../lib/format";
import { METHOD_NAME } from "../../sendAccount/sendForm";

interface Props {
  delivery: Delivery;
  toolName: string;
  busy: boolean;
  onPull: () => void;
  onRemove: () => void;
}

const STATE: Record<DeliveryState, { label: string; tone: BadgeTone }> = {
  pending: { label: "Pendiente", tone: "warn" },
  consumed: { label: "Usada", tone: "neutral" },
  expired: { label: "Caducada", tone: "neutral" },
};

function When({ at }: { at: string }) {
  return <>{formatRelative(at)} (<time dateTime={at}>{formatDate(at)}</time>)</>;
}

/** Hasta cuándo valía: de una ya usada, solo la fecha. */
function Expiry({ delivery: { state, expiresAt } }: { delivery: Delivery }) {
  if (state === "consumed") return <>Caducaba el <time dateTime={expiresAt}>{formatDate(expiresAt)}</time></>;
  return <>{state === "expired" ? "Caducó" : "Caduca"} <When at={expiresAt} /></>;
}

/** Una cuenta subida: qué es, de qué equipo vino, hasta cuándo vale, si lleva frase y en qué quedó. */
export function DeliveryRow({ delivery: d, toolName, busy, onPull, onRemove }: Props) {
  const what = `${toolName} · ${accountNameText(d.account)}`;
  const name = `${what}, de ${d.from}`;
  const { label, tone } = STATE[d.state];
  return (
    <li aria-label={name} className="flex flex-wrap items-center gap-x-3 gap-y-2 rounded-lg border border-border bg-surface px-4 py-3 shadow-xs">
      <ToolIcon tool={d.tool} name={toolName} size="sm" />
      <span className="flex min-w-60 flex-1 flex-col">
        <span className="text-sm font-medium">{what}</span>
        <span className="text-xs text-muted-foreground">{METHOD_NAME[d.mode]} · dejada desde {d.from} <When at={d.createdAt} /></span>
        <span className="text-xs text-muted-foreground">
          <Expiry delivery={d} />
          {d.keep && " · vale para varios equipos"}{d.usedBy && ` · instalada en ${d.usedBy}`}
        </span>
      </span>
      <Badge tone={d.noPassphrase ? "danger" : "ok"}>{d.noPassphrase ? "Sin frase" : "Con frase"}</Badge>
      <Badge tone={tone}>{label}</Badge>
      <span className="ml-auto flex flex-wrap justify-end gap-1.5">
        {d.state === "pending" && (
          <Button size="sm" disabled={busy} onClick={onPull} aria-label={`Bajar a este equipo: ${name}`}><ArrowDownToLine aria-hidden="true" /> Bajar a este equipo</Button>
        )}
        <Button size="sm" variant="ghost" className="text-danger hover:bg-danger-soft" disabled={busy} onClick={onRemove} aria-label={`Quitar del servidor: ${name}`}>
          <Trash2 aria-hidden="true" /> Quitar
        </Button>
      </span>
    </li>
  );
}
