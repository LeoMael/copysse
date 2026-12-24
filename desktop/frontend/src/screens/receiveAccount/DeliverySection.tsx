import type { ReactNode } from "react";
import { Callout } from "../../components/Callout";
import { ErrorNote } from "../../components/ErrorNote";
import { FlowSection } from "../../components/flow/FlowSection";
import { RadioCard, RadioGroup } from "../../components/ui/radio-group";
import { Skeleton } from "../../components/ui/skeleton";
import { useTools } from "../../hooks/queries";
import { accountNameText } from "../../lib/accounts";
import { formatRelative } from "../../lib/format";
import { toolNameIn } from "../../lib/tools";
import { METHOD_NAME } from "../sendAccount/sendForm";
import type { ServerReceiveState } from "./useServerReceive";

/** Apartado 1 desde el servidor: de qué workspace, las entregas pendientes (la más reciente, ya elegida) o qué hacer si no hay. */
export function DeliverySection({ n, s, serverName, picker }: { n: number; s: ServerReceiveState; serverName: string; picker: ReactNode }) {
  const tools = useTools().data;
  const { deliveries, pendingList, delivery, gone } = s;
  return (
    <FlowSection n={n} title="La entrega" status={delivery ? "done" : "active"} description={`La sesión que dejaste en ${serverName} desde otro equipo.`}>
      {picker}
      <ErrorNote message={deliveries.error} todo="comprueba en Servidor → Estado que el servidor responde y vuelve a intentarlo." />
      {deliveries.loading && <div role="status" aria-label="Mirando el servidor…"><Skeleton className="h-20" /></div>}
      {deliveries.data && pendingList.length === 0 && (
        <Callout tone="info" title={`No hay ninguna entrega pendiente en ${serverName}.`}>
          <p className="text-[0.8125rem]">En el otro equipo: <strong>Llevar</strong> → <strong>Cuenta</strong> → <strong>Mi servidor</strong>. Las entregas caducan y sirven una sola vez.</p>
        </Callout>
      )}
      {gone && <Callout tone="warn">La entrega que elegiste ya no está pendiente: se usó, caducó o se quitó. {pendingList.length > 0 ? "Elige otra solo si la dejaste tú." : "Déjala otra vez."}</Callout>}
      {!gone && !delivery && pendingList.length > 0 && <Callout tone="warn">La más reciente va sin frase, así que no se elige sola. Elige la que dejaste tú.</Callout>}
      {pendingList.length > 0 && (
        <RadioGroup aria-label="Qué entrega instalar" value={delivery?.id ?? ""} onValueChange={s.pick}>
          {pendingList.map((d, i) => (
            <RadioCard key={d.id} value={d.id} recommended={i === 0 && !d.noPassphrase} title={`${toolNameIn(tools, d.tool)} · ${accountNameText(d.account)}`}>
              Dejada desde {d.from} {formatRelative(d.createdAt)} · {METHOD_NAME[d.mode]} · caduca {formatRelative(d.expiresAt)}{d.noPassphrase ? " · sin frase" : ""}.
            </RadioCard>
          ))}
        </RadioGroup>
      )}
    </FlowSection>
  );
}
