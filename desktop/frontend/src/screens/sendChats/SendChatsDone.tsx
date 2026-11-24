import type { Line } from "../../bridge/types";
import { SavedFile } from "../../components/flow/SavedFile";
import { SuccessPanel } from "../../components/SuccessPanel";
import { Button } from "../../components/ui/button";
import { countText } from "../../lib/format";
import { CHATS_NEXT } from "./chatsSteps";

interface Props {
  out: string;
  count: number;
  result: Line[];
  onHome: () => void;
}

/** Terminado: dónde quedó el archivo y qué hacer en el otro equipo. */
export function SendChatsDone({ out, count, result, onHome }: Props) {
  return (
    <SuccessPanel title={`${countText(count, "conversación lista", "conversaciones listas")} para llevar`} nextTitle="En el otro equipo" next={CHATS_NEXT}
      description="El archivo no está cifrado: guárdalo en un sitio de confianza." details={result}
      actions={<Button variant="primary" onClick={onHome}>Volver al inicio</Button>}>
      <SavedFile path={out} />
    </SuccessPanel>
  );
}
