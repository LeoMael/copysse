import { useState } from "react";
import type { StoredChat } from "../../../bridge/contentTypes";
import type { ServerRunReq } from "../../../bridge/handoffTypes";
import type { PushReq } from "../../../bridge/serverTypes";
import type { LoosePushReq } from "../../../bridge/workspaceTypes";
import type { Line } from "../../../bridge/types";
import { useOperation, type Operation } from "../../../hooks/useOperation";
import type { Destination } from "../../../lib/destinations";

export type ChatsOp = "push" | "pull" | "remove" | "run";

/** Una subida (o bajada) que falló, con lo que dijo el backend. */
export interface HubFailed {
  kind: "push" | "pull";
  lines: Line[];
}

export interface ServerChatsOps {
  op: Operation;
  kind: ChatsOp;
  /** Subir a un grupo: lo que se va a compartir, antes de la vista previa (null = nada pendiente). */
  sharing: PushReq | null;
  /** Subir de la cuenta elegida ([] = todo lo pendiente). En un grupo, antes enseña la vista previa (sharing). */
  push: (ids: string[]) => void;
  /** Subirlas sueltas, con su frase o libres. */
  pushLoose: (req: LoosePushReq, secret: string) => void;
  /** Traer a la cuenta elegida todo lo pendiente. */
  pullAll: () => void;
  /** Subir la versión de aquí de una guardada allí, de la cuenta donde está. */
  pushStored: (c: StoredChat) => void;
  /** Traer una guardada a la cuenta donde ya está o, si no está, a la elegida (si es de su herramienta) o a la principal. */
  pullStored: (c: StoredChat) => void;
  /** Usarla en el servidor. */
  run: (req: ServerRunReq) => void;
  /** Borrarla del servidor, nunca de aquí (lo confirma el backend, de peligro). */
  remove: (c: StoredChat) => void;
  /** Compartir lo de la vista previa, con la memoria o sin ella (el backend lo vuelve a confirmar). */
  share: (withMemory: boolean) => void;
  closeShare: () => void;
  /** La última que falló (null tras una que no, o al volver a intentarlo): se ve también al cerrar su diálogo. */
  failed: HubFailed | null;
  /** Al cerrar el diálogo de la operación. */
  closed: () => void;
}

/** Subir, traer y borrar en el destino elegido (un workspace o un grupo), con la cuenta de este equipo. */
export function useServerChatsOps(dest: Destination, tool: string, account: string): ServerChatsOps {
  const op = useOperation();
  const [kind, setKind] = useState<ChatsOp>("push");
  const [sharing, setSharing] = useState<PushReq | null>(null);
  const [failed, setFailed] = useState<HubFailed | null>(null);
  const { server, team, space } = dest;
  const begin = (k: ChatsOp) => { setKind(k); setSharing(null); setFailed(null); };
  const startPush = (req: PushReq) => { begin("push"); void op.run((b) => b.StartPush(req)); };
  const push = (from: { tool: string; account: string }, ids: string[]) => {
    const req = { server, team, space, ...from, ids, withMemory: false };
    if (team) setSharing(req);
    else startPush(req);
  };
  const pull = (to: { tool: string; account: string }, ids: string[]) => {
    begin("pull");
    void op.run((b) => b.StartPull({ server, team, space, ...to, ids, cwd: "" }));
  };
  return {
    op, kind, sharing, failed,
    push: (ids) => push({ tool, account }, ids),
    pushLoose: (req, secret) => { begin("push"); void op.run((b) => b.StartLoosePush(req, secret)); },
    pullAll: () => pull({ tool, account }, []),
    pushStored: (c) => push({ tool: c.tool, account: c.localAccount }, [c.id]),
    pullStored: (c) => pull({ tool: c.tool, account: c.localAccount || (c.tool === tool ? account : "") }, [c.id]),
    run: (req) => { begin("run"); void op.run((b) => b.StartServerRun(req, "")); },
    remove: (c) => { begin("remove"); void op.run((b) => b.StartChatRemove({ server, team, space, ids: [`${c.tool}:${c.id}`] })); },
    share: (withMemory) => { if (sharing) startPush({ ...sharing, withMemory }); },
    closeShare: () => setSharing(null),
    closed: () => {
      if ((kind === "push" || kind === "pull") && op.state.phase === "error" && !op.state.canceled) setFailed({ kind, lines: op.state.result });
    },
  };
}
