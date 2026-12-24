import { Server } from "lucide-react";
import { useId } from "react";
import { FlowGrid } from "../../../components/flow/FlowGrid";
import { OpDialog } from "../../../components/op/OpDialog";
import { ActionBar } from "../../../components/shell/ActionBar";
import { Button } from "../../../components/ui/button";
import type { Navigate } from "../../types";
import { ServerSetupAside } from "./ServerSetupAside";
import { ServerSetupDone } from "./ServerSetupDone";
import { SetupExplainer } from "./SetupExplainer";
import { SetupFailHint } from "./SetupFailHint";
import { SetupWhereSection } from "./SetupWhereSection";
import { useServerSetup } from "./useServerSetup";

interface Props {
  onCancel: () => void;
  /** Terminado: ver el servidor. */
  onDone: () => void;
  onNavigate: Navigate;
}

const TITLE = "Preparar un usuario dedicado";

/** El asistente avanzado: dónde está el servidor, con su administrador, y qué hará copysse. No pide ninguna frase. */
export function ServerSetupForm({ onCancel, onDone, onNavigate }: Props) {
  const s = useServerSetup();
  const formId = useId();
  const { op } = s;
  if (op.state.phase === "done") return <ServerSetupDone login={s.login} name={s.name} result={op.state.result} onDone={onDone} onNavigate={onNavigate} />;
  const busy = op.state.phase === "starting" || op.state.phase === "running";
  return (
    <>
      <FlowGrid>
        <SetupWhereSection n={1} s={s} formId={formId} />
        <SetupExplainer n={2} login={s.login} />
      </FlowGrid>
      <ActionBar hint={s.targetOk ? "Antes de tocar nada verás la orden y la confirmarás." : "Escribe dónde está tu servidor."}>
        <Button onClick={onCancel}>Cancelar</Button>
        <Button type="submit" form={formId} variant="primary" disabled={busy}><Server aria-hidden="true" /> Preparar el usuario</Button>
      </ActionBar>
      <ServerSetupAside s={s} />
      <OpDialog title={TITLE} op={op} inlineDone errorHint={<SetupFailHint />} />
    </>
  );
}
