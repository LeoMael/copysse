import { RefreshCw, ServerCog } from "lucide-react";
import { useState } from "react";
import type { Server } from "../../bridge/serverTypes";
import { OpDialog } from "../../components/op/OpDialog";
import { PageHeader } from "../../components/shell/PageHeader";
import { Button } from "../../components/ui/button";
import { Segment, Segmented } from "../../components/ui/segmented";
import { defaultServer, useServerChecks } from "../../hooks/serverQueries";
import { cn } from "../../lib/cn";
import type { Navigate } from "../types";
import { RemoveServerDialog } from "./RemoveServerDialog";
import { ServerCard } from "./ServerCard";
import { ServerHealth } from "./ServerHealth";
import { ServerTasks } from "./ServerTasks";
import { useServerActions } from "./useServerActions";

interface Props {
  servers: Server[];
  onAdd: () => void;
  onNavigate: Navigate;
}

const OP_TITLE = { fix: "Revisar el servidor", remove: "Quitar el servidor" } as const;

/** Mi servidor con servidor: cuál es, qué se puede hacer con él y su estado (como Diagnóstico), con sus acciones. */
export function ServerOverview({ servers, onAdd, onNavigate }: Props) {
  const [picked, setPicked] = useState<string | null>(null);
  const server = servers.find((s) => s.name === picked) ?? defaultServer(servers)!;
  const checks = useServerChecks(server.name);
  const a = useServerActions(server);
  const busy = a.op.state.phase !== "idle";
  return (
    <>
      <PageHeader title="Mi servidor" description="Tu servidor SSH propio guarda, cifradas, tus conversaciones y las entregas de tu cuenta: él no puede leerlas."
        actions={<>
          <Button onClick={onAdd}><ServerCog aria-hidden="true" /> Preparar otro servidor</Button>
          <Button onClick={checks.reload} disabled={checks.fetching}><RefreshCw className={cn(checks.fetching && "animate-spin")} aria-hidden="true" /> Volver a comprobar</Button>
        </>} />
      <div className="flex flex-col gap-6">
        {servers.length > 1 && (
          <Segmented label="Servidor">
            {servers.map((s) => <Segment key={s.name} active={s.name === server.name} onClick={() => setPicked(s.name)}>{s.name}</Segment>)}
          </Segmented>
        )}
        <ServerCard server={server} onRemove={a.askRemove} busy={busy} />
        <ServerTasks onNavigate={onNavigate} />
        <ServerHealth server={server} checks={checks} onFix={a.fix} busy={busy} />
      </div>
      {a.removing && <RemoveServerDialog server={server} onSubmit={a.remove} onClose={a.closeRemove} />}
      <OpDialog title={a.kind ? OP_TITLE[a.kind] : "Mi servidor"} op={a.op} />
    </>
  );
}
