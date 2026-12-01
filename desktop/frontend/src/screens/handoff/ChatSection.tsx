import { FlowSection } from "../../components/flow/FlowSection";
import { Badge } from "../../components/ui/badge";
import { RadioCard, RadioGroup } from "../../components/ui/radio-group";
import { formatRelative, formatSize, sessionTitle } from "../../lib/format";
import { relativeTo } from "./handoffFields";
import type { HandoffState } from "./useHandoffForm";

/**
 * Apartado 2: la conversación que seguirá el agente. Por omisión, la más reciente; la que está abierta ahora sale
 * desactivada: solo se pasa cuando termina su respuesta y se cierra.
 */
export function ChatSection({ n, s }: { n: number; s: HandoffState }) {
  const status = !s.project ? "pending" : s.chat ? "done" : "active";
  return (
    <FlowSection n={n} title="Conversación" status={status}
      description="La conversación sigue en el servidor, con su memoria del proyecto. Aquí no la abras mientras tanto.">
      {s.chats.length === 0 ? (
        <p className="text-[0.8125rem] text-muted-foreground">No hay conversaciones de esta cuenta en esta carpeta.</p>
      ) : (
        <RadioGroup aria-label="Conversación" value={s.chat?.id ?? ""} onValueChange={(chat) => s.patch({ chat })}>
          {s.chats.map((c) => {
            const sub = relativeTo(s.project, c.cwd);
            return (
              <RadioCard key={c.id} value={c.id} disabled={c.running}
                title={<>{sessionTitle(c.title)}{c.running && <Badge tone="warn">Abierta ahora</Badge>}</>}>
                {c.running ? "Ciérrala cuando termine su respuesta y vuelve aquí."
                  : `${formatRelative(c.modTime)} · ${formatSize(c.size)}${sub ? ` · en ${sub}` : ""}`}
              </RadioCard>
            );
          })}
        </RadioGroup>
      )}
    </FlowSection>
  );
}
