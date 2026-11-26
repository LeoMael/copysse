import { useState } from "react";
import type { PushReq } from "../../bridge/serverTypes";
import { useOperation, type Operation } from "../../hooks/useOperation";
import type { Destination } from "../../lib/destinations";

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
}

/** Subir y traer en el destino elegido (tu espacio o un grupo), con la cuenta de este equipo. */
export function useHubChatsOps(dest: Destination, tool: string, account: string): HubChatsOps {
  const op = useOperation();
  const [kind, setKind] = useState<"push" | "pull">("push");
  const [sharing, setSharing] = useState<PushReq | null>(null);
  const base = { server: dest.server, team: dest.team, tool, account };
  const startPush = (req: PushReq) => { setKind("push"); setSharing(null); void op.run((b) => b.StartPush(req)); };
  return {
    op, kind, sharing,
    push: (ids) => {
      const req = { ...base, ids, withMemory: false };
      if (dest.team) setSharing(req);
      else startPush(req);
    },
    share: (withMemory) => { if (sharing) startPush({ ...sharing, withMemory }); },
    closeShare: () => setSharing(null),
    pull: (ids) => { setKind("pull"); void op.run((b) => b.StartPull({ ...base, ids, cwd: "" })); },
  };
}
