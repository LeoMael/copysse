import type { HandoffMemory } from "../../bridge/handoffTypes";
import type { OpQuestion } from "../../hooks/opState";
import { countText } from "../../lib/format";
import { RemoveDetails } from "./RemoveDetails";

/**
 * «memory» (traer de vuelta un trabajo): cuántas líneas nuevas trae la memoria del proyecto (se cuentan, no se enseñan:
 * podrían traer instrucciones) y qué archivos son nuevos.
 */
function MemoryDetails({ memory: m }: { memory: HandoffMemory }) {
  return (
    <div aria-label="Lo nuevo de la memoria" role="group" className="flex flex-col gap-1.5 text-[13px]">
      <p>
        {m.lines > 0 ? countText(m.lines, "línea nueva", "líneas nuevas") : "Ninguna línea nueva"} en la memoria
        {m.files.length > 0 ? ` y ${countText(m.files.length, "archivo nuevo", "archivos nuevos")}:` : "."}
      </p>
      {m.files.length > 0 && <ul className="flex flex-col gap-0.5 pl-4">{m.files.map((f) => <li key={f} className="list-disc"><code className="text-[12.5px]">{f}</code></li>)}</ul>}
      <p className="text-muted-foreground">Carpeta de la memoria aquí: <code className="text-[12.5px]">{m.dir}</code>. Si dices que no, se trae todo lo demás sin ella.</p>
    </div>
  );
}

/** Lo que acompaña a algunas preguntas, según su `kind`. */
export function ConfirmDetails({ question: { kind, memory, remove } }: { question: OpQuestion }) {
  if (kind === "memory" && memory) return <MemoryDetails memory={memory} />;
  if (kind === "server_chat_rm" && remove) return <RemoveDetails info={remove} />;
  return null;
}
