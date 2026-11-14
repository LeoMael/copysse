import type { BundleSummary } from "../../bridge/types";
import { CheckField } from "../../components/fields";
import type { ImportForm } from "./importForm";
import { ImportTarget } from "./ImportTarget";

interface Props {
  form: ImportForm;
  patch: (p: Partial<ImportForm>) => void;
  bundle: BundleSummary | undefined;
}

export function StepOptions({ form, patch, bundle }: Props) {
  const mem = bundle?.hasMemory ?? false;
  const cps = bundle?.hasCheckpoints ?? false;
  return (
    <div className="stack">
      <CheckField label="Aplicar la memoria del proyecto" checked={form.withMemory && mem} disabled={!mem} onChange={(withMemory) => patch({ withMemory })}
        hint={mem ? "Las notas que el asistente guardó para este proyecto en el otro equipo." : "El archivo no trae memoria."} />
      <CheckField label="Aplicar los puntos de restauración (checkpoints)" checked={form.withCheckpoints && cps} disabled={!cps}
        onChange={(withCheckpoints) => patch({ withCheckpoints })}
        hint={cps ? "Para poder deshacer cambios con /rewind." : "El archivo no trae puntos de restauración."} />
      <details className="details">
        <summary>Opciones avanzadas</summary>
        <div className="stack">
          <ImportTarget tool={form.tool} account={form.account} onChange={(tool, account) => patch({ tool, account })} />
          <CheckField label="Reemplazar si ya existe" checked={form.force} onChange={(force) => patch({ force })}
            hint="Sobrescribe una conversación que ya esté en este equipo, aunque esté abierta." />
          <CheckField label="No corregir las rutas" checked={form.noRewrite} onChange={(noRewrite) => patch({ noRewrite })}
            hint="Deja las rutas tal como venían del otro equipo." />
          <CheckField label="Solo simular (no escribe nada)" checked={form.dryRun} onChange={(dryRun) => patch({ dryRun })} />
        </div>
      </details>
    </div>
  );
}
