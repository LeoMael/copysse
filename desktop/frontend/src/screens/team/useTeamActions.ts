import { useState } from "react";
import type { ServerSetupReq } from "../../bridge/serverTypes";
import type { TeamEntry } from "../../bridge/teamTypes";
import { useOperation, type Operation } from "../../hooks/useOperation";

/** Añadir o quitar a alguien, o ver las llaves del grupo (sin cambiar nada). */
export type MemberMode = "add" | "remove" | "list";
export type TeamOp = "consent" | "leave" | MemberMode;

/** Añadir o quitar un miembro, o ver las llaves: el diálogo que pide los datos antes de la operación. */
export interface MemberAsk {
  team: TeamEntry;
  mode: MemberMode;
}

/** Las llaves de un grupo vistas en esta sesión («Ver sus llaves»), con el administrador que las leyó. */
export interface KnownKeys {
  admin: string;
  labels: string[];
}

export interface TeamActions {
  op: Operation;
  kind: TeamOp | null;
  asking: MemberAsk | null;
  /** Por grupo: las llaves que se vieron aquí (para elegir a quién quitar). No se guardan fuera de la pantalla. */
  known: Record<string, KnownKeys>;
  /** Ya unido sin consentimiento: darlo (team join sin frase; la llave ya está aquí). */
  consent: (t: TeamEntry) => void;
  /** Salir del grupo en este equipo: quitar su servidor (lo que se borra y lo que se queda lo confirma el backend). */
  leave: (t: TeamEntry) => void;
  askMember: (team: TeamEntry, mode: MemberMode) => void;
  closeMember: () => void;
  /** Con el administrador: añade su llave o la quita (confirmación de peligro del backend), o lista las llaves. */
  submitMember: (req: ServerSetupReq, mode: MemberMode) => void;
  /** Al cerrar el diálogo de la operación: recuerda las llaves vistas (o olvida la que se quitó). */
  closed: () => void;
}

export const TEAM_OP_TITLE: Record<TeamOp, string> = {
  consent: "Dar mi consentimiento",
  leave: "Salir del grupo",
  add: "Añadir un miembro",
  remove: "Quitar un miembro",
  list: "Llaves del grupo",
};

interface Last { team: string; admin: string; label: string }

/** Lo que se hace desde la tarjeta de un grupo, con su diálogo de operación. */
export function useTeamActions(): TeamActions {
  const op = useOperation();
  const [kind, setKind] = useState<TeamOp | null>(null);
  const [asking, setAsking] = useState<MemberAsk | null>(null);
  const [known, setKnown] = useState<Record<string, KnownKeys>>({});
  const [last, setLast] = useState<Last | null>(null);
  const closed = () => {
    if (!last || op.state.phase !== "done") return;
    if (kind === "list") setKnown((k) => ({ ...k, [last.team]: { admin: last.admin, labels: op.state.memberKeys } }));
    const seen = known[last.team];
    if (kind === "remove" && seen) setKnown((k) => ({ ...k, [last.team]: { ...seen, labels: seen.labels.filter((l) => l !== last.label) } }));
  };
  return {
    op, kind, asking, known, closed,
    consent: (t) => {
      setKind("consent");
      void op.run((b) => b.StartTeamJoin({ team: t.team, name: "", host: "", server: t.server }, ""));
    },
    leave: (t) => {
      setKind("leave");
      void op.run((b) => b.StartTeamLeave(t.server));
    },
    askMember: (team, mode) => setAsking({ team, mode }),
    closeMember: () => setAsking(null),
    submitMember: (req, mode) => {
      setKind(mode);
      setAsking(null);
      setLast({ team: req.team, admin: req.admin, label: req.removeMember });
      void op.run((b) => (mode === "list" ? b.StartTeamMembers(req) : b.StartServerSetup(req, "")));
    },
  };
}
