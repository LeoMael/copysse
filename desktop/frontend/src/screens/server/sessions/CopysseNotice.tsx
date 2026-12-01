import { Download } from "lucide-react";
import type { ServerSessions } from "../../../bridge/sessionTypes";
import { Callout } from "../../../components/Callout";
import { Button } from "../../../components/ui/button";

interface Props {
  sessions: ServerSessions;
  busy: boolean;
  onUpdate: () => void;
}

/** El copysse de allí falta o es antiguo: qué no se ve por eso y el botón para ponerlo al día. */
export function CopysseNotice({ sessions: { copysse: c, missing, server }, busy, onUpdate }: Props) {
  if (missing === "" && !c.needsUpdate) return null;
  const absent = missing === "no_copysse" || c.state === "missing";
  const title = absent ? `copysse no está en ${server}` : c.state === "unknown" ? `No se sabe qué copysse hay en ${server}` : `El copysse de ${server} es antiguo`;
  return (
    <Callout tone="warn" title={title}>
      <p>{missing === "" ? "Puede que no se vea todo lo que hay allí." : absent ? "Sin él solo se ven los trabajos que pasaste desde este equipo." : "No sabe decir qué hay abierto: puede que falten sesiones de otros equipos."}</p>
      <p className="text-[0.8125rem] text-muted-foreground">{c.version ? `Allí ${c.version}; aquí ${c.here}.` : `Aquí tienes ${c.here}.`}</p>
      <div><Button size="sm" variant="primary" disabled={busy} onClick={onUpdate}><Download aria-hidden="true" /> {absent ? "Instalar copysse" : "Actualizar copysse"}</Button></div>
    </Callout>
  );
}
