import type { HandoffReturn } from "../../../bridge/handoffTypes";
import type { Line } from "../../../bridge/types";
import { SuccessPanel } from "../../../components/SuccessPanel";
import { Button } from "../../../components/ui/button";
import { countText } from "../../../lib/format";
import type { Navigate } from "../../types";
import { BackNotes, reviewText, serverText } from "./BackNotes";

/** Lo que pasó con la conversación, en llano. */
export function chatText(back: HandoffReturn): string {
  if (back.chat === "forked") {
    return `La conversación también cambió aquí: la del servidor ocupa su sitio y la tuya sigue entera como una aparte (${back.forkId}).`;
  }
  const saved = back.savedSpace ? ` También se guardó en el workspace ${back.savedSpace} (versión ${back.savedRev}).` : "";
  return `La conversación ya está aquí, con lo que hizo el agente: continúala como siempre.${saved}`;
}

/** Terminado sin conflictos: el trabajo ya está aquí, sin commit, para revisarlo. */
export function BackDone({ back, result, onNavigate }: { back: HandoffReturn; result: Line[]; onNavigate: Navigate }) {
  return (
    <SuccessPanel title="El trabajo ya está aquí" details={result}
      description={`Se trajeron ${countText(back.applied, "archivo", "archivos")} de ${back.server} a ${back.root}, sin commit.`}
      next={[reviewText(back), chatText(back), serverText(back)]}
      actions={<Button variant="primary" onClick={() => onNavigate({ screen: "home" })}>Volver al inicio</Button>}>
      <BackNotes back={back} />
    </SuccessPanel>
  );
}
