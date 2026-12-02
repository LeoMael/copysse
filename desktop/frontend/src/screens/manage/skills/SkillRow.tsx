import { Copy, Eye, Send, Trash2 } from "lucide-react";
import type { ExtItem } from "../../../bridge/extTypes";
import { ExtBadges } from "../../../components/ext/ExtBadges";
import { FavoriteButton } from "../../../components/ext/FavoriteButton";
import { PlaceName } from "../../../components/ext/PlaceName";
import { limitsText, whyNotCopyable, whyNotRemovable } from "../../../components/ext/extView";
import { ToolIcon } from "../../../components/tool/ToolIcon";
import { Button } from "../../../components/ui/button";
import { Checkbox } from "../../../components/ui/checkbox";
import type { AccountNamed } from "../../../lib/accounts";
import { cn } from "../../../lib/cn";
import { formatSize } from "../../../lib/format";

// En una lista estrecha (con la ficha al lado), solo los iconos: el nombre lo dicen aria-label y title.
const TEXT = "@max-[60rem]/list:sr-only";

interface Props {
  x: ExtItem;
  /** Dónde está, en texto (para los nombres de los botones) y para mostrarlo (PlaceName). */
  place: string;
  toolName: string;
  who: AccountNamed | null;
  /** En qué otras cuentas está ("" si no se compara). */
  presence: string;
  checked: boolean;
  /** Su ficha está abierta. */
  current: boolean;
  busy: boolean;
  onToggle: () => void;
  onView: () => void;
  onCopy: () => void;
  onSend: () => void;
  onRemove: () => void;
}

/** Una skill: qué es, dónde está, lo que hay que saber de ella, en qué otras cuentas está y sus acciones. */
export function SkillRow({ x, place, toolName, who, presence, checked, current, busy, onToggle, onView, onCopy, onSend, onRemove }: Props) {
  const label = `«${x.name}» de ${place}`;
  const copyable = !whyNotCopyable(x);
  const no = limitsText(x);
  return (
    <li aria-current={current || undefined} className={cn("flex flex-wrap items-start gap-x-3 gap-y-2 px-4 py-3", checked && "bg-primary-soft/40", current && "bg-surface-muted shadow-[inset_3px_0_0_var(--primary)]")}>
      <Checkbox className="mt-2" aria-label={`Marcar ${label}`} checked={checked} onCheckedChange={onToggle} />
      <FavoriteButton ext={x} />
      <ToolIcon tool={x.tool} size="sm" className="mt-1.5" />
      {/* Con sitio, dónde está y dónde más, en su propia columna. */}
      <span className="flex min-w-48 flex-1 flex-col gap-x-6 gap-y-0.5 pt-1 @min-[84rem]/list:grid @min-[84rem]/list:grid-cols-[minmax(0,1.5fr)_minmax(0,1fr)]">
        <span className="flex min-w-0 flex-col gap-0.5">
          <span className="flex flex-wrap items-center gap-1.5">
            <span className="text-sm font-medium break-all">{x.name}</span>
            <ExtBadges kind={x.kind} origin={x.origin} runsCode={x.runsCode} plugin={x.plugin} secrets={x.hasSecrets} />
          </span>
          {x.description && <span className="line-clamp-2 max-w-[90ch] text-[0.8125rem] text-muted-foreground">{x.description}</span>}
        </span>
        <span className="flex min-w-0 flex-col gap-0.5 text-xs text-muted-foreground">
          <span><PlaceName tool={toolName} who={who} />{[x.size > 0 && formatSize(x.size), x.version && `versión ${x.version}`].filter(Boolean).map((t) => ` · ${t}`)}</span>
          {presence && <span>{presence}</span>}
          {no && <span>{no}</span>}
        </span>
      </span>
      <span className="ml-auto flex flex-wrap justify-end gap-1.5">
        <Button size="sm" onClick={onView} aria-label={`Ver ${label}`}><Eye aria-hidden="true" /> Ver</Button>
        <Button size="sm" disabled={busy || !copyable} onClick={onCopy} title="Copiar" aria-label={`Copiar ${label}`}><Copy aria-hidden="true" /> <span className={TEXT}>Copiar a…</span></Button>
        <Button size="sm" disabled={busy || !copyable} onClick={onSend} title="Enviar" aria-label={`Enviar ${label}`}><Send aria-hidden="true" /> <span className={TEXT}>Enviar</span></Button>
        <Button size="sm" variant="ghost" className="text-danger hover:bg-danger-soft" disabled={busy || whyNotRemovable(x) !== ""} onClick={onRemove}
          title="Borrar" aria-label={`Borrar ${label}`}><Trash2 aria-hidden="true" /> <span className={TEXT}>Borrar…</span></Button>
      </span>
    </li>
  );
}
