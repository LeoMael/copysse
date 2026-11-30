import { useState } from "react";
import type { PushReq } from "../../bridge/serverTypes";
import type { Line } from "../../bridge/types";
import { useOperation, type Operation } from "../../hooks/useOperation";
import type { Destination } from "../../lib/destinations";

/** Una subida (o bajada) que falló, con lo que dijo el backend. */
export interface HubFailed {
  kind: "push" | "pull";
  lines: Line[];
}

export interface HubChatsOps {
  op: Operation;
  kind: "push" | "pull";
  /** Subir a un grupo: lo que se va a compartir, antes de la vista previa (null = nada pendiente). */
  sharing: PushReq | null;
  /** En tu espacio sube ya; en un grupo, antes enseña la vista previa (sharing). */
  push: (ids: string[]) => void;
  /** Compartir lo de la vista previa, con la memoria o sin ella (el backend lo vuelve a confirmar). */
  share: (withMemory: boolean) => void;
  closeShare: () => void;
  pull: (ids: string[]) => void;
  /** La última que falló (null tras una que no, o al volver a intentarlo): se ve también al cerrar su diálogo. */
  failed: HubFailed | null;
  /** Al cerrar el diálogo de la operación. */
  closed: () => void;
}

/** Subir y traer en el destino elegido (tu espacio o un grupo), con la cuenta de este equipo. */
export function useHubChatsOps(dest: Destination, tool: string, account: string): HubChatsOps {
  const op = useOperation();
  const [kind, setKind] = useState<"push" | "pull">("push");
  const [sharing, setSharing] = useState<PushReq | null>(null);
  const [failed, setFailed] = useState<HubFailed | null>(null);
  const base = { server: dest.server, team: dest.team, tool, account };
  const startPush = (req: PushReq) => { setKind("push"); setSharing(null); setFailed(null); void op.run((b) => b.StartPush(req)); };
  return {
    op, kind, sharing,
    push: (ids) => {
      const req = { ...base, ids, withMemory: false };
      if (dest.team) setSharing(req);
      else startPush(req);
    },
    share: (withMemory) => { if (sharing) startPush({ ...sharing, withMemory }); },
    closeShare: () => setSharing(null),
    pull: (ids) => { setKind("pull"); setFailed(null); void op.run((b) => b.StartPull({ ...base, ids, cwd: "" })); },
    failed,
    closed: () => { if (op.state.phase === "error" && !op.state.canceled) setFailed({ kind, lines: op.state.result }); },
  };
}
