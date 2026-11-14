import { CircleCheck, CircleSlash, CircleX } from "lucide-react";
import type { ReactNode } from "react";
import type { OpState } from "../../hooks/opState";
import { cn } from "../../lib/cn";
import { LineList } from "../LineList";
import { Button } from "../ui/button";
import { DialogFooter } from "../ui/dialog";
import { ResumeCommands } from "./ResumeCommands";

export function OpResult({ state, onClose, hint }: { state: OpState; onClose: () => void; hint?: ReactNode }) {
  const ok = state.phase === "done";
  const [outcome, cls, heading, Icon] = ok ? ["done", "text-success", "Terminado", CircleCheck] as const
    : state.canceled ? ["canceled", "text-muted-foreground", "Cancelado", CircleSlash] as const
    : ["failed", "text-danger", "No se completó", CircleX] as const;
  return (
    <section className="flex flex-col gap-3" aria-label="Resultado">
      <h3 data-outcome={outcome} className={cn("flex items-center gap-2 text-sm font-semibold", cls)}><Icon className="size-4.5" aria-hidden="true" />{heading}</h3>
      <LineList lines={state.result} />
      {ok && <ResumeCommands commands={state.resume} />}
      {hint && <div className="rounded-lg border border-warning/30 bg-warning-soft px-4 py-3 text-sm [&_ul]:list-disc [&_ul]:pl-5 [&_p+p]:mt-1.5">{hint}</div>}
      <DialogFooter>
        <Button variant="primary" autoFocus data-autofocus onClick={onClose}>Cerrar</Button>
      </DialogFooter>
    </section>
  );
}
