import { Activity, FolderLock, KeyRound, MonitorUp, Package, UsersRound } from "lucide-react";
import { useState } from "react";
import type { Server } from "../../../bridge/serverTypes";
import type { ServerSummary as Summary } from "../../../bridge/workspaceTypes";
import { ErrorNote } from "../../../components/ErrorNote";
import { PanelBar } from "../../../components/shell/PanelBar";
import { ReloadButton } from "../../../components/shell/ReloadButton";
import { Skeleton } from "../../../components/ui/skeleton";
import { OpenWorkspaceDialog } from "../../../components/workspace/OpenWorkspaceDialog";
import { useServerSummary } from "../../../hooks/spaceQueries";
import { countText, formatSize } from "../../../lib/format";
import { asksPassword } from "../../../lib/server";
import type { Navigate, ServerTab } from "../../types";
import { NoOwnServer } from "../NoOwnServer";
import type { ServerTabProps } from "../types";
import { SummaryCard } from "./SummaryCard";
import { SummaryWorkspaces } from "./SummaryWorkspaces";

const COPYSSE: Record<string, string> = { current: "copysse al día", old: "copysse antiguo: actualízalo en Estado", missing: "Sin copysse (solo hace falta para pasarle trabajo)" };

function Sessions({ s }: { s: NonNullable<Summary["sessions"]> }) {
  if (s.missing === "no_copysse") return <p>Falta copysse allí: hace falta para pasarle trabajo.</p>;
  return (
    <>
      <p>{s.handoffs > 0 ? countText(s.handoffs, "trabajo pasado al servidor", "trabajos pasados al servidor") : "Ningún trabajo en marcha."}</p>
      {s.open > 0 && <p className="text-muted-foreground">{countText(s.open, "conversación abierta", "conversaciones abiertas")} allí</p>}
    </>
  );
}

function Status({ s }: { s: NonNullable<Summary["status"]> }) {
  return (
    <>
      <p>copysse entra como <strong>{s.user}</strong>{s.dedicated && ", un usuario solo para él"}.</p>
      {s.canRoot && <p className="text-danger">Ese usuario puede hacerse administrador: no le pases trabajo.</p>}
      <p className="text-muted-foreground">{COPYSSE[s.copysseState] ?? "No se sabe si hay copysse allí."}</p>
    </>
  );
}

function Accounts({ a }: { a: Summary["accounts"] }) {
  return (
    <>
      <p>{a.pending > 0 ? countText(a.pending, "cuenta pendiente de bajar", "cuentas pendientes de bajar") : "Ninguna cuenta pendiente."}</p>
      {a.expired !== null && a.expired > 0 && <p className="text-muted-foreground">{countText(a.expired, "caducada", "caducadas")}</p>}
    </>
  );
}

function Cards({ data, onOpen, onNavigate }: { data: Summary; onOpen: (name: string) => void; onNavigate: Navigate }) {
  const go = (label: string, tab: ServerTab) => ({ label, run: () => onNavigate({ screen: "server", tab }) });
  const { errors, sessions, status, loose, teams } = data;
  return (
    <div className="grid grid-cols-[repeat(auto-fit,minmax(min(100%,22rem),1fr))] gap-3">
      <SummaryCard title="Workspaces" icon={FolderLock} error={errors.workspaces} action={go("Ver workspaces", "spaces")}><SummaryWorkspaces list={data.workspaces} onOpen={onOpen} /></SummaryCard>
      <SummaryCard title="Sesiones" icon={MonitorUp} error={errors.sessions} action={go("Ver sesiones", "sessions")}>{sessions && <Sessions s={sessions} />}</SummaryCard>
      <SummaryCard title="Cuentas" icon={KeyRound} action={go("Ver cuentas", "accounts")}><Accounts a={data.accounts} /></SummaryCard>
      <SummaryCard title="Suelto" icon={Package} error={errors.loose} action={go("Ver lo suelto", "spaces")}>
        <p>{loose && loose.items > 0 ? `${countText(loose.items, "cosa", "cosas")} · ${formatSize(loose.size)}` : "No hay nada suelto."}</p>
      </SummaryCard>
      <SummaryCard title="Grupos" icon={UsersRound} action={go("Ver grupos", "groups")}>
        <p>{teams.length > 0 ? teams.map((t) => t.team).join(", ") : "No estás en ningún grupo."}</p>
      </SummaryCard>
      <SummaryCard title="Estado" icon={Activity} error={errors.status} action={go("Ver estado", "status")}>{status && <Status s={status} />}</SummaryCard>
    </div>
  );
}

function SummaryPanel({ server, onNavigate }: { server: Server; onNavigate: Navigate }) {
  const summary = useServerSummary(server.name);
  const [opening, setOpening] = useState<string | null>(null);
  return (
    <div className="flex flex-col gap-4">
      <PanelBar text={`Lo que hay en ${server.name}, de un vistazo.`}><ReloadButton query={summary} label="Volver a mirar" /></PanelBar>
      {/* Si pide la contraseña, ya lo dice la pantalla con su campo. */}
      {!asksPassword(summary.error) && <ErrorNote message={summary.error} todo="comprueba que el servidor está encendido y pulsa «Volver a mirar»." />}
      {summary.loading && <div role="status" aria-label="Mirando el servidor…" className="grid gap-3 md:grid-cols-2"><Skeleton className="h-32" /><Skeleton className="h-32" /></div>}
      {summary.data && <Cards data={summary.data} onOpen={setOpening} onNavigate={onNavigate} />}
      {opening && <OpenWorkspaceDialog server={server.name} name={opening} onClose={() => setOpening(null)} />}
    </div>
  );
}

/** Servidor → Resumen: workspaces, sesiones, cuentas, lo suelto, grupos y estado, con una sola conexión. */
export function ServerSummary({ server, onNavigate }: ServerTabProps) {
  if (!server) return <NoOwnServer onNavigate={onNavigate}>Ahora solo estás en grupos: conecta el tuyo para guardar lo tuyo y pasarle trabajo.</NoOwnServer>;
  return <SummaryPanel key={server.name} server={server} onNavigate={onNavigate} />;
}
