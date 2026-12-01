import { CircleCheck, CircleMinus, CircleSlash, CircleX, type LucideIcon } from "lucide-react";
import { useEffect, useRef, type ReactNode } from "react";
import { SavedFile } from "../../components/flow/SavedFile";
import { NextSteps } from "../../components/flow/NextSteps";
import { LineList } from "../../components/LineList";
import { SuccessPanel } from "../../components/SuccessPanel";
import { Button } from "../../components/ui/button";
import { cn } from "../../lib/cn";
import type { Via, What } from "../types";
import { groupSteps } from "./groupSteps";
import type { Outcome, PartResult } from "./useSendQueue";
import { whatLabel } from "./whatItems";

interface Props {
  results: PartResult[];
  via: Via;
  /** Nombre de tu servidor. */
  server: string;
  /** Volver a los apartados con lo que no se llevó. */
  onRetry: (whats: What[]) => void;
  onHome: () => void;
}

const LOOK: Record<Outcome, { text: string; Icon: LucideIcon; cls: string }> = {
  done: { text: "Hecho", Icon: CircleCheck, cls: "text-success" },
  error: { text: "No se completó", Icon: CircleX, cls: "text-danger" },
  canceled: { text: "Cancelado", Icon: CircleSlash, cls: "text-muted-foreground" },
  skipped: { text: "Sin empezar", Icon: CircleMinus, cls: "text-muted-foreground" },
};

/** Qué pasó con cada cosa, con lo que dijo el backend. */
function ResultList({ results }: { results: PartResult[] }) {
  return (
    <ul aria-label="Resultado de cada cosa" className="flex flex-col divide-y divide-border rounded-lg border border-border">
      {results.map(({ what, outcome, lines, out }) => {
        const { text, Icon, cls } = LOOK[outcome];
        return (
          <li key={what} className="flex items-start gap-3 px-4 py-3">
            <Icon className={cn("mt-0.5 size-4.5 shrink-0", cls)} aria-hidden="true" />
            <div className="flex min-w-0 flex-1 flex-col gap-2">
              <p className="text-sm font-medium">{whatLabel(what)} <span className={cn("font-normal", cls)}>· {text}</span></p>
              <LineList lines={lines} className="text-[0.8125rem]" />
              {out && <SavedFile path={out} locked={what === "account"} />}
            </div>
          </li>
        );
      })}
    </ul>
  );
}

/** No salió todo: sin la marca verde del éxito, y lo que falta se puede volver a intentar. */
function PartialPanel({ title, description, actions, children }: { title: string; description: string; actions: ReactNode; children: ReactNode }) {
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => heading.current?.focus(), []);
  return (
    <section data-wide="" aria-label="Resultado" className="overflow-hidden rounded-xl border border-border bg-surface shadow-sm">
      <div className="flex flex-col gap-0.5 border-b border-warning/30 bg-warning-soft/60 px-6 py-5">
        <h2 ref={heading} tabIndex={-1} className="text-lg font-semibold leading-7 tracking-[-0.01em] outline-none">{title}</h2>
        <p className="text-[0.8125rem] text-muted-foreground">{description}</p>
      </div>
      <div className="flex flex-col gap-5 px-6 py-5">{children}</div>
      <div className="flex flex-wrap items-center gap-2 border-t border-border bg-surface-muted/40 px-6 py-3.5">{actions}</div>
    </section>
  );
}

/** El resumen común de llevar varias cosas: el resultado de cada una, sin dar nada por hecho. */
export function SendResults({ results, via, server, onRetry, onHome }: Props) {
  const done = results.filter((r) => r.outcome === "done").map((r) => r.what);
  const left = results.filter((r) => r.outcome !== "done").map((r) => r.what);
  const next = groupSteps(done, via);
  const home = <Button variant={left.length > 0 ? "secondary" : "primary"} onClick={onHome}>Volver al inicio</Button>;
  if (left.length === 0) {
    return (
      <SuccessPanel title={via === "server" ? `Todo está en ${server}` : "Los archivos están listos"} nextTitle="En el otro equipo" next={next} actions={home}>
        <ResultList results={results} />
      </SuccessPanel>
    );
  }
  return (
    <PartialPanel title={done.length > 0 ? `Se llevó ${done.length} de ${results.length}` : "No se completó nada"}
      description={done.length > 0 ? "Solo lo que pone «Hecho» está en su sitio. Lo demás no se completó: mira por qué." : "Mira qué pasó con cada cosa antes de volver a intentarlo."}
      actions={<><Button variant="primary" onClick={() => onRetry(left)}>Volver a lo que falta</Button>{home}</>}>
      <ResultList results={results} />
      <NextSteps title="En el otro equipo, con lo hecho" steps={next} />
    </PartialPanel>
  );
}
