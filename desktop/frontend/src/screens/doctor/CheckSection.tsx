import type { Check } from "../../bridge/types";
import { CheckItem } from "./CheckItem";

interface Props {
  title: string;
  /** Explicación del grupo, en una línea. */
  hint?: string;
  checks: Check[];
  /** De qué herramienta es cada una; sin él no se dice (p. ej., las del servidor). */
  nameOf?: (tool: string) => string;
  onFix: (fixId: string) => void;
  busy: boolean;
}

/** Un grupo de comprobaciones (avisos u opcionales), cada una con de qué herramienta es (si se sabe). */
export function CheckSection({ title, hint, checks, nameOf, onFix, busy }: Props) {
  if (checks.length === 0) return null;
  return (
    <section className="flex flex-col gap-2" aria-label={title}>
      <div className="flex flex-wrap items-baseline gap-x-2">
        <h2 className="text-[0.8125rem] font-semibold">{title}</h2>
        {hint && <p className="text-[0.8125rem] text-muted-foreground">{hint}</p>}
      </div>
      <ul className="divide-y divide-border rounded-lg border border-border bg-surface shadow-xs">
        {checks.map((c) => <CheckItem key={c.id} check={c} toolName={nameOf?.(c.tool)} onFix={onFix} busy={busy} />)}
      </ul>
    </section>
  );
}
