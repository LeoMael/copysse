import { useState } from "react";
import { useOperation, type Operation } from "../../../hooks/useOperation";

export type SessionOp = "stop" | "remove" | "update";

export const SESSION_OP_TITLE: Record<SessionOp, string> = {
  stop: "Parar en el servidor", remove: "Borrar del servidor", update: "Actualizar copysse en el servidor",
};

export interface SessionOps {
  op: Operation;
  kind: SessionOp;
  busy: boolean;
  /** id: RemoteHandoff.id, RemoteChat.ref o RemoteProc.ref. Lo confirma el backend (de peligro si no lo pasó este equipo). */
  stop: (id: string) => void;
  /** A la papelera de allí. */
  remove: (ref: string) => void;
  update: () => void;
}

export function useSessionOps(server: string): SessionOps {
  const op = useOperation();
  const [kind, setKind] = useState<SessionOp>("stop");
  const run = (k: SessionOp, start: Parameters<Operation["run"]>[0]) => { setKind(k); void op.run(start); };
  return {
    op, kind, busy: op.state.phase !== "idle",
    stop: (id) => run("stop", (b) => b.StartServerSessionStop(server, id)),
    remove: (ref) => run("remove", (b) => b.StartServerSessionRemove(server, ref)),
    update: () => run("update", (b) => b.StartCopysseUpdate(server)),
  };
}
