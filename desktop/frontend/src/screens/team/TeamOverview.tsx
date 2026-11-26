import { LogIn, UsersRound } from "lucide-react";
import type { TeamEntry } from "../../bridge/teamTypes";
import { EmptyState } from "../../components/EmptyState";
import { ErrorNote } from "../../components/ErrorNote";
import { OpDialog } from "../../components/op/OpDialog";
import { PageHeader } from "../../components/shell/PageHeader";
import { Button } from "../../components/ui/button";
import { Skeleton } from "../../components/ui/skeleton";
import type { Query } from "../../hooks/useQuery";
import type { Navigate } from "../types";
import { MemberDialog } from "./MemberDialog";
import { TeamCard } from "./TeamCard";
import { TEAM_OP_TITLE, useTeamActions } from "./useTeamActions";

interface Props {
  teams: Query<TeamEntry[]>;
  onCreate: () => void;
  /** Unirse (a un grupo ya registrado aquí, o a otro). */
  onJoin: (team?: TeamEntry) => void;
  onNavigate: Navigate;
}

const ABOUT = "Pasaos conversaciones entre personas: cada grupo vive cifrado en un servidor SSH, en su propio usuario, y solo lo leen quienes tienen su frase.";

function NoTeams({ onCreate, onJoin }: Pick<Props, "onCreate" | "onJoin">) {
  return (
    <EmptyState icon={<UsersRound />} title="Aún no estás en ningún grupo."
      action={<><Button variant="primary" onClick={onCreate}>Crear grupo</Button><Button onClick={() => onJoin()}>Unirme a un grupo</Button></>}>
      Créalo si administras el servidor; si no, pide a quien lo administra que añada tu llave pública y te dé el nombre y la frase del grupo.
    </EmptyState>
  );
}

/** Tus grupos: cada uno con su estado, sus miembros y sus conversaciones; crear, unirse, dar el consentimiento, salir y administrar miembros. */
export function TeamOverview({ teams, onCreate, onJoin, onNavigate }: Props) {
  const a = useTeamActions();
  const busy = a.op.state.phase !== "idle";
  return (
    <>
      <PageHeader title="Grupo" description={ABOUT} actions={<>
        <Button onClick={() => onJoin()}><LogIn aria-hidden="true" /> Unirme a un grupo</Button>
        <Button variant="primary" onClick={onCreate}><UsersRound aria-hidden="true" /> Crear grupo</Button>
      </>} />
      <div className="flex flex-col gap-4">
        <ErrorNote message={teams.error} todo="comprueba que el servidor del grupo responde (en una terminal, ssh) y vuelve a abrir esta pantalla." />
        {teams.loading && <div role="status" aria-label="Mirando tus grupos…" className="flex flex-col gap-3"><Skeleton className="h-32" /><Skeleton className="h-32" /></div>}
        {teams.data?.length === 0 && <NoTeams onCreate={onCreate} onJoin={onJoin} />}
        {teams.data?.map((t) => (
          <TeamCard key={t.team} team={t} busy={busy} onConsent={() => a.consent(t)} onJoin={() => onJoin(t)}
            onChats={() => onNavigate({ screen: "hubChats", team: t.team })} onMembers={(mode) => a.askMember(t, mode)}
            onLeave={() => a.leave(t)} />
        ))}
      </div>
      {a.asking && <MemberDialog ask={a.asking} known={a.known[a.asking.team.team]} onSubmit={a.submitMember} onClose={a.closeMember} />}
      <OpDialog title={a.kind ? TEAM_OP_TITLE[a.kind] : "Grupo"} op={a.op} onClosed={a.closed} />
    </>
  );
}
