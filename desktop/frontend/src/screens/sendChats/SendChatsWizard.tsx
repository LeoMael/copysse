import { useState } from "react";
import { StepHeading } from "../../components/flow/StepHeading";
import { StepIndicator } from "../../components/flow/StepIndicator";
import { OpDialog } from "../../components/op/OpDialog";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { findOption } from "../../lib/accountChoice";
import { toolName } from "../../lib/tools";
import type { Navigate } from "../types";
import { ChatsActions } from "./ChatsActions";
import { CHATS_STEPS } from "./chatsForm";
import { OptionsStep } from "./OptionsStep";
import { PickStep } from "./PickStep";
import { SendChatsAside } from "./SendChatsAside";
import { SendChatsDone } from "./SendChatsDone";
import { useSendChats } from "./useSendChats";

const DESCRIPTION = [
  "Marca las que quieras continuar en el otro equipo. Puedes buscar por título o carpeta.",
  "Revisa lo marcado, elige qué más incluir y dónde se guarda el archivo.",
];

/**
 * Asistente de dos pasos: 1) cuenta, proyecto y conversaciones; 2) qué incluir y dónde guardar. Atrás y
 * Siguiente conservan todo lo elegido. Al terminar, la pantalla de éxito con los pasos en el otro equipo.
 */
export function SendChatsWizard({ choice, onNavigate }: { choice: AccountChoice; onNavigate: Navigate }) {
  const s = useSendChats(choice);
  const [moved, setMoved] = useState(false);
  const go = (step: number) => { setMoved(true); s.setStep(step); };
  const nav = { ...s, setStep: go };
  const from = [findOption(choice.groups, choice.value)?.label, choice.tool && toolName(choice.tool.id, choice.tool.name)].filter(Boolean).join(" · ");
  if (s.op.state.phase === "done") {
    return <SendChatsDone out={s.out} count={s.chosen.length} result={s.op.state.result} onHome={() => onNavigate({ screen: "home" })} />;
  }
  return (
    <>
      <StepIndicator steps={CHATS_STEPS} current={s.step} />
      <StepHeading key={s.step} title={CHATS_STEPS[s.step]!} description={DESCRIPTION[s.step]} focusOnMount={moved} />
      {s.step === 0 ? <PickStep choice={choice} s={s} /> : <OptionsStep s={nav} from={from} onBack={() => go(0)} />}
      <ChatsActions s={nav} />
      <SendChatsAside choice={choice} s={s} />
      <OpDialog title="Llevar conversaciones" op={s.op} inlineDone />
    </>
  );
}
