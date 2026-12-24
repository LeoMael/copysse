import { Activity, FolderLock, KeyRound, LayoutDashboard, MessagesSquare, MonitorUp, Plug, Puzzle, Unplug, UsersRound } from "lucide-react";
import type { Server } from "../../bridge/serverTypes";
import { EmptyState } from "../../components/EmptyState";
import { ErrorNote } from "../../components/ErrorNote";
import { OpDialog } from "../../components/op/OpDialog";
import { ServerPicker } from "../../components/server/ServerPicker";
import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { Button } from "../../components/ui/button";
import { Skeleton } from "../../components/ui/skeleton";
import { Tabs, type TabItem } from "../../components/ui/tabs";
import { lastUsedServer, personalServers, useServers } from "../../hooks/serverQueries";
import { TeamOverview } from "../team/TeamOverview";
import type { ScreenProps, ServerTab } from "../types";
import { ServerAccounts } from "./accounts/ServerAccounts";
import { ServerChats } from "./chats/ServerChats";
import { InstallKeyOffer } from "./connect/InstallKeyOffer";
import { PasswordNotice } from "./connect/PasswordNotice";
import { NoServer } from "./NoServer";
import { ServerSessions } from "./sessions/ServerSessions";
import { ServerSkills } from "./skills/ServerSkills";
import { ServerStatus } from "./status/ServerStatus";
import { ServerSummary } from "./summary/ServerSummary";
import type { ServerTabProps } from "./types";
import { useServerLink, type ServerLink } from "./useServerLink";
import { ServerWorkspaces } from "./workspaces/ServerWorkspaces";

function tabs(props: ServerTabProps): TabItem<ServerTab>[] {
  return [
    { id: "summary", label: "Resumen", icon: LayoutDashboard, content: <ServerSummary {...props} /> },
    { id: "spaces", label: "Workspaces", icon: FolderLock, content: <ServerWorkspaces {...props} /> },
    { id: "sessions", label: "Sesiones", icon: MonitorUp, content: <ServerSessions {...props} /> },
    { id: "chats", label: "Conversaciones", icon: MessagesSquare, content: <ServerChats {...props} /> },
    { id: "skills", label: "Skills", icon: Puzzle, content: <ServerSkills {...props} /> },
    { id: "accounts", label: "Cuentas", icon: KeyRound, content: <ServerAccounts {...props} /> },
    { id: "status", label: "Estado", icon: Activity, content: <ServerStatus {...props} /> },
    { id: "groups", label: "Grupos", icon: UsersRound, content: <TeamOverview onNavigate={props.onNavigate} /> },
  ];
}

const DESCRIPTION = "Lo tuyo que hay allí y lo que sigue trabajando. copysse solo habla con él por ssh.";

/** Lo que pide la conexión, encima de las pestañas: la contraseña o, tras escribirla, no volver a pedirla. */
function LinkNotices({ server, link }: { server: string; link: ServerLink }) {
  const { state, enter } = link;
  return (
    <>
      {state.kind === "password" && <PasswordNotice server={server} op={enter} />}
      {enter.state.phase === "done" && <div className="mb-5"><InstallKeyOffer server={server} onLater={enter.reset} /></div>}
      <OpDialog title={`Entrar en ${server}`} op={enter} inlineDone />
    </>
  );
}

/** Desconectado a propósito: nada vuelve a conectar solo. */
function Away({ server, onBack }: { server: Server; onBack: () => void }) {
  return (
    <EmptyState icon={<Unplug />} title={`Desconectado de ${server.name}.`} action={<Button variant="primary" onClick={onBack}><Plug aria-hidden="true" /> Volver a conectar</Button>}>
      Sigue en tu lista y lo de allí no cambia.
    </EmptyState>
  );
}

/** Servidor con sus pestañas y, arriba, cuál se mira. Sin servidor ni grupo, cómo empezar. */
export function ServerHome(props: ScreenProps) {
  const servers = useServers();
  const own = personalServers(servers.data) ?? [];
  const server = lastUsedServer(servers.data);
  const link = useServerLink(server?.name);
  return (
    <Page size="full" fill>
      <PageHeader title={server ? `Servidor: ${server.name}` : "Servidor"} description={DESCRIPTION} actions={server && (
        <ServerPicker servers={own} current={server} state={link.state} onSelect={link.select} onDisconnect={link.disconnect} onForget={link.askForget}
          onConnect={() => props.onNavigate({ screen: "server", flow: "connect" })} />
      )} />
      <ErrorNote message={servers.error} todo="vuelve a abrir esta pantalla; si sigue, mira Este equipo." />
      {servers.loading && <div role="status" aria-label="Cargando…" className="flex flex-col gap-3"><Skeleton className="h-10" /><Skeleton className="h-40" /></div>}
      {servers.data?.length === 0 && <NoServer onNavigate={props.onNavigate} />}
      {server && <LinkNotices key={server.name} server={server.name} link={link} />}
      {server && link.away && <Away server={server} onBack={link.back} />}
      {servers.data && servers.data.length > 0 && !link.away && (
        <Tabs label="Qué ver del servidor" items={tabs({ ...props, server })} initial={props.tab ?? (server ? "summary" : "groups")} fill />
      )}
      <OpDialog title="Olvidar el servidor" op={link.forget} />
    </Page>
  );
}
