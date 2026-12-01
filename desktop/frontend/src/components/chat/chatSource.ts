// De dónde se lee un chat: de este equipo o de una conversación guardada en el servidor.
import type { ChatPage, ChatRef } from "../../bridge/chatTypes";
import type { ServerChatReq } from "../../bridge/sessionTypes";
import type { Line } from "../../bridge/types";
import { CHAT_PAGE, useChatPage } from "../../hooks/chatQueries";
import { useServerChat } from "../../hooks/sessionQueries";

export type ChatSource =
  | { kind: "local"; ref: ChatRef }
  | { kind: "server"; req: Omit<ServerChatReq, "from" | "limit"> };

/** Cuántos mensajes admite una página. */
export const MAX_PAGE = 1000;

/** Los del servidor se bajan enteros en cada página: pocas y grandes. */
export function pageSize(source: ChatSource): number {
  return source.kind === "server" ? MAX_PAGE : CHAT_PAGE;
}

export interface SourcePage {
  page: ChatPage | undefined;
  warnings: Line[];
  error: string | undefined;
  loading: boolean;
  fetching: boolean;
  reload: () => void;
}

/** Una página del chat, venga de donde venga (`from` negativo: los últimos). */
export function useSourcePage(source: ChatSource, from: number, limit: number): SourcePage {
  const local = useChatPage(source.kind === "local" ? source.ref : null, from, limit);
  const server = useServerChat(source.kind === "server" ? { ...source.req, from, limit } : null);
  const { error, loading, fetching, reload } = source.kind === "local" ? local : server;
  return { page: (source.kind === "local" ? local : server).data?.page, warnings: local.data?.warnings ?? [], error, loading, fetching, reload };
}
