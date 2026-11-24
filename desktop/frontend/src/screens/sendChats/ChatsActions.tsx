import { ArrowLeft, ArrowRight, FileArchive } from "lucide-react";
import { ActionBar } from "../../components/shell/ActionBar";
import { Button } from "../../components/ui/button";
import { conversationsText } from "../../lib/format";
import { ChatsHint } from "./ChatsHint";
import type { SendChatsState } from "./useSendChats";

/** Siguiente / Atrás y el botón final, que dice lo que hace («Crear archivo con 2 conversaciones»). */
export function ChatsActions({ s }: { s: SendChatsState }) {
  const n = s.chosen.length;
  const busy = s.op.state.phase !== "idle";
  return (
    <ActionBar hint={<ChatsHint s={s} />}>
      {s.step === 0 ? (
        <Button variant="primary" disabled={n === 0} onClick={() => s.setStep(1)}>Siguiente <ArrowRight aria-hidden="true" /></Button>
      ) : (
        <>
          <Button onClick={() => s.setStep(0)} disabled={busy}><ArrowLeft aria-hidden="true" /> Atrás</Button>
          <Button variant="primary" disabled={!s.out || n === 0 || busy} onClick={s.start}>
            <FileArchive aria-hidden="true" /> Crear archivo con {conversationsText(n)}
          </Button>
        </>
      )}
    </ActionBar>
  );
}
