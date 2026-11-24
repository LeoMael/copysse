import { LoaderCircle } from "lucide-react";
import { Button } from "../ui/button";

/**
 * La operación está en marcha. El foco va al aviso (no a «Cancelar»): un Enter despistado no cancela
 * nada y el lector de pantalla lee «Trabajando…» (o lo que se espera, con `label`).
 */
export function Working({ cancelling, onCancel, label = "Trabajando…" }: { cancelling: boolean; onCancel: () => void; label?: string }) {
  return (
    <div className="flex items-center gap-3 rounded-lg border border-border bg-surface-muted/60 px-4 py-3">
      <LoaderCircle className="size-4 shrink-0 animate-spin text-primary" aria-hidden="true" />
      <span role="status" tabIndex={-1} data-autofocus className="flex-1 text-sm outline-none">
        {cancelling ? "Cancelando…" : label}
      </span>
      <Button size="sm" disabled={cancelling} onClick={onCancel}>Cancelar</Button>
    </div>
  );
}
