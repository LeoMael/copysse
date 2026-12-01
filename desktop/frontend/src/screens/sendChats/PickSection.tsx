import { useState } from "react";
import { ErrorNote } from "../../components/ErrorNote";
import { FlowSection } from "../../components/flow/FlowSection";
import { LineList } from "../../components/LineList";
import { SessionTitles } from "../../components/SessionTitles";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { conversationsText } from "../../lib/format";
import { toolName } from "../../lib/tools";
import { ChatFilters } from "./ChatFilters";
import { totalSize } from "./chatsForm";
import { ConversationList } from "./ConversationList";
import { ConversationSkeleton } from "./ConversationSkeleton";
import { NoConversations } from "./NoConversations";
import type { SendChatsState } from "./useSendChats";

const SHOWN = 3;

function Summary({ s }: { s: SendChatsState }) {
  return (
    <div className="flex flex-col gap-2">
      <p className="text-sm font-medium text-foreground">{conversationsText(s.chosen.length)} · {totalSize(s.chosen)}</p>
      <SessionTitles sessions={s.chosen} shown={SHOWN} />
    </div>
  );
}

/** «Cuáles»: de qué cuenta y cuáles, plegable con su resumen. Llega plegado si ya venían marcadas. */
export function PickSection({ n, choice, s, folded }: { n: number; choice: AccountChoice; s: SendChatsState; folded: boolean }) {
  const { list, visible, form, patch, selection, chosen } = s;
  const [open, setOpen] = useState(!folded);
  const all = list.data?.items ?? [];
  const name = choice.tool ? toolName(choice.tool.id, choice.tool.name) : "la herramienta";
  const some = chosen.length > 0;
  return (
    <FlowSection n={n} title="Cuáles" status={some ? "done" : "active"} open={open || !some} onToggle={some ? () => setOpen((o) => !o) : undefined}
      description="Marca las que quieras continuar en otro sitio." summary={<Summary s={s} />}>
      <ChatFilters choice={choice} form={form} patch={patch} items={all} />
      <ErrorNote message={list.error} todo="comprueba la carpeta o elige otra cuenta." />
      <LineList lines={list.data?.warnings ?? []} label="Avisos" />
      {!list.data ? !list.error && <ConversationSkeleton />
        : visible.length === 0
          ? <NoConversations filtered={all.length > 0} query={form.query} toolName={name} onClear={() => patch({ query: "", project: "" })} />
          : <ConversationList items={visible} selection={selection} />}
    </FlowSection>
  );
}
