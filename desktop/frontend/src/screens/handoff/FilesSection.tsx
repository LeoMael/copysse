import { FilePlus2, X } from "lucide-react";
import { useBridge } from "../../bridge/context";
import { errorMessage } from "../../bridge/errors";
import { FlowSection } from "../../components/flow/FlowSection";
import { useToasts } from "../../components/toasts/ToastProvider";
import { Button } from "../../components/ui/button";
import { Disclosure } from "../../components/ui/collapsible";
import { ignoredText, inside, relativeTo } from "./handoffFields";
import type { HandoffState } from "./useHandoffForm";

/**
 * Apartado 6: los archivos que no se llevan porque están ignorados o suelen tener secretos (.env…): cuántos y, plegada,
 * la lista (HandoffPlan.ignored). Si el agente los necesita, se añaden uno a uno; quedan en el servidor (0600) hasta que
 * vuelvas y se confirman aparte, como peligro.
 */
export function FilesSection({ n, s }: { n: number; s: HandoffState }) {
  const bridge = useBridge();
  const toast = useToasts();
  const root = s.plan.data?.root || s.project;
  const chosen = s.form.files.map((f) => relativeTo(root, f));
  const left = (s.plan.data?.ignored ?? []).filter((f) => !chosen.includes(f));
  const add = (path: string) => {
    if (!inside(root, path) || path === root) { toast("error", `Elige un archivo de dentro del proyecto (${root}).`); return; }
    if (!s.form.files.includes(path)) s.patch({ files: [...s.form.files, path] });
  };
  const pick = () => bridge.PickFile("Archivo que se lleva también", "*").then((p) => p && add(p), (e: unknown) => toast("error", errorMessage(e)));
  return (
    <FlowSection n={n} title="Archivos extra" status={s.project ? "done" : "pending"}
      description="Los archivos ignorados que suelen tener secretos (.env, claves…) no viajan. Añade solo los que el agente necesite.">
      {left.length > 0 && (
        <div role="group" aria-label="Lo que no se lleva" className="flex flex-col gap-1">
          <p className="text-[0.8125rem] font-medium">{ignoredText(left.length)}</p>
          <Disclosure label="Ver cuáles">
            <ul className="flex flex-wrap gap-2">
              {left.map((f) => (
                <li key={f}><Button size="sm" onClick={() => add(`${root}/${f}`)} aria-label={`Añadir ${f}`}><FilePlus2 aria-hidden="true" /> {f}</Button></li>
              ))}
            </ul>
          </Disclosure>
        </div>
      )}
      {chosen.length > 0 && (
        <div className="flex flex-col gap-2">
          <p className="text-[0.8125rem] font-medium text-danger">Se llevan también (antes lo confirmarás aparte):</p>
          <ul className="flex flex-wrap gap-2">
            {s.form.files.map((f, i) => (
              <li key={f}><Button size="sm" variant="ghost" onClick={() => s.patch({ files: s.form.files.filter((x) => x !== f) })}
                aria-label={`Quitar ${chosen[i]}`}>{chosen[i]} <X aria-hidden="true" /></Button></li>
            ))}
          </ul>
        </div>
      )}
      <div><Button size="sm" onClick={pick}>Elegir otro archivo…</Button></div>
    </FlowSection>
  );
}
