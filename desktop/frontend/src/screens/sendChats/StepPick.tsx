import type { SessionList } from "../../bridge/types";
import { TextField } from "../../components/fields";
import { LineList } from "../../components/LineList";
import { Skeleton } from "../../components/Skeleton";
import type { Selection } from "../../hooks/useSelection";
import { filterSessions } from "../../lib/filter";
import type { ChatsForm } from "./chatsForm";
import { ConversationList } from "./ConversationList";

interface Props {
  list: SessionList | undefined;
  form: ChatsForm;
  patch: (p: Partial<ChatsForm>) => void;
  selection: Selection;
}

export function StepPick({ list, form, patch, selection }: Props) {
  if (!list) return <Skeleton rows={4} label="Cargando conversaciones…" />;
  return (
    <div className="stack">
      <TextField type="search" label="Buscar" value={form.query} onChange={(query) => patch({ query })} placeholder="Escribe parte del título" />
      <LineList lines={list.warnings} label="Avisos" />
      <ConversationList items={filterSessions(list.items, form.query)} selection={selection} />
      <p className="hint" aria-live="polite">
        {selection.ids.length === 0 ? "Marca al menos una conversación para seguir." : `${selection.ids.length} marcada(s).`}
      </p>
    </div>
  );
}
