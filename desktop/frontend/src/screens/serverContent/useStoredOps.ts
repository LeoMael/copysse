import { useState } from "react";
import type { StoredChat, StoredSpace } from "../../bridge/contentTypes";
import { useOperation, type Operation } from "../../hooks/useOperation";

export interface StoredOps {
  op: Operation;
  kind: "pull" | "remove";
  /** Trae una conversación guardada a la cuenta de aquí donde ya está (o a la principal de su herramienta). */
  pull: (space: StoredSpace, chat: StoredChat) => void;
  /** La borra del servidor, nunca de aquí (lo confirma el backend, de peligro). */
  remove: (space: StoredSpace, chat: StoredChat) => void;
}

/** Traer y borrar del servidor una conversación de «Guardado allí». */
export function useStoredOps(): StoredOps {
  const op = useOperation();
  const [kind, setKind] = useState<"pull" | "remove">("pull");
  return {
    op, kind,
    pull: ({ server, team }, c) => {
      setKind("pull");
      void op.run((b) => b.StartPull({ server, team, tool: c.tool, account: c.localAccount, ids: [c.id], cwd: "" }));
    },
    remove: ({ server, team }, c) => {
      setKind("remove");
      void op.run((b) => b.StartChatRemove({ server, team, ids: [`${c.tool}:${c.id}`] }));
    },
  };
}
