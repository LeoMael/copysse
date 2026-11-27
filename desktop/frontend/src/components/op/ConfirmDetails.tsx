import type { OpQuestion } from "../../hooks/opState";
import { countText } from "../../lib/format";

/**
 * Lo que acompaña a algunas preguntas, según su `kind`. Con «memory» (traer de vuelta un trabajo): cuántas líneas nuevas
 * trae la memoria del proyecto (se cuentan, no se enseñan: podrían traer instrucciones) y qué archivos son nuevos.
 */
export function ConfirmDetails({ question }: { question: OpQuestion }) {
  const m = question.kind === "memory" ? question.memory : undefined;
  if (!m) return null;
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
