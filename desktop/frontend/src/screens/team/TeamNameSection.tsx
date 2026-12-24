import { TextField } from "../../components/form/TextField";
import { FlowSection } from "../../components/flow/FlowSection";
import { teamUser, validMemberName, validTeamName } from "../../lib/team";

interface Props {
  n: number;
  team: string;
  name: string;
  onTeam: (team: string) => void;
  onName: (name: string) => void;
  /** Se intentó enviar: lo que no vale se dice junto al campo. */
  tried: boolean;
  description: string;
}

/** El nombre del grupo (el usuario copysse-<grupo> en el servidor) y el tuyo en él (opcional). */
export function TeamNameSection({ n, team, name, onTeam, onName, tried, description }: Props) {
  const t = team.trim();
  const teamOk = validTeamName(t);
  const nameOk = validMemberName(name.trim());
  const teamHint = tried && !teamOk ? "Solo minúsculas, números y guiones, hasta 24; «personal» es un workspace tuyo, no un grupo."
    : `En el servidor, el grupo vive en su propio usuario: ${teamUser(t || "grupo")}.`;
  return (
    <FlowSection n={n} title="El grupo" status={teamOk && nameOk ? "done" : "active"} description={description}>
      <TextField label="Nombre del grupo" value={team} onChange={onTeam} placeholder="acme" hint={teamHint} />
      <TextField label="Tu nombre en el grupo (opcional)" value={name} onChange={onName} placeholder="Tu usuario de este equipo"
        hint={!nameOk ? "De 1 a 32 letras, números, espacios, «.», «_» o «-»." : "Así verán los demás quién subió cada conversación (es declarado, no una firma)."} />
    </FlowSection>
  );
}
