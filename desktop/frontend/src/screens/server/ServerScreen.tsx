import { Activity, KeyRound, MessagesSquare, MonitorUp, Puzzle, UsersRound } from "lucide-react";
import { useState } from "react";
import { ErrorNote } from "../../components/ErrorNote";
import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { Segment, Segmented } from "../../components/ui/segmented";
import { Skeleton } from "../../components/ui/skeleton";
import { Tabs, type TabItem } from "../../components/ui/tabs";
import { defaultServer, personalServers, useServers } from "../../hooks/serverQueries";
import { HandoffScreen } from "../handoff/HandoffScreen";
import { TeamFlow } from "../team/TeamFlow";
import { TeamOverview } from "../team/TeamOverview";
import type { ScreenProps, ServerTab } from "../types";
import { ServerAccounts } from "./accounts/ServerAccounts";
import { ServerChats } from "./chats/ServerChats";
import { NoServer } from "./NoServer";
import { ServerSessions } from "./sessions/ServerSessions";
import { ServerSetup } from "./setup/ServerSetup";
import { ServerSkills } from "./skills/ServerSkills";
import { ServerStatus } from "./status/ServerStatus";
import type { ServerTabProps } from "./types";

function tabs(props: ServerTabProps): TabItem<ServerTab>[] {
  return [
    { id: "sessions", label: "Sesiones", icon: MonitorUp, content: <ServerSessions {...props} /> },
    { id: "chats", label: "Conversaciones", icon: MessagesSquare, content: <ServerChats {...props} /> },
    { id: "skills", label: "Skills", icon: Puzzle, content: <ServerSkills {...props} /> },
    { id: "accounts", label: "Cuentas", icon: KeyRound, content: <ServerAccounts {...props} /> },
    { id: "status", label: "Estado", icon: Activity, content: <ServerStatus {...props} /> },
    { id: "groups", label: "Grupos", icon: UsersRound, content: <TeamOverview onNavigate={props.onNavigate} /> },
  ];
}

const DESCRIPTION = "Lo tuyo que hay allí, cifrado, y lo que sigue trabajando. copysse solo habla con él por ssh.";

/** Servidor con sus pestañas; con varios servidores tuyos se elige cuál. Sin servidor ni grupo, cómo empezar. */
function ServerHome(props: ScreenProps) {
  const servers = useServers();
  const [picked, setPicked] = useState<string | null>(null);
  const own = personalServers(servers.data) ?? [];
  const server = own.find((s) => s.name === picked) ?? defaultServer(servers.data);
  return (
    <Page size="full" fill>
      <PageHeader title={server ? `Servidor: ${server.name}` : "Servidor"} description={DESCRIPTION} actions={own.length > 1 && (
        <Segmented label="Qué servidor">
          {own.map((s) => <Segment key={s.name} active={s.name === server?.name} onClick={() => setPicked(s.name)}>{s.name}</Segment>)}
        </Segmented>
      )} />
      <ErrorNote message={servers.error} todo="vuelve a abrir esta pantalla; si sigue, mira Este equipo." />
      {servers.loading && <div role="status" aria-label="Cargando…" className="flex flex-col gap-3"><Skeleton className="h-10" /><Skeleton className="h-40" /></div>}
      {servers.data?.length === 0 && <NoServer onNavigate={props.onNavigate} />}
      {servers.data && servers.data.length > 0 && <Tabs label="Qué ver del servidor" items={tabs({ ...props, server })} initial={props.tab} fill />}
    </Page>
  );
}

/** Servidor: sus pestañas o, mientras duran, sus asistentes (pasar o traer un trabajo, preparar un servidor, un grupo). */
export function ServerScreen(props: ScreenProps) {
  if (props.handoff) return <HandoffScreen {...props} />;
  if (props.flow === "setup") return <ServerSetup onNavigate={props.onNavigate} />;
  if (props.flow) return <TeamFlow create={props.flow === "createTeam"} team={props.team} onNavigate={props.onNavigate} />;
  return <ServerHome {...props} />;
}
