import { UsersRound } from "lucide-react";
import { useId } from "react";
import type { TeamEntry } from "../../bridge/teamTypes";
import { ErrorNote } from "../../components/ErrorNote";
import { FlowGrid } from "../../components/flow/FlowGrid";
import { FlowSection } from "../../components/flow/FlowSection";
import { passphraseOk } from "../../components/flow/passphrase";
import { PassphrasePair } from "../../components/flow/PassphrasePair";
import { TextField } from "../../components/form/TextField";
import { OpDialog } from "../../components/op/OpDialog";
import { ActionBar } from "../../components/shell/ActionBar";
import { Button } from "../../components/ui/button";
import { validTarget } from "../../lib/server";
import { SetupFailHint } from "../server/setup/SetupFailHint";
import type { Navigate } from "../types";
import { TeamDone } from "./TeamDone";
import { TeamExplainer } from "./TeamExplainer";
import { TeamNameSection } from "./TeamNameSection";
import { useTeamCreate, type TeamCreateState } from "./useTeamCreate";

interface Props {
  teams: TeamEntry[];
  onCancel: () => void;
  onDone: () => void;
  onNavigate: Navigate;
}

const PHRASE_NOTE = "Quien la tenga leerá todo el grupo: dásela a cada miembro por un canal seguro. copysse no la guarda en ningún sitio.";

function AdminSection({ s }: { s: TeamCreateState }) {
  const ok = validTarget(s.form.admin);
  return (
    <FlowSection n={1} title="Dónde vivirá el grupo" status={ok ? "done" : "active"}
      description="El servidor SSH donde está (o estará) tu servidor propio: el grupo tiene allí su propio usuario.">
      <TextField label="Administrador del servidor (usuario@equipo)" value={s.form.admin} onChange={(admin) => s.patch({ admin })}
        placeholder="root@vps.example.com" hint={s.tried && !ok ? "Escríbelo como usuario@equipo; por ejemplo, root@vps.example.com."
          : "Un usuario con sudo, o root. copysse lo usa una sola vez, ahora, para crear el usuario del grupo."} />
    </FlowSection>
  );
}

function hintOf(s: TeamCreateState): string {
  if (s.problem) return s.problem;
  return s.known ? "Antes confirmarás lo que aceptas al compartir con el grupo." : "Antes verás la orden como administrador y la confirmarás.";
}

/**
 * «Crear un grupo» en apartados numerados: dónde (el administrador, si su servidor aún no está aquí), el nombre,
 * qué hará copysse y la frase del grupo dos veces. Un botón que dice lo que hace.
 */
export function TeamCreateForm({ teams, onCancel, onDone, onNavigate }: Props) {
  const s = useTeamCreate(teams);
  const formId = useId();
  const { op, phrase } = s;
  if (op.state.phase === "done") return <TeamDone team={s.form.team.trim()} created result={op.state.result} onDone={onDone} onNavigate={onNavigate} />;
  const first = s.known ? 1 : 2;
  const busy = op.state.phase === "starting" || op.state.phase === "running";
  return (
    <>
      <FlowGrid>
        {!s.known && <AdminSection s={s} />}
        <TeamNameSection n={first} team={s.form.team} name={s.form.name} onTeam={(team) => s.patch({ team })} onName={(name) => s.patch({ name })}
          tried={s.tried} description={s.known ? `Su servidor ya está en este equipo (${s.known.server}).` : "Cómo se llamará y cómo te verán en él."} />
        {!s.known && <TeamExplainer n={first + 1} team={s.form.team.trim()} />}
        <FlowSection n={s.known ? 2 : 4} title="Frase del grupo" status={passphraseOk(phrase.pass) ? "done" : "active"}
          description="Cifra todo lo que hay en el grupo.">
          <form id={formId} aria-label="Crear un grupo" className="flex flex-col gap-3" onSubmit={(e) => { e.preventDefault(); s.submit(); }}>
            <PassphrasePair first={phrase.p1} second={phrase.p2} onChange={phrase.onPassphrase} label="Frase del grupo" note={PHRASE_NOTE} />
            <ErrorNote message={phrase.error || undefined} todo="revisa los dos campos: lo que escribiste sigue ahí." />
          </form>
        </FlowSection>
      </FlowGrid>
      <ActionBar hint={hintOf(s)}>
        <Button onClick={onCancel}>Cancelar</Button>
        <Button type="submit" form={formId} variant="primary" disabled={busy}><UsersRound aria-hidden="true" /> Crear grupo</Button>
      </ActionBar>
      <OpDialog title="Crear el grupo" op={op} inlineDone errorHint={s.known ? undefined : <SetupFailHint />} />
    </>
  );
}
