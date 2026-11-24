import { ErrorNote } from "../../components/ErrorNote";
import { LineList } from "../../components/LineList";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { toolName } from "../../lib/tools";
import { ChatFilters } from "./ChatFilters";
import { ConversationList } from "./ConversationList";
import { ConversationSkeleton } from "./ConversationSkeleton";
import { NoConversations } from "./NoConversations";
import type { SendChatsState } from "./useSendChats";
import { Card } from "../../components/ui/card";

/** Paso 1: de qué cuenta y cuáles. Esqueleto mientras llega la lista; vacío con explicación y salida. */
export function PickStep({ choice, s }: { choice: AccountChoice; s: SendChatsState }) {
  const { list, visible, form, patch, selection } = s;
  const all = list.data?.items ?? [];
  const name = choice.tool ? toolName(choice.tool.id, choice.tool.name) : "la herramienta";
  return (
    <Card className="flex flex-col gap-4 p-5">
      <ChatFilters choice={choice} form={form} patch={patch} items={all} />
      <ErrorNote message={list.error} todo="comprueba la carpeta o elige otra cuenta." />
      <LineList lines={list.data?.warnings ?? []} label="Avisos" />
      {!list.data ? !list.error && <ConversationSkeleton />
        : visible.length === 0
          ? <NoConversations filtered={all.length > 0} query={form.query} toolName={name} onClear={() => patch({ query: "", project: "" })} />
          : <ConversationList items={visible} selection={selection} />}
    </Card>
  );
}
