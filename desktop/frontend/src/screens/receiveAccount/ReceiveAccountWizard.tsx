import { useState } from "react";
import { ErrorNote } from "../../components/ErrorNote";
import { FileDrop } from "../../components/FileDrop";
import { OpDialog } from "../../components/op/OpDialog";
import { Wizard } from "../../components/wizard/Wizard";
import { useSteps } from "../../components/wizard/useSteps";
import { useOperation } from "../../hooks/useOperation";
import { useToolAccount } from "../../hooks/useToolAccount";
import { FileKindCheck, useFileKind } from "../importFile/fileKind";
import type { WizardProps } from "../types";
import { ReceiveAccountDone } from "./ReceiveAccountDone";
import { StepUnlock } from "./StepUnlock";

const IDS = ["file", "unlock", "confirm", "done"] as const;
const TITLES = ["Archivo", "Frase de paso", "Confirmar", "Listo"];

/** Asistente B: traer mi cuenta a este equipo. */
export function ReceiveAccountWizard({ tool, path: initialPath, onNavigate }: WizardProps) {
  const ta = useToolAccount("auth", { tool, prefer: "main" });
  const op = useOperation();
  // Con un archivo ya reconocido (desde "Importar archivo"), se empieza en la frase de paso.
  const [path, setPath] = useState(initialPath ?? "");
  const [override, setOverride] = useState(false);
  const steps = useSteps(IDS, initialPath ? "unlock" : "file");
  const fileKind = useFileKind(path);
  const phase = op.state.phase;
  const id = phase === "done" ? "done" : phase === "starting" || phase === "running" ? "confirm" : steps.id;
  const toolId = ta.tool?.id ?? "";

  return (
    <Wizard title="Traer mi cuenta a este equipo" steps={TITLES} current={IDS.indexOf(id)}
      onBack={id === "unlock" ? steps.back : undefined}
      onNext={id === "file" ? () => steps.go("unlock") : undefined} nextDisabled={!path || fileKind.kind !== "account"}>
      <ErrorNote message={ta.toolsError} />
      {id === "file" && (
        <div className="stack">
          <p className="muted">Es el archivo que creaste en el otro equipo con «Llevar mi cuenta».</p>
          <FileDrop path={path} onPath={setPath} ext=".copysse-auth" pickTitle="Abrir archivo de cuenta" />
          <FileKindCheck path={path} expected="account" check={fileKind} tool={toolId || tool} onNavigate={onNavigate} />
        </div>
      )}
      {id === "unlock" && <StepUnlock path={path} ta={ta} op={op} override={override} onOverride={setOverride} />}
      {id === "confirm" && <p className="muted" role="status">Revisa el resumen y confirma en la ventana.</p>}
      {id === "done" && (
        <ReceiveAccountDone dest={override && toolId ? { tool: toolId, toolName: ta.tool?.name ?? toolId, account: ta.account } : null}
          result={op.state.result} onHome={() => onNavigate({ screen: "home" })} />
      )}
      <OpDialog title="Traer mi cuenta" op={op} inlineDone />
    </Wizard>
  );
}
