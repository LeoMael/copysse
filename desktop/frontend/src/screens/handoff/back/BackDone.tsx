import type { HandoffReturn } from "../../../bridge/handoffTypes";
import type { Line } from "../../../bridge/types";
import { SuccessPanel } from "../../../components/SuccessPanel";
import { Button } from "../../../components/ui/button";
import { countText } from "../../../lib/format";
import type { Navigate } from "../../types";

/** Lo que pasó con la conversación, en llano. */
export function chatText(back: HandoffReturn): string {
  if (back.chat === "forked") {
    return `La conversación también cambió aquí: la del servidor ocupa su sitio y la tuya sigue entera como una aparte (${back.forkId}).`;
  }
  return "La conversación ya está aquí, con lo que hizo el agente: continúala como siempre.";
}

/** Terminado sin conflictos: el trabajo ya está aquí, sin commit, para revisarlo. */
export function BackDone({ back, result, onNavigate }: { back: HandoffReturn; result: Line[]; onNavigate: Navigate }) {
  return (
    <SuccessPanel title="El trabajo ya está aquí" details={result}
      description={`Se trajeron ${countText(back.applied, "archivo", "archivos")} de ${back.server} a ${back.root}, sin commit.`}
      next={[
        <>Revisa los cambios en tu editor o con <strong>git status</strong>, y haz commit cuando te parezca bien.</>,
        chatText(back),
        back.cleaned ? "El servidor quedó limpio: sin carpeta de trabajo, sin conversación y sin llave." : "El servidor se quedó como estaba.",
      ]}
      actions={<Button variant="primary" onClick={() => onNavigate({ screen: "home" })}>Volver al inicio</Button>} />
  );
}
