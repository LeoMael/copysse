import { useEffect, useState } from "react";
import type { Server } from "../../bridge/serverTypes";
import { useToasts } from "../../components/toasts/ToastProvider";
import { useOperation, type Operation } from "../../hooks/useOperation";

export type ServerOp = "fix" | "remove";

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
}

/**
 * Las operaciones de Mi servidor. Al quitar el último servidor la pantalla pasa a «Preparar mi servidor» y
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
  };
}
