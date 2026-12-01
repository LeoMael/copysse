import { useEffect, useState } from "react";
import type { Server } from "../../../bridge/serverTypes";
import { useToasts } from "../../../components/toasts/ToastProvider";
import { useOperation, type Operation } from "../../../hooks/useOperation";

export type ServerOp = "fix" | "remove" | "update";

export interface ServerActions {
  op: Operation;
  /** Qué operación está en curso (para el título del diálogo). */
  kind: ServerOp | null;
  removing: boolean;
  askRemove: () => void;
  closeRemove: () => void;
  remove: (purge: boolean) => void;
  /** Vuelve a revisar y, si hace falta, corrige los permisos del almacén (lo confirma el backend). */
  fix: () => void;
  /** Sube el copysse de aquí al servidor (lo confirma el backend). */
  update: () => void;
}

/**
 * Las operaciones de Servidor → Estado. Al quitar el último servidor, la pantalla se queda sin pestañas y
 * este diálogo desaparece: el resultado se anuncia también con un aviso.
 */
export function useServerActions(server: Server): ServerActions {
  const op = useOperation();
  const toast = useToasts();
  const [kind, setKind] = useState<ServerOp | null>(null);
  const [removing, setRemoving] = useState(false);
  const removed = kind === "remove" && op.state.phase === "done";
  useEffect(() => {
    if (removed) toast("ok", `Quitado ${server.name} de este equipo.`);
  }, [removed, toast, server.name]);
  return {
    op, kind, removing,
    askRemove: () => setRemoving(true),
    closeRemove: () => setRemoving(false),
    remove: (purge) => { setRemoving(false); setKind("remove"); void op.run((b) => b.StartServerRemove(server.name, purge)); },
    fix: () => { setKind("fix"); void op.run((b) => b.StartServerCheck(server.name)); },
    update: () => { setKind("update"); void op.run((b) => b.StartCopysseUpdate(server.name)); },
  };
}
