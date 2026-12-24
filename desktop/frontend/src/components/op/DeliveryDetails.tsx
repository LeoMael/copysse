import type { DeliveryInfo } from "../../bridge/sessionTypes";
import { accountLabel, namedOnly } from "../../lib/accounts";
import { formatDate } from "../../lib/format";
import { toolName } from "../../lib/tools";
import { Callout } from "../Callout";

/** Subir una cuenta sin frase de entrega (no_delivery_passphrase y keep_no_passphrase): lo que se pierde y lo que sigue igual. */
export function DeliveryDetails({ delivery: d }: { delivery: DeliveryInfo }) {
  return (
    <div role="group" aria-label="Sin frase de entrega" className="flex flex-col gap-3 text-[0.8125rem]">
      <Callout tone="danger" title="Lo que se pierde">
        <p>
          Quien entre en uno de tus equipos conectados, o robe la llave de tu workspace, y llegue a {d.server} puede usar
          {" "}{toolName(d.tool)} ({accountLabel(namedOnly(d.account), d.from)}){d.keep ? " las veces que quiera" : ""}.
        </p>
      </Callout>
      <p>
        Lo que sigue igual: el servidor solo no puede abrirla, caduca el {formatDate(d.expiresAt)}
        {d.keep ? "" : " y sirve una sola vez"}. Si dudas, responde «No» y vuelve a encender la frase.
      </p>
    </div>
  );
}
