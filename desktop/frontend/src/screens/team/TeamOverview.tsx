import { LogIn, UsersRound } from "lucide-react";
import { EmptyState } from "../../components/EmptyState";
import { ErrorNote } from "../../components/ErrorNote";
import { OpDialog } from "../../components/op/OpDialog";
import { PanelBar } from "../../components/shell/PanelBar";
import { Button } from "../../components/ui/button";
import { Skeleton } from "../../components/ui/skeleton";
import { useTeams } from "../../hooks/serverQueries";
import type { Navigate } from "../types";
import { MemberDialog } from "./MemberDialog";
import { TeamCard } from "./TeamCard";
import { TEAM_OP_TITLE, useTeamActions } from "./useTeamActions";

const ABOUT = "Pasaos conversaciones entre personas: cada grupo vive cifrado en un servidor SSH, en su propio usuario, y solo lo leen quienes tienen su frase.";

function NoTeams() {
  return (
    <EmptyState icon={<UsersRound />} title="Aún no estás en ningún grupo.">
      Créalo si administras el servidor; si no, pide a quien lo administra que añada tu llave pública y te dé el nombre y la frase del grupo.
    </EmptyState>
  );
}

/** Servidor → Grupos: cada uno con su estado, sus miembros y sus conversaciones; crear, unirse, dar el consentimiento, salir y administrar miembros. */
export function TeamOverview({ onNavigate }: { onNavigate: Navigate }) {
  const teams = useTeams();
  const a = useTeamActions();
  const busy = a.op.state.phase !== "idle";
  const create = () => onNavigate({ screen: "server", flow: "createTeam" });
  const join = (team?: string) => onNavigate({ screen: "server", flow: "joinTeam", ...(team ? { team } : {}) });
  return (
    <>
      <div className="flex flex-col gap-4">
        <PanelBar text={ABOUT}>
          <Button onClick={() => join()}><LogIn aria-hidden="true" /> Unirme a un grupo</Button>
          <Button variant="primary" onClick={create}><UsersRound aria-hidden="true" /> Crear grupo</Button>
        </PanelBar>
        <ErrorNote message={teams.error} todo="comprueba que el servidor del grupo responde (en una terminal, ssh) y vuelve a abrir esta pantalla." />
        {teams.loading && <div role="status" aria-label="Mirando tus grupos…" className="flex flex-col gap-3"><Skeleton className="h-32" /><Skeleton className="h-32" /></div>}
        {teams.data?.length === 0 && <NoTeams />}
        <div className="grid grid-cols-[repeat(auto-fit,minmax(min(100%,40rem),1fr))] items-start gap-4 empty:hidden">
          {teams.data?.map((t) => (
            <TeamCard key={t.team} team={t} busy={busy} onConsent={() => a.consent(t)} onJoin={() => join(t.team)}
              onChats={() => onNavigate({ screen: "server", tab: "chats", team: t.team })} onMembers={(mode) => a.askMember(t, mode)}
              onLeave={() => a.leave(t)} />
          ))}
        </div>
      </div>
      {a.asking && <MemberDialog ask={a.asking} known={a.known[a.asking.team.team]} onSubmit={a.submitMember} onClose={a.closeMember} />}
      <OpDialog title={a.kind ? TEAM_OP_TITLE[a.kind] : "Grupos"} op={a.op} onClosed={a.closed} />
    </>
  );
}
