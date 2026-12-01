import { Copy, Eye, Send, Trash2 } from "lucide-react";
import type { ExtItem } from "../../../bridge/extTypes";
import { ExtBadges } from "../../../components/ext/ExtBadges";
import { FavoriteButton } from "../../../components/ext/FavoriteButton";
import { limitsText, whyNotCopyable, whyNotRemovable } from "../../../components/ext/extView";
import { ToolIcon } from "../../../components/tool/ToolIcon";
import { Button } from "../../../components/ui/button";
import { Checkbox } from "../../../components/ui/checkbox";
import { cn } from "../../../lib/cn";
import { formatSize } from "../../../lib/format";

interface Props {
  x: ExtItem;
  place: string;
  /** En qué otras cuentas está ("" si no se compara). */
  presence: string;
  clashes: Set<string>;
  checked: boolean;
  busy: boolean;
  onToggle: () => void;
  onView: () => void;
  onCopy: () => void;
  onSend: () => void;
  onRemove: () => void;
}

/** Una skill: qué es, dónde está, lo que hay que saber de ella, en qué otras cuentas está y sus acciones. */
export function SkillRow({ x, place, presence, clashes, checked, busy, onToggle, onView, onCopy, onSend, onRemove }: Props) {
  const label = `«${x.name}» de ${place}`;
  const copyable = !whyNotCopyable(x, clashes);
  const no = limitsText(x, clashes);
  return (
    <li className={cn("flex flex-wrap items-start gap-x-3 gap-y-2 px-4 py-3", checked && "bg-primary-soft/40")}>
      <Checkbox className="mt-2" aria-label={`Marcar ${label}`} checked={checked} onCheckedChange={onToggle} />
      <FavoriteButton ext={x} />
      <ToolIcon tool={x.tool} size="sm" className="mt-1.5" />
      <span className="flex min-w-60 flex-1 flex-col gap-0.5 pt-1">
        <span className="flex flex-wrap items-center gap-1.5">
          <span className="text-sm font-medium break-all">{x.name}</span>
          <ExtBadges kind={x.kind} origin={x.origin} runsCode={x.runsCode} secrets={x.hasSecrets} />
        </span>
        {x.description && <span className="line-clamp-2 text-[13px] text-muted-foreground">{x.description}</span>}
        <span className="text-xs text-muted-foreground">{[place, x.size > 0 && formatSize(x.size), x.version && `versión ${x.version}`].filter(Boolean).join(" · ")}</span>
        {presence && <span className="text-xs text-muted-foreground">{presence}</span>}
        {no && <span className="text-xs text-muted-foreground">{no}</span>}
      </span>
      <span className="ml-auto flex flex-wrap justify-end gap-1.5">
        <Button size="sm" onClick={onView} aria-label={`Ver ${label}`}><Eye aria-hidden="true" /> Ver</Button>
        <Button size="sm" disabled={busy || !copyable} onClick={onCopy} aria-label={`Copiar ${label}`}><Copy aria-hidden="true" /> Copiar a…</Button>
        <Button size="sm" disabled={busy || !copyable} onClick={onSend} aria-label={`Enviar ${label}`}><Send aria-hidden="true" /> Enviar</Button>
        <Button size="sm" variant="ghost" className="text-danger hover:bg-danger-soft" disabled={busy || whyNotRemovable(x) !== ""} onClick={onRemove}
          aria-label={`Borrar ${label}`}><Trash2 aria-hidden="true" /> Borrar…</Button>
      </span>
    </li>
  );
}
