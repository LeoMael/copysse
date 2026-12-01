import { useMemo, useState } from "react";
import type { ChatList, LocalChat } from "../../../bridge/chatTypes";
import { useDebounced } from "../../../hooks/useDebounced";
import { useSelection } from "../../../hooks/useSelection";
import { chatKey, NO_FILTER, visibleChats, type ChatFilter } from "./chatRows";

export interface ChatFilterState {
  filter: ChatFilter;
  patch: (p: Partial<ChatFilter>) => void;
  clear: () => void;
  /** Los filtros aplicados (la búsqueda, al dejar de escribir). */
  applied: ChatFilter;
  visible: LocalChat[];
  selected: ReadonlySet<string>;
  select: (keys: string[]) => void;
  /** Las marcadas, se vean o no. */
  chosen: LocalChat[];
}

const NONE: LocalChat[] = [];

/** Los filtros y lo marcado. Filtrar no desmarca: la barra dice cuántas no se ven. */
export function useChatFilter(list: ChatList | undefined, initial: Partial<ChatFilter>): ChatFilterState {
  const all = list?.chats ?? NONE;
  const [filter, setFilter] = useState<ChatFilter>({ ...NO_FILTER, ...initial });
  const query = useDebounced(filter.query);
  const applied = useMemo(() => ({ ...filter, query }), [filter, query]);
  const { ids, set } = useSelection("chats");
  const visible = useMemo(() => visibleChats(all, applied), [all, applied]);
  const selected = useMemo(() => new Set(ids), [ids]);
  const chosen = useMemo(() => all.filter((c) => selected.has(chatKey(c))), [all, selected]);
  return {
    filter, applied, visible, selected, chosen,
    patch: (p) => setFilter((f) => ({ ...f, ...p })),
    clear: () => setFilter((f) => ({ ...NO_FILTER, order: f.order })),
    select: set,
  };
}
