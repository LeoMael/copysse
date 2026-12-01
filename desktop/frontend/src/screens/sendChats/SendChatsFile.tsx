import { FileArchive } from "lucide-react";
import { FlowStack } from "../../components/flow/FlowGrid";
import { useDone } from "../../components/flow/useDone";
import { OpDialog } from "../../components/op/OpDialog";
import { ActionBar } from "../../components/shell/ActionBar";
import { Button } from "../../components/ui/button";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { conversationsText } from "../../lib/format";
import { useSendPart } from "../send/sendPart";
import type { SendFlowProps } from "../send/types";
import { chosenText, PICK_ONE } from "./chatsForm";
import { ChatsHint } from "./ChatsHint";
import { FileSections } from "./FileSections";
import { PickSection } from "./PickSection";
import { SendChatsAside } from "./SendChatsAside";
import { SendChatsDone } from "./SendChatsDone";
import type { SendChatsState } from "./useSendChats";

/** Conversaciones a un archivo: cuáles, qué incluir y dónde; el botón dice cuántas. Con otras cosas, solo sus apartados. */
export function SendChatsFile({ choice, s, onDone, chats, onNavigate }: SendFlowProps & { choice: AccountChoice; s: SendChatsState }) {
  const n = s.chosen.length;
  const missing = n === 0 ? PICK_ONE : s.out ? "" : "Falta dónde se guarda.";
  const { grouped, from } = useSendPart("chats", { summary: chosenText(s.chosen), missing, steps: 3, out: s.out, start: () => s.exportOp });
  useDone(s.op.state.phase === "done", onDone);
  if (s.op.state.phase === "done") {
    return <SendChatsDone out={s.out} count={n} result={s.op.state.result} onHome={() => onNavigate({ screen: "home" })} />;
  }
  return (
    <>
      <PickSection n={from} choice={choice} s={s} folded={Boolean(chats?.length)} />
      <FlowStack><FileSections from={from + 1} s={s} /></FlowStack>
      {!grouped && (
        <>
          <ActionBar hint={<ChatsHint s={s} />}>
            <Button variant="primary" disabled={!s.out || n === 0 || s.op.state.phase !== "idle"} onClick={s.start}>
              <FileArchive aria-hidden="true" /> {n > 0 ? `Crear archivo con ${conversationsText(n)}` : "Crear archivo"}
            </Button>
          </ActionBar>
          <SendChatsAside choice={choice} s={s} />
          <OpDialog title="Llevar conversaciones" op={s.op} inlineDone />
        </>
      )}
    </>
  );
}
