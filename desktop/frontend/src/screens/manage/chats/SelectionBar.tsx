import { Trash2 } from "lucide-react";
import type { LocalChat } from "../../../bridge/chatTypes";
import { ActionBar } from "../../../components/shell/ActionBar";
import { Button } from "../../../components/ui/button";
import { useTools } from "../../../hooks/queries";
import { lastUsedServer, useServers } from "../../../hooks/serverQueries";
import { countText } from "../../../lib/format";
import { sendOptions } from "./chatActions";
import { canTrash, commonAccount, totalSize } from "./chatRows";
import { SendMenu } from "./SendMenu";

interface Props {
  chosen: LocalChat[];
  /** De las marcadas, cuántas no se ven con los filtros de ahora. */
  hidden: number;
  busy: boolean;
  onSend: (via: "server" | "file") => void;
  onRemove: (chats: LocalChat[]) => void;
  onClear: () => void;
}

/** Con alguna marcada: cuántas y cuánto ocupan, y qué hacer con ellas a la vez. */
export function SelectionBar({ chosen, hidden, busy, onSend, onRemove, onClear }: Props) {
  const tools = useTools().data;
  const server = lastUsedServer(useServers().data);
  if (chosen.length === 0) return null;
  const from = commonAccount(chosen);
  const send = sendOptions(from?.tool ?? "", tools, server !== undefined);
  const removable = chosen.filter(canTrash);
  const stay = chosen.length - removable.length;
  const notes = [
    hidden > 0 && `${hidden} no se ${hidden === 1 ? "ve" : "ven"} con estos filtros.`,
    !from && "Para enviarlas, marca las de una sola cuenta.",
    stay > 0 && `${stay} no se ${stay === 1 ? "puede" : "pueden"} borrar (abierta, traspasada o sin borrado).`,
  ].filter(Boolean).join(" ");
  return (
    <ActionBar label="Con las marcadas" hint={<>
      <strong className="font-medium text-foreground">{countText(chosen.length, "marcada", "marcadas")} · {totalSize(chosen)}</strong>{notes && ` · ${notes}`}
    </>}>
      <Button variant="ghost" onClick={onClear}>Desmarcar</Button>
      <Button className="text-danger" disabled={busy || removable.length === 0} onClick={() => onRemove(removable)}><Trash2 aria-hidden="true" /> Borrar {removable.length}…</Button>
      <SendMenu size="md" variant="primary" label={`Enviar ${chosen.length} conversaciones marcadas`} text={`Enviar ${chosen.length}`} disabled={busy}
        onServer={send.toServer ? () => onSend("server") : undefined} onFile={send.toFile ? () => onSend("file") : undefined} />
    </ActionBar>
  );
}
