import { ArrowUpFromLine, FileArchive } from "lucide-react";
import { WizardAside } from "../../components/flow/WizardAside";
import { OpDialog } from "../../components/op/OpDialog";
import { ActionBar } from "../../components/shell/ActionBar";
import { Button } from "../../components/ui/button";
import type { Via, What } from "../types";
import { groupSteps } from "./groupSteps";
import type { PartInfo } from "./sendPart";
import type { SendQueue } from "./useSendQueue";
import { whatLabel } from "./whatItems";

interface Props {
  whats: What[];
  infos: Partial<Record<What, PartInfo>>;
  via: Via;
  server: string;
  queue: SendQueue;
}

/** Lo que le falta a la primera que no está lista, con su nombre ("" = todas listas). */
function missingOf(whats: What[], infos: Props["infos"]): string {
  for (const w of whats) {
    const missing = infos[w] ? infos[w].missing : "aún no se puede llevar.";
    if (missing) return `${whatLabel(w)}: ${missing.charAt(0).toLowerCase()}${missing.slice(1)}`;
  }
  return "";
}

/** Con varias cosas marcadas: un botón para todas, el resumen lateral y el diálogo de la que está en marcha. */
export function GroupActions({ whats, infos, via, server, queue }: Props) {
  const missing = missingOf(whats, infos);
  const { current } = queue;
  const hasNext = current !== null && current.n < current.total;
  return (
    <>
      <ActionBar hint={missing || "Se hace una cosa tras otra y cada una la confirmas."}>
        <Button variant="primary" disabled={missing !== "" || current !== null} onClick={() => queue.start(whats)}>
          {via === "server" ? <><ArrowUpFromLine aria-hidden="true" /> Subir todo a {server}</> : <><FileArchive aria-hidden="true" /> Crear {whats.length} archivos</>}
        </Button>
      </ActionBar>
      <WizardAside nextTitle="En el otro equipo" next={groupSteps(whats, via)} items={[
        ...whats.map((w) => ({ label: whatLabel(w), value: infos[w]?.summary ?? null })),
        { label: "A dónde", value: via === "server" ? server : "Un archivo por cada cosa" },
      ]} />
      {current && <OpDialog title={`Llevar ${whatLabel(current.what).toLowerCase()} (${current.n} de ${current.total})`} op={queue.op} inlineDone onClosed={queue.closed}
        errorHint={hasNext ? <p>Al cerrar se sigue con lo demás; al final verás qué se llevó y qué no.</p> : undefined} />}
    </>
  );
}
