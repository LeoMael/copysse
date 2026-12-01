import type { Line } from "../../bridge/types";
import { SuccessPanel } from "../../components/SuccessPanel";
import { Button } from "../../components/ui/button";
import { countText } from "../../lib/format";
import { CHATS_SERVER_NEXT } from "./chatsSteps";

interface Props {
  count: number;
  /** «a vps» o «al grupo acme». */
  to: string;
  result: Line[];
  onSee: () => void;
  onHome: () => void;
}

/** Subidas: dónde están y cómo seguirlas en otro equipo. */
export function PushDone({ count, to, result, onSee, onHome }: Props) {
  return (
    <SuccessPanel title={`${countText(count, "conversación subida", "conversaciones subidas")} ${to}`} nextTitle="En el otro equipo" next={CHATS_SERVER_NEXT}
      description="Van cifradas: el servidor no puede leerlas." details={result}
      actions={<><Button variant="primary" onClick={onHome}>Volver al inicio</Button><Button onClick={onSee}>Ver en el servidor</Button></>} />
  );
}
