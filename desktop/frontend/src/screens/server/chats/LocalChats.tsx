import type { HubChat, HubList } from "../../../bridge/serverTypes";
import { ErrorNote } from "../../../components/ErrorNote";
import { Card } from "../../../components/ui/card";
import type { Query } from "../../../hooks/useQuery";
import { ChatsSkeleton } from "./ChatsSkeleton";
import { HubEmpty } from "./HubEmpty";
import { LocalChatRow } from "./LocalChatRow";

interface Props {
  list: Query<HubList>;
  chats: HubChat[];
  onStored: () => void;
  toolName: string;
  onPush: (c: HubChat) => void;
  busy: boolean;
  /** No se puede subir (un grupo sin tu consentimiento): «Subir» sale desactivado. */
  pushDisabled: boolean;
}

/** «Solo aquí»: las de la cuenta elegida que no se subieron (o se borraron del servidor). */
export function LocalChats({ list, chats, onStored, toolName, onPush, busy, pushDisabled }: Props) {
  if (list.error) return <ErrorNote message={list.error} todo="comprueba en Estado que el servidor responde y vuelve a intentarlo." />;
  if (list.loading) return <ChatsSkeleton />;
  if (chats.length === 0) return <HubEmpty tab="local" otherCount={(list.data?.chats.length ?? 0)} onOther={onStored} />;
  return (
    <Card className="relative fill:min-h-24 fill:overflow-y-auto">
      <ul aria-label="Solo aquí" className="divide-y divide-border">
        {chats.map((c) => <LocalChatRow key={`${c.tool}/${c.id}`} chat={c} toolName={toolName} onPush={() => onPush(c)} disabled={busy || pushDisabled} />)}
      </ul>
    </Card>
  );
}
