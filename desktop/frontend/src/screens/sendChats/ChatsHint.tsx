import { countText } from "../../lib/format";
import { PICK_ONE, totalSize } from "./chatsForm";
import type { SendChatsState } from "./useSendChats";

/** Cuántas hay marcadas y cuánto ocupan; y que antes se confirma. */
export function ChatsHint({ s }: { s: SendChatsState }) {
  const n = s.chosen.length;
  if (n === 0) return <>{PICK_ONE}</>;
  return <><span>{countText(n, "conversación marcada", "conversaciones marcadas")}</span><span className="tabular-nums"> · {totalSize(s.chosen)}</span>. Antes lo confirmas.</>;
}
