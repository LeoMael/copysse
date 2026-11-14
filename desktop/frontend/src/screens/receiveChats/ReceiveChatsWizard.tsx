import { useState } from "react";
import { useBridge } from "../../bridge/context";
import { FileDrop } from "../../components/FileDrop";
import { OpDialog } from "../../components/op/OpDialog";
import { Wizard } from "../../components/wizard/Wizard";
import { useSteps } from "../../components/wizard/useSteps";
import { useLoad } from "../../hooks/useLoad";
import { useOperation } from "../../hooks/useOperation";
import { FileKindCheck, useFileKind } from "../importFile/fileKind";
import type { WizardProps } from "../types";
import { BundleSummaryView } from "./BundleSummaryView";
import { EMPTY_IMPORT, type ImportForm } from "./importForm";
import { ReceiveChatsDone } from "./ReceiveChatsDone";
import { StepOptions } from "./StepOptions";
import { StepProject } from "./StepProject";

const IDS = ["file", "summary", "project", "options", "confirm", "done"] as const;
const TITLES = ["Archivo", "Resumen", "Proyecto", "Opciones", "Confirmar", "Listo"];

/** Asistente D: traer conversaciones a este equipo. */
export function ReceiveChatsWizard({ tool: toolHint, path: initialPath, onNavigate }: WizardProps) {
  const bridge = useBridge();
  // Con un archivo ya reconocido (desde "Importar archivo"), se empieza en el resumen.
  const [form, setForm] = useState<ImportForm>(() => ({ ...EMPTY_IMPORT, path: initialPath ?? "" }));
  const patch = (p: Partial<ImportForm>) => setForm((f) => ({ ...f, ...p }));
  const bundle = useLoad(() => (form.path ? bridge.InspectBundle(form.path) : Promise.resolve(null)), `inspect:${form.path}`);
  const summary = bundle.loading ? undefined : (bundle.data ?? undefined);
  const op = useOperation();
  const steps = useSteps(IDS, initialPath ? "summary" : "file");
  const fileKind = useFileKind(form.path);
  const id = op.state.phase === "done" ? "done" : steps.id;
  const destCwd = form.otherFolder ? form.destCwd : "";
  const { path, tool, account, force, noRewrite, dryRun } = form;
  const start = () => op.run((b) => b.StartImport({ path, tool, account, destCwd, force, noRewrite, dryRun,
    withMemory: form.withMemory && !!summary?.hasMemory, withCheckpoints: form.withCheckpoints && !!summary?.hasCheckpoints }));
  const canNext = id === "file" ? !!path && fileKind.kind === "conversations" : id === "summary" ? !!summary : id === "project" ? !form.otherFolder || !!form.destCwd : true;

  return (
    <Wizard title="Traer conversaciones a este equipo" steps={TITLES} current={IDS.indexOf(id)}
      onBack={id !== "file" && id !== "done" ? steps.back : undefined}
      onNext={id === "confirm" || id === "done" ? undefined : steps.next} nextDisabled={!canNext}>
      {id === "file" && (
        <div className="stack">
          <FileDrop path={path} onPath={(p) => patch({ path: p })} ext=".copysse" pickTitle="Abrir conversaciones" />
          <FileKindCheck path={path} expected="conversations" check={fileKind} tool={toolHint} onNavigate={onNavigate} />
        </div>
      )}
      {id === "summary" && <BundleSummaryView bundle={bundle} />}
      {id === "project" && <StepProject form={form} patch={patch} />}
      {id === "options" && <StepOptions form={form} patch={patch} bundle={summary} />}
      {id === "confirm" && (
        <div className="stack">
          <p className="lead">
            Se traerán {summary?.sessions.length ?? 0} conversación(es) {destCwd ? <>a <strong className="mono">{destCwd}</strong></> : "a la misma carpeta que en el otro equipo"}.
            {dryRun && " Es una simulación: no se escribirá nada."}
          </p>
          <p className="muted">Después verás el plan completo y tendrás que confirmarlo.</p>
          <div className="actions actions-start">
            <button type="button" className="btn btn-primary" onClick={() => void start()} disabled={op.state.phase !== "idle"}>
              {dryRun ? "Simular" : "Traer conversaciones"}
            </button>
          </div>
        </div>
      )}
      {id === "done" && <ReceiveChatsDone state={op.state} dryRun={dryRun} onHome={() => onNavigate({ screen: "home" })} />}
      <OpDialog title="Traer conversaciones" op={op} inlineDone />
    </Wizard>
  );
}
