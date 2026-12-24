import type { ReactNode } from "react";
import type { OpState } from "../../hooks/opState";
import { cn } from "../../lib/cn";
import { Callout } from "../Callout";
import { CommandBox } from "../CommandBox";
import { LineList } from "../LineList";
import { Button } from "../ui/button";
import { DialogFooter } from "../ui/dialog";
import { ResumeCommands } from "./ResumeCommands";

const OUTCOME = {
  done: { cls: "text-success", heading: "Terminado" },
  canceled: { cls: "text-muted-foreground", heading: "Cancelado" },
  failed: { cls: "text-danger", heading: "No se completó" },
} as const;

/** El final de una operación: qué pasó (líneas del backend), cómo retomar y, si falló, qué hacer. */
export function OpResult({ state, onClose, hint }: { state: OpState; onClose: () => void; hint?: ReactNode }) {
  const outcome = state.phase === "done" ? "done" : state.canceled ? "canceled" : "failed";
  const { cls, heading } = OUTCOME[outcome];
  return (
    <section className="flex flex-col gap-3" aria-label="Resultado">
      <h3 data-outcome={outcome} className={cn("text-sm font-semibold", cls)}>{heading}</h3>
      <LineList lines={state.result} />
      {outcome === "done" && state.secretCode && <CommandBox command={state.secretCode} label="Código para el otro equipo" />}
      {outcome === "done" && <ResumeCommands commands={state.resume} />}
      {hint && (
        <Callout tone="warn" plain className="[&_ul]:list-disc [&_ul]:pl-5">{hint}</Callout>
      )}
      <DialogFooter>
        <Button variant="primary" autoFocus data-autofocus onClick={onClose}>Cerrar</Button>
      </DialogFooter>
    </section>
  );
}
