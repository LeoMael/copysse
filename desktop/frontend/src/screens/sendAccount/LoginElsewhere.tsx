import { FlowSection } from "../../components/flow/FlowSection";
import { NextSteps } from "../../components/flow/NextSteps";
import { elsewhereSteps } from "./sendSteps";

/** «Iniciar sesión en el otro equipo»: no hay nada que llevar; solo los pasos que hay que dar allí. */
export function LoginElsewhere({ n, toolName }: { n: number; toolName: string }) {
  const steps = elsewhereSteps("login", "file", toolName);
  return (
    <FlowSection wide n={n} title="En el otro equipo" status="active" description="Es una sesión independiente: este equipo sigue conectado.">
      <NextSteps title="Pasos" steps={steps} />
    </FlowSection>
  );
}
