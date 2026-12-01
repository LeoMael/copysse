import { LogIn } from "lucide-react";
import { useId } from "react";
import type { TeamEntry } from "../../bridge/teamTypes";
import { ErrorNote } from "../../components/ErrorNote";
import { FlowGrid } from "../../components/flow/FlowGrid";
import { FlowSection } from "../../components/flow/FlowSection";
import { PasswordField } from "../../components/form/PasswordField";
import { TextField } from "../../components/form/TextField";
import { OpDialog } from "../../components/op/OpDialog";
import { ActionBar } from "../../components/shell/ActionBar";
import { Button } from "../../components/ui/button";
import { teamUser } from "../../lib/team";
import type { Navigate } from "../types";
import { MyPublicKey } from "./MyPublicKey";
import { TeamDone } from "./TeamDone";
import { TeamNameSection } from "./TeamNameSection";
import { useTeamJoin, type TeamJoinState } from "./useTeamJoin";

interface Props {
  teams: TeamEntry[];
  /** Llegar desde un grupo ya registrado aquí (su tarjeta en Grupos). */
  initial?: TeamEntry;
  onCancel: () => void;
  onDone: () => void;
  onNavigate: Navigate;
}

function HostSection({ s }: { s: TeamJoinState }) {
  const user = teamUser(s.form.team.trim() || "grupo");
  return (
    <FlowSection n={2} title="Dónde está el grupo" status={s.form.host.trim() ? "done" : "active"}
      description="El servidor SSH del grupo: el mismo nombre que usa quien lo administra (o uno de tu ~/.ssh/config).">
      <TextField label="Equipo del servidor" value={s.form.host} onChange={(host) => s.patch({ host })} placeholder="vps.example.com"
        hint={s.tried && s.problem.includes("equipo") ? s.problem : `Sin usuario: copysse entrará como ${user}, con la llave de este equipo.`} />
    </FlowSection>
  );
}

function KeyNote({ n }: { n: number }) {
  return (
    <FlowSection n={n} title="Antes, tu llave" status="done" description="Quien administra el servidor tiene que haberla añadido al grupo.">
      <div className="flex flex-col gap-2.5">
        <p className="text-[0.8125rem] leading-5">
          Pásale tu llave pública ssh: el archivo que acaba en <code>.pub</code> (por ejemplo, <code>~/.ssh/id_ed25519.pub</code>). Es pública; la otra,
          sin <code>.pub</code>, no se la des nunca. Él la añade en <strong>Servidor</strong> → <strong>Grupos</strong> → <strong>Administrar miembros</strong> → <strong>Añadir miembro</strong>.
        </p>
        <MyPublicKey />
      </div>
    </FlowSection>
  );
}

/** «Unirme a un grupo»: el grupo y tu nombre, dónde está (si su servidor aún no está aquí), tu llave y la frase del grupo. */
export function TeamJoinForm({ teams, initial, onCancel, onDone, onNavigate }: Props) {
  const s = useTeamJoin(teams, initial);
  const formId = useId();
  if (s.op.state.phase === "done") return <TeamDone team={s.form.team.trim()} created={false} result={s.op.state.result} onDone={onDone} onNavigate={onNavigate} />;
  const busy = s.op.state.phase === "starting" || s.op.state.phase === "running";
  const n = s.known ? 2 : 3;
  return (
    <>
      <FlowGrid>
        <TeamNameSection n={1} team={s.form.team} name={s.form.name} onTeam={(team) => s.patch({ team })} onName={(name) => s.patch({ name })}
          tried={s.tried} description={s.known ? `Su servidor ya está en este equipo (${s.known.server}).` : "El nombre que te dio quien creó el grupo."} />
        {!s.known && <HostSection s={s} />}
        {!s.known?.joined && <KeyNote n={n} />}
        <FlowSection n={s.known?.joined ? n : n + 1} wide={s.known !== undefined && !s.known.joined} title="Frase del grupo" status="active" description="Te la da quien creó el grupo.">
          <form id={formId} aria-label="Unirme a un grupo" className="flex flex-col gap-3" onSubmit={(e) => { e.preventDefault(); s.submit(); }}>
            <PasswordField label="Frase del grupo" inputRef={s.phraseRef}
              hint={s.known?.joined ? "Este equipo ya tiene la llave del grupo: puedes dejarla vacía." : "copysse no la guarda: solo la usa ahora."} />
            <ErrorNote message={s.phraseError || undefined} todo="escríbela y vuelve a pulsar «Unirme al grupo»." />
          </form>
        </FlowSection>
      </FlowGrid>
      <ActionBar hint={s.problem || "Antes confirmarás lo que aceptas al compartir con el grupo."}>
        <Button onClick={onCancel}>Cancelar</Button>
        <Button type="submit" form={formId} variant="primary" disabled={busy}><LogIn aria-hidden="true" /> Unirme al grupo</Button>
      </ActionBar>
      <OpDialog title="Unirme al grupo" op={s.op} inlineDone />
    </>
  );
}
