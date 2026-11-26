import { useRef, useState, type RefObject } from "react";
import type { TeamEntry } from "../../bridge/teamTypes";
import { useOperation, type Operation } from "../../hooks/useOperation";
import { takeSecret } from "../../lib/secret";
import { teamServerName, validMemberName, validTeamName } from "../../lib/team";

/** Lo elegido al unirse. Sin secretos: la frase vive solo en su campo. */
export interface TeamJoinFields {
  /** El equipo del servidor, sin usuario (copysse entra como copysse-<grupo>). */
  host: string;
  team: string;
  name: string;
}

export interface TeamJoinState {
  form: TeamJoinFields;
  patch: (p: Partial<TeamJoinFields>) => void;
  /** El servidor del grupo ya está registrado aquí: no hace falta el equipo. */
  known: TeamEntry | undefined;
  problem: string;
  tried: boolean;
  /** Por qué no se envió (falta la frase); "" si nada. */
  phraseError: string;
  phraseRef: RefObject<HTMLInputElement | null>;
  op: Operation;
  submit: () => void;
}

const HOST_RE = /^[A-Za-z0-9_.%:[\]-]+$/;

function fieldProblem(f: TeamJoinFields, known: TeamEntry | undefined): string {
  if (!validTeamName(f.team.trim())) return "Escribe el nombre del grupo.";
  if (!known && f.host.includes("@")) return "Escribe solo el equipo del servidor, sin usuario@.";
  if (!known && !HOST_RE.test(f.host.trim())) return "Escribe el equipo del servidor.";
  if (!validMemberName(f.name.trim())) return "Revisa tu nombre en el grupo.";
  return "";
}

/**
 * «Unirme a un grupo»: dónde está y cómo se llama (si su servidor aún no está aquí), tu nombre y la frase del grupo.
 * Ya unido (llave aquí), sin frase: solo da el consentimiento que falta.
 */
export function useTeamJoin(teams: TeamEntry[], initial?: TeamEntry): TeamJoinState {
  const [form, setForm] = useState<TeamJoinFields>({ host: "", team: initial?.team ?? "", name: "" });
  const [tried, setTried] = useState(false);
  const [phraseError, setPhraseError] = useState("");
  const phraseRef = useRef<HTMLInputElement>(null);
  const op = useOperation();
  const known = teams.find((t) => t.team === form.team.trim());
  const submit = () => {
    setTried(true);
    if (fieldProblem(form, known)) return;
    const secret = takeSecret(phraseRef);
    if (!secret && !known?.joined) {
      setPhraseError("Falta la frase del grupo.");
      phraseRef.current?.focus();
      return;
    }
    setPhraseError("");
    const team = form.team.trim();
    const host = known ? "" : form.host.trim();
    const req = { team, name: form.name.trim(), host, server: known?.server ?? teamServerName(host, team) };
    void op.run((b) => b.StartTeamJoin(req, secret));
  };
  return { form, patch: (p) => setForm((f) => ({ ...f, ...p })), known, problem: fieldProblem(form, known), tried, phraseError, phraseRef,
    op, submit };
}
