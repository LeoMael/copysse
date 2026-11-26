import { useState } from "react";
import type { ServerSetupReq } from "../../bridge/serverTypes";
import type { TeamEntry } from "../../bridge/teamTypes";
import { useOperation, type Operation } from "../../hooks/useOperation";

export type MemberMode = "add" | "remove";
export type TeamOp = "consent" | MemberMode;

/** Añadir o quitar un miembro de un grupo: el diálogo que pide los datos antes de la operación. */
export interface MemberAsk {
  team: TeamEntry;
  mode: MemberMode;
}

export interface TeamActions {
  op: Operation;
  kind: TeamOp | null;
  asking: MemberAsk | null;
  /** Ya unido sin consentimiento: darlo (team join sin frase; la llave ya está aquí). */
  consent: (t: TeamEntry) => void;
  askMember: (team: TeamEntry, mode: MemberMode) => void;
  closeMember: () => void;
  /** server setup --team con el administrador: añade su llave o la quita (confirmación de peligro del backend). */
  submitMember: (req: ServerSetupReq) => void;
}

export const TEAM_OP_TITLE: Record<TeamOp, string> = {
  consent: "Dar mi consentimiento",
  add: "Añadir un miembro",
  remove: "Quitar un miembro",
};

/** Lo que se hace desde la tarjeta de un grupo, con su diálogo de operación. */
export function useTeamActions(): TeamActions {
  const op = useOperation();
  const [kind, setKind] = useState<TeamOp | null>(null);
  const [asking, setAsking] = useState<MemberAsk | null>(null);
  return {
    op, kind, asking,
    consent: (t) => {
      setKind("consent");
      void op.run((b) => b.StartTeamJoin({ team: t.team, name: "", host: "", server: t.server }, ""));
    },
    askMember: (team, mode) => setAsking({ team, mode }),
    closeMember: () => setAsking(null),
    submitMember: (req) => {
      setKind(req.removeMember ? "remove" : "add");
      setAsking(null);
      void op.run((b) => b.StartServerSetup(req, ""));
    },
  };
}
