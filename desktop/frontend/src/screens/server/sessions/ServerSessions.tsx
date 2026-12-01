import { MonitorUp } from "lucide-react";
import { useState } from "react";
import type { RemoteHandoff, ServerSessions as Sessions } from "../../../bridge/sessionTypes";
import { EmptyState } from "../../../components/EmptyState";
import { ErrorNote } from "../../../components/ErrorNote";
import { CheckField } from "../../../components/form/CheckField";
import { OpDialog } from "../../../components/op/OpDialog";
import { PanelBar } from "../../../components/shell/PanelBar";
import { ReloadButton } from "../../../components/shell/ReloadButton";
import { SectionHeader } from "../../../components/shell/SectionHeader";
import { SplitView } from "../../../components/shell/SplitView";
import { Button } from "../../../components/ui/button";
import { Card } from "../../../components/ui/card";
import { Skeleton } from "../../../components/ui/skeleton";
import { useServerSessions } from "../../../hooks/sessionQueries";
import { NEW_HANDOFF, type Navigate } from "../../types";
import { NoOwnServer } from "../NoOwnServer";
import type { ServerTabProps } from "../types";
import { CopysseNotice } from "./CopysseNotice";
import { EnterDialog } from "./EnterDialog";
import { RemoteChatViewer, type Seen } from "./RemoteChatViewer";
import { RemoteHandoffCard } from "./RemoteHandoffCard";
import { RemoteChatRow, RemoteProcRow } from "./RemoteRows";
import { ownChats, unknownState } from "./sessionText";
import { SESSION_OP_TITLE, useSessionOps, type SessionOps } from "./useSessionOps";

const CHECK = "comprueba en Estado que el servidor responde y pulsa «Volver a mirar».";

/** «Ver también las cerradas»: se piden aparte, sin vaciar lo que ya se ve. */
interface ClosedChats {
  all: boolean;
  setAll: (v: boolean) => void;
  loading: boolean;
  error: string | undefined;
}

interface SectionProps {
  data: Sessions;
  ops: SessionOps;
  onShow: (s: Seen) => void;
}

interface HandoffsProps extends SectionProps {
  onEnter: (h: RemoteHandoff) => void;
  onNavigate: Navigate;
}

/** Los trabajos pasados al servidor, desde cualquier equipo. */
function Handoffs({ data, ops, onShow, onEnter, onNavigate }: HandoffsProps) {
  if (data.handoffs.length === 0) return null;
  return (
    <section aria-label="Trabajos pasados al servidor" className="flex flex-col gap-3">
      <SectionHeader title="Trabajos pasados al servidor" description="Desde cualquiera de tus equipos." />
      <ul className="grid grid-cols-[repeat(auto-fit,minmax(min(100%,24rem),1fr))] gap-3">
        {data.handoffs.map((h) => {
          const unknown = unknownState(h, data);
          return (
            <li key={h.id}>
              <RemoteHandoffCard handoff={h} server={data.server} unknown={unknown} busy={ops.busy}
                onEnter={() => onEnter(h)} onShow={() => onShow({ kind: "handoff", handoff: h, unknown })} onStop={() => ops.stop(h.id)}
                onBack={() => onNavigate({ screen: "server", tab: "sessions", handoff: h.id })} />
            </li>
          );
        })}
      </ul>
    </section>
  );
}

/** Las conversaciones que están allí sin copysse (y, si se pide, las cerradas). */
function Chats({ data, ops, onShow, closed }: SectionProps & { closed: ClosedChats }) {
  const { all, setAll, loading } = closed;
  const chats = ownChats(data.sessions);
  return (
    <section aria-label="Conversaciones en el servidor" className="flex flex-col gap-3">
      <SectionHeader title="Conversaciones abiertas allí" description="Las abrió sin copysse el mismo usuario: para entrar, usa la terminal en la que están.">
        <CheckField label="Ver también las cerradas" checked={all} onChange={setAll} />
      </SectionHeader>
      <ErrorNote message={closed.error} todo={CHECK} />
      {loading && <div role="status" aria-label="Mirando las cerradas…"><Skeleton className="h-12" /></div>}
      {!loading && chats.length === 0 && <p className="text-[0.8125rem] text-muted-foreground">{all ? "No hay ninguna conversación más en el servidor." : "Ahora no hay ninguna abierta sin copysse."}</p>}
      {chats.length > 0 && (
        <Card><ul aria-label="Conversaciones en el servidor" className="divide-y divide-border">
          {chats.map((c) => <RemoteChatRow key={c.ref} chat={c} busy={ops.busy} onShow={() => onShow({ kind: "chat", chat: c })} onStop={() => ops.stop(c.ref)} onRemove={() => ops.remove(c.ref)} />)}
        </ul></Card>
      )}
    </section>
  );
}

function Processes({ data, ops }: Pick<SectionProps, "data" | "ops">) {
  if (data.processes.length === 0) return null;
  return (
    <section aria-label="Procesos sin copysse" className="flex flex-col gap-3">
      <SectionHeader title="Procesos sin copysse" description="Agentes abiertos allí cuya conversación no se sabe." />
      <Card><ul className="divide-y divide-border">
        {data.processes.map((p) => <RemoteProcRow key={p.ref || `${p.tool}/${p.pid}`} proc={p} busy={ops.busy} onStop={() => ops.stop(p.ref)} />)}
      </ul></Card>
    </section>
  );
}

/** Lo que no se pudo mirar o no cabe: lo demás se ve igual. Un copysse antiguo ya lo dice su aviso. */
function Problems({ data }: { data: Sessions }) {
  const old = data.missing !== "";
  return (
    <>
      {data.handoffsError && !old && <ErrorNote message={`No se pudo mirar el trabajo: ${data.handoffsError}`} todo={CHECK} />}
      {data.sessionsError && !old && <ErrorNote message={`No se pudieron mirar las conversaciones abiertas: ${data.sessionsError}`} todo={CHECK} />}
      {data.truncated && <p className="text-[0.8125rem] text-warning-foreground">Hay más de las que se muestran.</p>}
    </>
  );
}

const seenKey = (s: Seen) => (s.kind === "handoff" ? s.handoff.id : s.chat.ref);

function SessionsPanel({ server, onNavigate }: { server: string; onNavigate: Navigate }) {
  const [all, setAll] = useState(false);
  const now = useServerSessions(server);
  const closed = useServerSessions(all ? server : null, true);
  const query = { fetching: now.fetching || closed.fetching, reload: () => { now.reload(); closed.reload(); } };
  const ops = useSessionOps(server);
  const [seen, setSeen] = useState<Seen | null>(null);
  const [entering, setEntering] = useState<RemoteHandoff | null>(null);
  const data = (all ? closed.data : undefined) ?? now.data;
  const known = data && data.missing !== "no_copysse" && !data.sessionsError;
  const nothing = data && !data.handoffsError && data.handoffs.length === 0;
  return (
    <div className="@container flex flex-col gap-6 fill:min-h-0 fill:flex-1 fill:gap-4">
      <PanelBar text="Lo que trabaja en el servidor: lo que pasó cualquiera de tus equipos y lo que se abrió allí sin copysse.">
        <ReloadButton query={query} label="Volver a mirar" />
        <Button variant="primary" onClick={() => onNavigate({ screen: "server", tab: "sessions", handoff: NEW_HANDOFF })}>
          <MonitorUp aria-hidden="true" /> Pasar un trabajo al servidor
        </Button>
      </PanelBar>
      <ErrorNote message={now.error} todo={CHECK} />
      {now.loading && <div role="status" aria-label="Mirando el servidor…" className="grid gap-3 @3xl:grid-cols-2"><Skeleton className="h-36" /><Skeleton className="h-36" /></div>}
      {data && <CopysseNotice sessions={data} busy={ops.busy} onUpdate={ops.update} />}
      {data && <Problems data={data} />}
      {data && (
        <SplitView empty="Pulsa «Ver» en un trabajo o en una conversación para leerla aquí." className="relative fill:overflow-y-auto fill:pb-1">
          <div className="grid items-start gap-6 @min-[80rem]/list:grid-cols-2 *:only:col-span-full">
            {nothing && <EmptyState icon={<MonitorUp />} title="Ahora no hay ningún trabajo en el servidor.">Pásale una conversación y el agente la sigue allí aunque apagues este equipo.</EmptyState>}
            <Handoffs data={data} ops={ops} onShow={setSeen} onEnter={setEntering} onNavigate={onNavigate} />
            {known && (
              <div className="flex min-w-0 flex-col gap-6">
                <Chats data={data} ops={ops} onShow={setSeen} closed={{ all, setAll, loading: closed.loading, error: closed.error }} />
                <Processes data={data} ops={ops} />
              </div>
            )}
          </div>
          {seen && <RemoteChatViewer key={seenKey(seen)} seen={seen} server={server} onClose={() => setSeen(null)} />}
        </SplitView>
      )}
      {entering && <EnterDialog handoff={entering} server={server} onClose={() => setEntering(null)} />}
      <OpDialog title={SESSION_OP_TITLE[ops.kind]} op={ops.op} />
    </div>
  );
}

/** Servidor → Sesiones: lo que trabaja allí, y pasar otro trabajo. */
export function ServerSessions({ server, onNavigate }: ServerTabProps) {
  if (!server) return <NoOwnServer onNavigate={onNavigate}>Los trabajos se pasan a tu propio servidor; en un grupo solo se comparten conversaciones.</NoOwnServer>;
  return <SessionsPanel key={server.name} server={server.name} onNavigate={onNavigate} />;
}
