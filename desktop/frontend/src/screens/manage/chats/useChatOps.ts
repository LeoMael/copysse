import { useState } from "react";
import type { ChatListReq, LocalChat } from "../../../bridge/chatTypes";
import { useOperation, type Operation } from "../../../hooks/useOperation";

export type ChatOp = "remove" | "prune" | "restore" | "empty";

export const CHAT_OP_TITLE: Record<ChatOp, string> = {
  remove: "Borrar conversaciones", prune: "Limpiar las que no uso", restore: "Restaurar de la papelera", empty: "Vaciar la papelera",
};

export interface ChatOps {
  op: Operation;
  kind: ChatOp;
  remove: (chats: LocalChat[]) => void;
  prune: (req: ChatListReq) => void;
  restore: (ids: string[]) => void;
  /** Restaurar lo que se pueda de las que están incompletas o chocan. */
  recover: (ids: string[]) => void;
  empty: () => void;
}

/** Lo que cambia las conversaciones de este equipo: siempre lo confirma el backend (restaurar no pregunta: nunca pisa nada). */
export function useChatOps(): ChatOps {
  const op = useOperation();
  const [kind, setKind] = useState<ChatOp>("remove");
  const run = (k: ChatOp, start: Parameters<Operation["run"]>[0]) => { setKind(k); void op.run(start); };
  return {
    op, kind,
    remove: (chats) => run("remove", (b) => b.StartChatsRemove(chats.map(({ tool, account, id }) => ({ tool, account, id })))),
    prune: (req) => run("prune", (b) => b.StartChatsPrune(req)),
    restore: (ids) => run("restore", (b) => b.StartTrashRestore(ids)),
    recover: (ids) => run("restore", (b) => b.StartTrashRecover(ids)),
    empty: () => run("empty", (b) => b.StartTrashEmpty(0)),
  };
}
