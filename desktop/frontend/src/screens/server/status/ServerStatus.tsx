import { ServerCog } from "lucide-react";
import type { Server } from "../../../bridge/serverTypes";
import { OpDialog } from "../../../components/op/OpDialog";
import { PanelBar } from "../../../components/shell/PanelBar";
import { ReloadButton } from "../../../components/shell/ReloadButton";
import { Button } from "../../../components/ui/button";
import { useServerStatus } from "../../../hooks/sessionQueries";
import type { Navigate } from "../../types";
import { NoOwnServer } from "../NoOwnServer";
import type { ServerTabProps } from "../types";
import { RemoveServerDialog } from "./RemoveServerDialog";
import { ServerCard } from "./ServerCard";
import { ServerHealth } from "./ServerHealth";
import { StatusGrid } from "./StatusGrid";
import { useServerActions } from "./useServerActions";

const OP_TITLE = { fix: "Revisar el servidor", remove: "Quitar el servidor", update: "Actualizar copysse en el servidor" } as const;

function Status({ server, onNavigate }: { server: Server; onNavigate: Navigate }) {
  const status = useServerStatus(server.name);
  const a = useServerActions(server);
  const busy = a.op.state.phase !== "idle";
  return (
    <>
      <div className="@container flex flex-col gap-5">
        <PanelBar text="Con qué usuario entra copysse y qué tal está el servidor.">
          <ReloadButton query={status} label="Volver a comprobar" />
          <Button onClick={() => onNavigate({ screen: "server", flow: "setup" })}><ServerCog aria-hidden="true" /> Añadir servidor</Button>
        </PanelBar>
        {/* De arriba abajo y a todo el ancho: cuál es, qué hay allí y cómo está. En columnas, la de los avisos dejaba un
            hueco a un lado u otro según cuántos hubiera. */}
        <ServerCard server={server} onRemove={a.askRemove} busy={busy} />
        {status.data && <StatusGrid status={status.data} busy={busy} onUpdate={a.update} />}
        <ServerHealth server={server} checks={status.data?.checks} error={status.error} loading={status.loading} onFix={a.fix} busy={busy} />
      </div>
      {a.removing && <RemoveServerDialog server={server} onSubmit={a.remove} onClose={a.closeRemove} />}
      <OpDialog title={a.kind ? OP_TITLE[a.kind] : "Servidor"} op={a.op} />
    </>
  );
}

/** Servidor → Estado: cuál es, qué hay allí (copysse, usuario, agentes…), cómo está (como Diagnóstico, con sus arreglos), quitarlo y añadir otro. */
export function ServerStatus({ server, onNavigate }: ServerTabProps) {
  if (!server) return <NoOwnServer onNavigate={onNavigate}>Ahora solo estás en grupos: prepara el tuyo para guardar lo tuyo y pasarle trabajo.</NoOwnServer>;
  return <Status key={server.name} server={server} onNavigate={onNavigate} />;
}
