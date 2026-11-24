import { CircleCheck } from "lucide-react";
import { cn } from "../../lib/cn";
import { MIN_PASSPHRASE } from "./passphrase";

/** Medidor de longitud de la frase de paso: ámbar hasta el mínimo, verde a partir de él. */
export function LengthMeter({ length }: { length: number }) {
  const ok = length >= MIN_PASSPHRASE;
  const pct = Math.min(100, Math.round((length / MIN_PASSPHRASE) * 100));
  return (
    <div className="flex flex-col gap-1">
      <div className="h-1.5 overflow-hidden rounded-full bg-surface-muted ring-1 ring-inset ring-border" role="meter"
        aria-label="Longitud de la frase de paso" aria-valuemin={0} aria-valuemax={MIN_PASSPHRASE} aria-valuenow={Math.min(length, MIN_PASSPHRASE)}>
        <div className={cn("h-full rounded-full transition-[width] duration-150", ok ? "bg-success" : "bg-warning")} style={{ width: `${pct}%` }} />
      </div>
      <p className={cn("flex items-center gap-1 text-xs", ok ? "text-success" : "text-muted-foreground")} aria-live="polite">
        {ok ? <><CircleCheck className="size-3.5" aria-hidden="true" /> Longitud suficiente.</> : `${length} de ${MIN_PASSPHRASE} caracteres como mínimo.`}
      </p>
    </div>
  );
}
