import type { BundleSummary } from "../../bridge/types";
import { CheckField } from "../../components/form/CheckField";
import { FlowSection } from "../../components/flow/FlowSection";
import { Disclosure } from "../../components/ui/collapsible";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import type { ImportForm } from "./importForm";
import { ImportTarget } from "./ImportTarget";

interface Props {
  n: number;
  form: ImportForm;
  patch: (p: Partial<ImportForm>) => void;
  s: BundleSummary;
  target: AccountChoice;
}

/** Qué más se aplica (memoria y puntos de restauración, si el archivo los trae) y, plegadas, las opciones avanzadas. */
export function ExtrasSection({ n, form, patch, s, target }: Props) {
  return (
    <FlowSection n={n} title="Qué más traer" status="done" description="Lo que traiga el archivo ya está marcado.">
      <div className="grid gap-4 sm:grid-cols-2">
        <CheckField label="Aplicar la memoria del proyecto" checked={(form.withMemory ?? true) && s.hasMemory} disabled={!s.hasMemory}
          onChange={(withMemory) => patch({ withMemory })} hint={s.hasMemory ? "Las notas que el asistente guardó para este proyecto." : "El archivo no trae memoria."} />
        <CheckField label="Aplicar los puntos de restauración (checkpoints)" checked={(form.withCheckpoints ?? true) && s.hasCheckpoints} disabled={!s.hasCheckpoints}
          onChange={(withCheckpoints) => patch({ withCheckpoints })} hint={s.hasCheckpoints ? "Para poder deshacer cambios con /rewind." : "El archivo no trae puntos de restauración."} />
      </div>
      <Disclosure label="Opciones avanzadas">
        <div className="flex flex-col gap-3 rounded-lg border border-border bg-surface-muted/40 p-4">
          <ImportTarget override={form.override} onOverride={(override) => patch({ override })} choice={target} />
          <CheckField label="Reemplazar si ya existe" checked={form.force} onChange={(force) => patch({ force })} hint="Sobrescribe una conversación que ya esté en este equipo, aunque esté abierta." />
          <CheckField label="No corregir las rutas" checked={form.noRewrite} onChange={(noRewrite) => patch({ noRewrite })} hint="Deja las rutas tal como venían del otro equipo." />
          <CheckField label="Solo simular (no escribe nada)" checked={form.dryRun} onChange={(dryRun) => patch({ dryRun })} hint="Para ver lo que haría, sin cambiar nada." />
        </div>
      </Disclosure>
    </FlowSection>
  );
}
