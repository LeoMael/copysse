import { useState } from "react";
import type { TeamEntry } from "../../bridge/teamTypes";
import { usePassphrasePair, type PassphraseInput } from "../../components/flow/usePassphrasePair";
import { passphraseProblem } from "../../components/flow/passphrase";
import { useOperation, type Operation } from "../../hooks/useOperation";
import { validTarget } from "../../lib/server";
import { validMemberName, validTeamName } from "../../lib/team";

/** Lo elegido al crear un grupo. Sin secretos: la frase vive solo en los campos. */
export interface TeamCreateFields {
  /** administrador@equipo (con sudo): prepara el usuario del grupo. No hace falta si ya está registrado. */
  admin: string;
  team: string;
  /** Tu nombre en el grupo ("" = tu usuario de este equipo). */
  name: string;
}

export interface TeamCreateState {
  form: TeamCreateFields;
  patch: (p: Partial<TeamCreateFields>) => void;
  /** El servidor del grupo ya está registrado aquí: no hace falta el administrador. */
  known: TeamEntry | undefined;
  /** Lo primero que falta, en una frase ("" si nada). */
  problem: string;
  /** Se intentó enviar con algo que falta: se dice junto a los campos. */
  tried: boolean;
  phrase: Omit<PassphraseInput, "take">;
  op: Operation;
  submit: () => void;
}

function fieldProblem(f: TeamCreateFields, known: TeamEntry | undefined): string {
  if (!known && !validTarget(f.admin)) return "Escribe el administrador del servidor.";
  if (!validTeamName(f.team.trim())) return "Escribe el nombre del grupo.";
  if (known?.joined) return `Ya estás en el grupo ${known.team}: elige otro nombre.`;
  if (!validMemberName(f.name.trim())) return "Revisa tu nombre en el grupo.";
  return "";
}

/**
 * «Crear un grupo»: el administrador (si su servidor aún no está aquí), el nombre del grupo y el tuyo, y la frase
 * del grupo dos veces. Al enviar, la frase sale de los campos una sola vez.
 */
export function useTeamCreate(teams: TeamEntry[]): TeamCreateState {
  const [form, setForm] = useState<TeamCreateFields>({ admin: "", team: "", name: "" });
  const [tried, setTried] = useState(false);
  const { take, ...phrase } = usePassphrasePair();
  const op = useOperation();
  const known = teams.find((t) => t.team === form.team.trim());
  const problem = fieldProblem(form, known) || passphraseProblem(phrase.pass, "frase del grupo");
  const submit = () => {
    setTried(true);
    if (fieldProblem(form, known)) return;
    const secret = take("frase del grupo");
    if (secret === null) return;
    const req = { team: form.team.trim(), name: form.name.trim(), admin: known ? "" : form.admin.trim(), server: known?.server ?? "" };
    void op.run((b) => b.StartTeamInit(req, secret));
  };
  return { form, patch: (p) => setForm((f) => ({ ...f, ...p })), known, problem, tried, phrase, op, submit };
}
