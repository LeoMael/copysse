import type { AccountUsage, UsageWindow } from "../../bridge/usageTypes";
import { useNow } from "../../hooks/useNow";
import { cn } from "../../lib/cn";
import { formatRelative } from "../../lib/format";
import { leftOf, resetText, usageTone, windowLabel, windowSentence } from "../../lib/usage";

const BAR = { ok: "bg-success", warn: "bg-warning", danger: "bg-danger" } as const;
const TEXT = { ok: "text-success", warn: "text-warning-foreground", danger: "text-danger" } as const;

/** Un límite: su nombre, lo que queda (en barra y en número) y cuándo se renueva. */
function Meter({ w, now }: { w: UsageWindow; now: number }) {
  const left = leftOf(w);
  const tone = usageTone(left);
  const reset = resetText(w, now);
  return (
    <div className="flex min-w-0 flex-col gap-1">
      <div className="flex items-baseline justify-between gap-2 text-xs leading-4">
        <span className="truncate font-medium text-foreground">{windowLabel(w)}</span>
        <span className={cn("shrink-0 font-semibold tabular-nums", TEXT[tone])}>{left} %</span>
      </div>
      <div role="meter" aria-label={`Lo que queda: ${windowLabel(w)}`} aria-valuemin={0} aria-valuemax={100} aria-valuenow={left}
        aria-valuetext={windowSentence(w, now)} className="h-1.5 overflow-hidden rounded-full bg-surface-muted ring-1 ring-inset ring-border">
        <div className={cn("h-full rounded-full transition-[width] duration-300", BAR[tone])} style={{ width: `${left}%` }} />
      </div>
      {reset && <span className="truncate text-[0.71875rem] leading-4 text-muted-foreground" title={reset}>{reset}</span>}
    </div>
  );
}

interface Props {
  usage: AccountUsage | undefined;
  /** Sin la línea de cuándo se apuntó (cuando ya se dice al lado). */
  hideReadAt?: boolean;
  className?: string;
}

/**
 * Lo que le queda a una cuenta en cada límite (5 h, semana…) y cuándo se renueva. Es lo que la herramienta apuntó la
 * última vez que habló con su servidor: se dice cuándo fue. Sin dato o si la herramienta no lo apunta, una línea (o nada).
 */
export function UsageMeters({ usage, hideReadAt, className }: Props) {
  const now = useNow();
  if (!usage || usage.state === "unsupported") return null;
  if (usage.state !== "ok" || usage.windows.length === 0) {
    const text = usage.state === "error" ? "No se pudo leer lo que le queda." : "Aún sin dato de uso: aparece cuando uses la cuenta.";
    return <p className={cn("text-xs text-muted-foreground", className)}>{text}</p>;
  }
  return (
    <div className={cn("flex min-w-0 flex-col gap-1.5", className)}>
      <div className="grid gap-x-5 gap-y-2.5 grid-cols-[repeat(auto-fill,minmax(9.5rem,1fr))]">
        {usage.windows.map((w) => <Meter key={`${w.kind}:${w.scope}:${w.minutes}`} w={w} now={now} />)}
      </div>
      {!hideReadAt && usage.readAt && (
        <span className="text-[0.71875rem] leading-4 text-muted-foreground"
          title="Lo apuntó la herramienta la última vez que habló con su servidor. Se pone al día al usar la cuenta.">
          Dato de {formatRelative(usage.readAt, now)}
        </span>
      )}
    </div>
  );
}
