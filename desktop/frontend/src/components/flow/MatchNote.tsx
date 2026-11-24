import { CircleCheck } from "lucide-react";
import { cn } from "../../lib/cn";
import type { PassphraseState } from "./passphrase";

/** Bajo «Repite la frase de paso»: si las dos coinciden (sin enseñar ninguna). */
export function MatchNote({ state }: { state: PassphraseState }) {
  if (!state.repeated) return <p className="text-xs text-muted-foreground">Escríbela otra vez, igual.</p>;
  return (
    <p className={cn("flex items-center gap-1 text-xs", state.match ? "text-success" : "text-muted-foreground")} aria-live="polite">
      {state.match ? <><CircleCheck className="size-3.5" aria-hidden="true" /> Coinciden.</> : "Aún no coinciden."}
    </p>
  );
}
