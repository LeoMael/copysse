import { MonitorUp } from "lucide-react";
import { SectionHeader } from "../../components/shell/SectionHeader";
import { Button } from "../../components/ui/button";
import { useHandoffs } from "../../hooks/handoffQueries";
import { lastUsedServer, useServers } from "../../hooks/serverQueries";
import { HandoffList } from "../handoff/HandoffList";
import { NEW_HANDOFF, type Navigate } from "../types";

const TITLE = "Trabajando en tu servidor";

/** Lo que trabaja en el servidor (una conexión por servidor). Sin servidor no sale; si no se pudo mirar, lo dice en una línea. */
export function HomeWorking({ onNavigate }: { onNavigate: Navigate }) {
  const list = useHandoffs();
  const server = lastUsedServer(useServers().data);
  const items = list.data ?? [];
  if (!list.error && items.length === 0 && !server) return null;
  return (
    <section aria-label={TITLE} className="@container flex flex-col gap-3">
      <SectionHeader title={TITLE}>
        <Button size="sm" variant="link" className="px-0" onClick={() => onNavigate({ screen: "server", tab: "sessions" })}>Ver sesiones</Button>
      </SectionHeader>
      {list.error && <p role="alert" className="text-[0.8125rem] text-warning-foreground">No se pudo mirar el trabajo que tienes en el servidor: {list.error}</p>}
      {items.length > 0 && <HandoffList items={items} onNavigate={onNavigate} />}
      {list.data && items.length === 0 && (
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-dashed border-input px-4 py-3">
          <p className="text-[0.8125rem] text-muted-foreground">Ahora nada. Pásale una conversación y el agente la sigue allí aunque apagues este equipo.</p>
          <Button size="sm" onClick={() => onNavigate({ screen: "server", tab: "sessions", handoff: NEW_HANDOFF })}><MonitorUp aria-hidden="true" /> Pasar un trabajo</Button>
        </div>
      )}
    </section>
  );
}
