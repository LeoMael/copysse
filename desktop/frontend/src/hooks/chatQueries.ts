// Lecturas de Gestión → Conversaciones. Las claves empiezan por su grupo de MUTABLE_QUERIES: cualquier operación las invalida.
import { useBridge } from "../bridge/context";
import type { ChatInfo, ChatList, ChatListReq, ChatRef, ChatTranscript, ChatTrash } from "../bridge/chatTypes";
import { useQuery, type Query } from "./useQuery";

const MINUTE = 60_000;

/** Todas las conversaciones de este equipo, sin filtros. */
export const ALL_CHATS: ChatListReq = { tool: "", account: "", project: "", open: false, sort: "", olderThanDays: 0 };

/** Cuántos mensajes trae cada página del chat. */
export const CHAT_PAGE = 200;

const refKey = (r: ChatRef) => JSON.stringify([r.tool, r.account, r.id]);

/** Las conversaciones de este equipo (no se conecta). null = no se pide. */
export function useChats(req: ChatListReq | null = ALL_CHATS): Query<ChatList> {
  const bridge = useBridge();
  return useQuery(req ? `chats:${JSON.stringify(req)}` : null, () => bridge.ChatsList(req!), MINUTE);
}

/** Los datos exactos de una conversación. null = no se pide. */
export function useChatInfo(ref: ChatRef | null): Query<ChatInfo> {
  const bridge = useBridge();
  return useQuery(ref ? `chatInfo:${refKey(ref)}` : null, () => bridge.ChatInfo(ref!), MINUTE);
}

/**
 * Una página del chat, desde el mensaje `from` (1 = el primero; -N = los últimos N). La siguiente empieza en
 * `data.page.next` si `data.page.more`; las páginas ya vistas quedan guardadas.
 */
export function useChatPage(ref: ChatRef | null, from: number, limit = CHAT_PAGE): Query<ChatTranscript> {
  const bridge = useBridge();
  return useQuery(ref ? `chatPage:${refKey(ref)}:${from}:${limit}` : null, () => bridge.ChatShow(ref!, from, limit), MINUTE);
}

/** La papelera de conversaciones. */
export function useChatTrash(enabled = true): Query<ChatTrash> {
  const bridge = useBridge();
  return useQuery(enabled ? "chatTrash" : null, () => bridge.ChatsTrash(), MINUTE);
}
