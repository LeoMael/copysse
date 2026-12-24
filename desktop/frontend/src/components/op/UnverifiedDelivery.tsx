import type { DeliveryInfo } from "../../bridge/sessionTypes";
import { accountNameText } from "../../lib/accounts";
import { formatDate, formatRelative } from "../../lib/format";
import { memberText } from "../../lib/stored";
import { toolName } from "../../lib/tools";
import { Callout } from "../Callout";
import { Facts } from "../chat/Facts";

/** Instalar una entrega sin frase (unverified_delivery): quién dice que la dejó y por qué no basta. */
export function UnverifiedDelivery({ delivery: d }: { delivery: DeliveryInfo }) {
  return (
    <div role="group" aria-label="Entrega sin comprobar" className="flex flex-col gap-3 text-[0.8125rem]">
      <Facts label="Lo que dice la entrega" items={[["Cuenta", `${toolName(d.tool)} · ${accountNameText(d.account)}`], ["Dice que la dejó", memberText(d.from)],
        ["Dice que se subió", `${formatRelative(d.createdAt)} (${formatDate(d.createdAt)})`], ["Entrega", d.id]]} />
      <Callout tone="danger" title="No se puede comprobar">
        <p>Sin frase de entrega, cualquiera que tenga la llave de tu workspace pudo dejarla, con tu nombre y con OTRA cuenta. Si la instalas, lo que hagas aquí quedaría en la suya.</p>
      </Callout>
      <p>Instálala solo si acabas de dejarla tú así. Si esperabas que pidiera una frase, responde «No».</p>
    </div>
  );
}
