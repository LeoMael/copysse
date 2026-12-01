import type { HandoffMemory } from "../../bridge/handoffTypes";
import type { OpQuestion } from "../../hooks/opState";
import { countText } from "../../lib/format";
import { DeliveryDetails } from "./DeliveryDetails";
import { CodeDetails, SecretsDetails } from "./ExtDetails";
import { RemoveDetails } from "./RemoveDetails";
import { StopDetails } from "./StopDetails";
import { TrashDetails } from "./TrashDetails";
import { UnverifiedDelivery } from "./UnverifiedDelivery";

/**
 * «memory» (traer de vuelta un trabajo): cuántas líneas nuevas trae la memoria del proyecto (se cuentan, no se enseñan:
 * podrían traer instrucciones) y qué archivos son nuevos.
 */
function MemoryDetails({ memory: m }: { memory: HandoffMemory }) {
  return (
    <div aria-label="Lo nuevo de la memoria" role="group" className="flex flex-col gap-1.5 text-[0.8125rem]">
      <p>
        {m.lines > 0 ? countText(m.lines, "línea nueva", "líneas nuevas") : "Ninguna línea nueva"} en la memoria
        {m.files.length > 0 ? ` y ${countText(m.files.length, "archivo nuevo", "archivos nuevos")}:` : "."}
      </p>
      {m.files.length > 0 && <ul className="flex flex-col gap-0.5 pl-4">{m.files.map((f) => <li key={f} className="list-disc"><code className="text-[0.78125rem]">{f}</code></li>)}</ul>}
      <p className="text-muted-foreground">Carpeta de la memoria aquí: <code className="text-[0.78125rem]">{m.dir}</code>. Si dices que no, se trae todo lo demás sin ella.</p>
    </div>
  );
}

/** Lo que acompaña a algunas preguntas, según su `kind`. */
export function ConfirmDetails({ question: { kind, memory, remove, trash, code, secrets, stop, delivery } }: { question: OpQuestion }) {
  switch (kind) {
    case "memory":
      return memory ? <MemoryDetails memory={memory} /> : null;
    case "server_chat_rm":
    case "server_ext_rm":
      return remove ? <RemoveDetails info={remove} /> : null;
    case "trash_empty":
      return trash ? <TrashDetails trash={trash} /> : null;
    case "runs_code":
      return code?.length ? <CodeDetails code={code} /> : null;
    case "ext_plugin":
      return code?.length ? <CodeDetails code={code} plugin /> : null;
    case "with_secrets":
      return secrets?.length ? <SecretsDetails names={secrets} /> : null;
    case "server_stop":
    case "handoff_stop":
      return stop ? <StopDetails stop={stop} /> : null;
    case "no_delivery_passphrase":
    case "keep_no_passphrase":
      return delivery ? <DeliveryDetails delivery={delivery} /> : null;
    case "unverified_delivery":
      return delivery ? <UnverifiedDelivery delivery={delivery} /> : null;
  }
  return null;
}
