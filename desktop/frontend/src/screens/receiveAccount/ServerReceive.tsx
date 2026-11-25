import { Download } from "lucide-react";
import { useId } from "react";
import type { Server } from "../../bridge/serverTypes";
import { ErrorNote } from "../../components/ErrorNote";
import { WizardAside } from "../../components/flow/WizardAside";
import { FlowSection } from "../../components/flow/FlowSection";
import { PasswordField } from "../../components/form/PasswordField";
import { OpDialog } from "../../components/op/OpDialog";
import { ActionBar } from "../../components/shell/ActionBar";
import { Button } from "../../components/ui/button";
import { toolName } from "../../lib/tools";
import type { WizardProps } from "../types";
import { DeliverySection } from "./DeliverySection";
import { ReceiveAccountDone } from "./ReceiveAccountDone";
import { TargetSection } from "./TargetSection";
import { TargetSummaryShort } from "./TargetSummary";
import { useServerReceive } from "./useServerReceive";

const NEXT = ["Ves qué se instala y confirmas los riesgos.", "Se instala tu sesión en la cuenta elegida.",
  "La entrega se borra del servidor: no se puede usar otra vez."];

/**
 * Traer mi cuenta desde mi servidor: 1) la entrega (la más reciente, ya elegida), 2) su frase de entrega, 3) en
 * qué cuenta (ya elegido) → Instalar. La frase se lee al enviar y se borra; si no es la buena, la entrega vuelve a su sitio.
 */
export function ServerReceive({ server, tool, account, onNavigate }: WizardProps & { server: Server }) {
  const s = useServerReceive(server, { tool, account });
  const formId = useId();
  const { op, delivery, choice } = s;
  const busy = op.state.phase === "starting" || op.state.phase === "running";
  if (op.state.phase === "done") {
    const dest = s.target === "pick" && choice.tool ? { tool: choice.tool.id, toolName: toolName(choice.tool.id, choice.tool.name), account: choice.account } : null;
    return <ReceiveAccountDone dest={dest} result={op.state.result} onHome={() => onNavigate({ screen: "home" })}
      description={`Desde ${server.name}, sin navegador ni iniciar sesión: solo con la frase de entrega.`} />;
  }
  return (
    <>
      <div className="flex flex-col gap-3">
        <DeliverySection n={1} s={s} serverName={server.name} />
        <FlowSection n={2} title="Frase de entrega" status={delivery ? "active" : "pending"} description="La que escribiste al dejar tu sesión en el servidor.">
          <form id={formId} aria-label="Instalar la cuenta desde el servidor" className="flex flex-col gap-3" onSubmit={(e) => { e.preventDefault(); s.install(); }}>
            <PasswordField label="Frase de entrega" inputRef={s.pass} hint="No necesitas navegador ni iniciar sesión: solo esta frase. No es la de tu espacio." />
            <ErrorNote message={s.missing ? "Falta la frase de entrega." : undefined} />
          </form>
        </FlowSection>
        {delivery && <TargetSection n={3} target={s.target} onTarget={s.setTarget} choice={choice} source="delivery" />}
      </div>
      <ActionBar hint={delivery ? "Antes de instalar verás los riesgos y podrás cancelar." : "Primero, deja tu sesión en el servidor desde el otro equipo."}>
        <Button type="submit" form={formId} variant="primary" disabled={busy || !delivery}><Download aria-hidden="true" /> Instalar mi cuenta</Button>
      </ActionBar>
      <WizardAside next={NEXT} items={[
        { label: "Servidor", value: server.name },
        { label: "Entrega", value: delivery ? `${delivery.tool} · ${delivery.from}` : null },
        { label: "Se instala en", value: delivery ? <TargetSummaryShort target={s.target} choice={choice} source="delivery" /> : null },
      ]} />
      <OpDialog title="Traer mi cuenta" op={op} inlineDone />
    </>
  );
}
