import { Download } from "lucide-react";
import { useId, type ReactNode } from "react";
import type { Server } from "../../bridge/serverTypes";
import { Callout } from "../../components/Callout";
import { ErrorNote } from "../../components/ErrorNote";
import { FlowGrid, FlowStack } from "../../components/flow/FlowGrid";
import { useDone } from "../../components/flow/useDone";
import { WizardAside } from "../../components/flow/WizardAside";
import { FlowSection } from "../../components/flow/FlowSection";
import { PasswordField } from "../../components/form/PasswordField";
import { OpDialog } from "../../components/op/OpDialog";
import { ActionBar } from "../../components/shell/ActionBar";
import { Button } from "../../components/ui/button";
import { formatRelative } from "../../lib/format";
import { memberText } from "../../lib/stored";
import { toolName } from "../../lib/tools";
import type { ReceiveFlowProps } from "../receive/types";
import { DeliverySection } from "./DeliverySection";
import { ReceiveAccountDone } from "./ReceiveAccountDone";
import { TargetSection } from "./TargetSection";
import { TargetSummaryShort } from "./TargetSummary";
import { useServerReceive } from "./useServerReceive";

const NEXT = ["Ves qué se instala y confirmas los riesgos.", "Se instala tu sesión en la cuenta elegida.",
  "La entrega se borra del servidor: no se puede usar otra vez."];

/**
 * Traer → De mi servidor → Cuenta: la entrega (la pedida o la más reciente, ya elegida salvo que vaya sin frase), su frase de entrega, si la lleva, y en qué
 * cuenta (ya elegido) → Instalar. La frase se lee al enviar y se borra; si no es la buena, la entrega vuelve a su sitio.
 */
export function ServerReceive({ onDone, server, tool, account, delivery: wanted, space, picker, onNavigate }: ReceiveFlowProps & { server: Server; space: string; picker: ReactNode }) {
  const s = useServerReceive(server, space, { tool, account, delivery: wanted });
  const formId = useId();
  useDone(s.op.state.phase === "done", onDone);
  const { op, delivery, choice } = s;
  const phrase = !delivery?.noPassphrase;
  const busy = op.state.phase === "starting" || op.state.phase === "running";
  if (op.state.phase === "done") {
    const dest = s.target === "pick" && choice.tool ? { tool: choice.tool.id, toolName: toolName(choice.tool.id, choice.tool.name), account: choice.account } : null;
    return <ReceiveAccountDone dest={dest} result={op.state.result} onHome={() => onNavigate({ screen: "home" })}
      description={`Desde ${server.name}, sin navegador ni iniciar sesión${s.withPhrase ? ": solo con la frase de entrega" : ""}.`} />;
  }
  return (
    <>
      <FlowGrid>
        <DeliverySection n={2} s={s} serverName={server.name} picker={picker} />
        <FlowStack>
          <FlowSection n={3} title="Frase de entrega" status={!delivery ? "pending" : phrase ? "active" : "done"}
            description={phrase ? "La que escribiste al dejar tu sesión en el servidor." : "Esta entrega se dejó sin frase: no hay nada que escribir."}>
            {delivery && !phrase && <Callout tone="danger" title="No se puede comprobar que sea tuya">
              <p className="text-[0.8125rem]">Dice que la dejó {memberText(delivery.from)} {formatRelative(delivery.createdAt)}, pero sin frase pudo dejarla cualquiera que tenga la llave de este workspace, con otra cuenta. Instálala solo si la dejaste tú así.</p>
            </Callout>}
            <form id={formId} aria-label="Instalar la cuenta desde el servidor" className="flex flex-col gap-3 empty:hidden" onSubmit={(e) => { e.preventDefault(); s.install(); }}>
              {phrase && <PasswordField label="Frase de entrega" inputRef={s.pass} hint="No necesitas navegador ni iniciar sesión: solo esta frase. No es la de tu workspace." />}
              {phrase && <ErrorNote message={s.missing ? "Falta la frase de entrega." : undefined} />}
            </form>
          </FlowSection>
          {delivery && <TargetSection n={4} target={s.target} onTarget={s.setTarget} choice={choice} source="delivery" />}
        </FlowStack>
      </FlowGrid>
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
