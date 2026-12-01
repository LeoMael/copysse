import { ArrowUpFromLine, KeyRound } from "lucide-react";
import type { Delivery, Server } from "../../../bridge/serverTypes";
import { EmptyState } from "../../../components/EmptyState";
import { ErrorNote } from "../../../components/ErrorNote";
import { OpDialog } from "../../../components/op/OpDialog";
import { PanelBar } from "../../../components/shell/PanelBar";
import { ReloadButton } from "../../../components/shell/ReloadButton";
import { Button } from "../../../components/ui/button";
import { Card } from "../../../components/ui/card";
import { Skeleton } from "../../../components/ui/skeleton";
import { useTools } from "../../../hooks/queries";
import { useDeliveries } from "../../../hooks/serverQueries";
import { useOperation } from "../../../hooks/useOperation";
import { toolNameIn } from "../../../lib/tools";
import type { Navigate } from "../../types";
import { DeliveryRow } from "./DeliveryRow";

/** Primero las pendientes y, en cada grupo, la más reciente. */
function inOrder(list: Delivery[]): Delivery[] {
  const rank = (d: Delivery) => (d.state === "pending" ? 0 : 1);
  return [...list].sort((a, b) => rank(a) - rank(b) || b.createdAt.localeCompare(a.createdAt));
}

/** Las cuentas subidas a `server`, con bajarlas a este equipo y quitarlas (lo confirma el backend). */
export function DeliveryList({ server, onNavigate }: { server: Server; onNavigate: Navigate }) {
  const deliveries = useDeliveries(server.name);
  const tools = useTools().data;
  const op = useOperation();
  const list = inOrder(deliveries.data ?? []);
  const send = <Button onClick={() => onNavigate({ screen: "send", what: "account", via: "server" })}><ArrowUpFromLine aria-hidden="true" /> Subir una cuenta</Button>;
  return (
    <div className="flex flex-col gap-4">
      <PanelBar text="Cuentas que dejaste para instalarlas en otro equipo tuyo. Caducan y, salvo que digan otra cosa, sirven una sola vez.">
        <ReloadButton label="Volver a mirar" query={deliveries} />
        {list.length > 0 && send}
      </PanelBar>
      <ErrorNote message={deliveries.error} todo="comprueba en Estado que el servidor responde y pulsa «Volver a mirar»." />
      {deliveries.loading && <div role="status" aria-label="Mirando el servidor…"><Skeleton className="h-28" /></div>}
      {deliveries.data && list.length === 0 && (
        <EmptyState icon={<KeyRound />} title={`No hay ninguna cuenta en ${server.name}.`} action={send}>
          Déjala desde Llevar y, en el otro equipo, instálala desde Traer.
        </EmptyState>
      )}
      {list.length > 0 && (
        <Card>
          <ul aria-label="Cuentas subidas" className="divide-y divide-border">
            {list.map((d) => (
              <DeliveryRow key={d.id} delivery={d} toolName={toolNameIn(tools, d.tool)} busy={op.state.phase !== "idle"}
                onPull={() => onNavigate({ screen: "receive", tab: "server", what: "account", fromServer: server.name, delivery: d.id })}
                onRemove={() => void op.run((b) => b.StartDeliveryRemove(server.name, d.id))} />
            ))}
          </ul>
        </Card>
      )}
      <OpDialog title="Quitar la cuenta del servidor" op={op} />
    </div>
  );
}
