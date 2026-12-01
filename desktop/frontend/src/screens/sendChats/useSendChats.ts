import { useState } from "react";
import type { StartOp } from "../send/sendPart";
import type { Session, SessionList } from "../../bridge/types";
import { useExportPath, useSessions } from "../../hooks/queries";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { useDebounced } from "../../hooks/useDebounced";
import { useOperation, type Operation } from "../../hooks/useOperation";
import type { Query } from "../../hooks/useQuery";
import type { Selection } from "../../hooks/useSelection";
import { filterSessions } from "../../lib/filter";
import { usePreselected } from "./usePreselected";
import { EMPTY_CHATS, type ChatsForm } from "./chatsForm";

export interface SendChatsState {
  form: ChatsForm;
  patch: (p: Partial<ChatsForm>) => void;
  list: Query<SessionList>;
  /** Las que se ven (proyecto y búsqueda aplicados). */
  visible: Session[];
  /** Las marcadas, se vean o no. */
  chosen: Session[];
  selection: Selection;
  out: string;
  op: Operation;
  /** La operación de crear el archivo, sin empezarla. */
  exportOp: StartOp;
  start: () => void;
}

/** Estado de Llevar → Conversaciones. Cambiar de destino conserva lo marcado y lo escrito. */
export function useSendChats(choice: AccountChoice, preselected?: string[]): SendChatsState {
  const toolId = choice.tool?.id ?? "";
  const { account } = choice;
  const [form, setForm] = useState<ChatsForm>(EMPTY_CHATS);
  const patch = (p: Partial<ChatsForm>) => setForm((f) => ({ ...f, ...p }));
  const list = useSessions(toolId, account);
  const query = useDebounced(form.query);
  const all = list.data?.items ?? [];
  const visible = filterSessions(all.filter((s) => !form.project || s.cwd === form.project), query);
  const selection = usePreselected(`${toolId}:${account}`, preselected);
  const chosen = all.filter((s) => selection.has(s.id));
  const defOut = useExportPath(toolId, account, form.project);
  const out = form.out ?? defOut.data ?? "";
  const op = useOperation();
  const exportOp: StartOp = (b) => b.StartExport({ tool: toolId, account, ids: selection.ids, project: form.project,
    withMemory: form.withMemory && !form.share, withCheckpoints: form.withCheckpoints && !form.share, out, share: form.share });
  return { form, patch, list, visible, chosen, selection, out, op, exportOp, start: () => void op.run(exportOp) };
}
