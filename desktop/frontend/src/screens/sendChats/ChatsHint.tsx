import { countText } from "../../lib/format";
import { totalSize } from "./chatsForm";
import type { SendChatsState } from "./useSendChats";

/** Cuántas hay marcadas (y cuánto ocupan) o, en el último paso, que antes se confirma. */
export function ChatsHint({ s }: { s: SendChatsState }) {
  const n = s.chosen.length;
  if (n === 0) return <>Marca al menos una conversación.</>;
  if (s.step === 0) {
    return <><span>{countText(n, "conversación marcada", "conversaciones marcadas")}</span><span className="tabular-nums"> · {totalSize(s.chosen)}</span></>;
  }
  return <>Antes lo confirmas.</>;
}
