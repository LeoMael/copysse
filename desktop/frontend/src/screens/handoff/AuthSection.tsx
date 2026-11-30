import type { HandoffAuth } from "../../bridge/handoffTypes";
import { FlowSection } from "../../components/flow/FlowSection";
import { TextField } from "../../components/form/TextField";
import { Disclosure } from "../../components/ui/collapsible";
import { RadioCard, RadioGroup } from "../../components/ui/radio-group";
import { useTokenSetup } from "../../hooks/queries";
import type { HandoffState } from "./useHandoffForm";

interface Props {
  n: number;
  s: HandoffState;
  tool: string;
  account: string;
}

/** Lo que decidió «Automático» con la revisión del servidor. */
function autoText(s: HandoffState): string {
  const plan = s.plan.data?.ready ? s.plan.data : undefined;
  if (!plan) return "Si la cuenta del servidor ya tiene sesión, no va nada; si no, tu llave de acceso, si la tienes guardada aquí.";
  return plan.auth === "token" ? "Irá tu llave de acceso: la cuenta del servidor no tiene sesión."
    : "No va nada: la cuenta del servidor ya tiene sesión (o no hay llave guardada aquí).";
}

/**
 * Apartado 5: con qué cuenta trabaja el agente allí. Solo viaja la llave de acceso (dura un año y no deja a nadie
 * fuera): «Copiar mi sesión» no se ofrece, porque dejaría tu sesión entera en el servidor. Al volver, se borra.
 */
export function AuthSection({ n, s, tool, account }: Props) {
  const token = useTokenSetup(tool, account, Boolean(tool));
  const hasToken = token.data?.hasToken ?? true;
  return (
    <FlowSection n={n} title="Tu cuenta allí" status={s.project ? "done" : "pending"}
      description="El agente usa una cuenta del usuario con el que entra copysse en el servidor. Si no tiene sesión, puede llevar tu llave de acceso.">
      <RadioGroup aria-label="Tu cuenta allí" value={s.form.auth} onValueChange={(auth) => s.patch({ auth: auth as HandoffAuth })}>
        <RadioCard value="auto" title="Automático" recommended>{autoText(s)}</RadioCard>
        <RadioCard value="token" title="Llevar mi llave de acceso" disabled={!hasToken}>
          {hasToken ? "La recibe el agente al arrancar y se borra del disco, pero lo que ejecute allí (pruebas, dependencias) puede leerla hasta que traigas el trabajo de vuelta. Te lo preguntaremos como acción con riesgo."
            : "Esta cuenta no tiene llave guardada aquí: créala en Llevar mi cuenta → Llave de acceso."}
        </RadioCard>
        <RadioCard value="none" title="Iniciaré sesión yo allí">
          No viaja nada. Al ver el agente (con el comando que te daremos), inicia sesión en el servidor.
        </RadioCard>
      </RadioGroup>
      <Disclosure label="Opciones avanzadas">
        <TextField label="Cuenta en el servidor (opcional)" value={s.form.remoteAccount} onChange={(remoteAccount) => s.patch({ remoteAccount })}
          placeholder="La principal" hint="Una cuenta de copysse del usuario del servidor, si usas varias allí." />
      </Disclosure>
    </FlowSection>
  );
}
