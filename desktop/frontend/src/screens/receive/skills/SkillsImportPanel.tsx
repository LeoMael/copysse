import { Download } from "lucide-react";
import { useRef, useState } from "react";
import type { Line } from "../../../bridge/types";
import { Callout } from "../../../components/Callout";
import { SecretsField } from "../../../components/ext/SecretsField";
import { FlowSection } from "../../../components/flow/FlowSection";
import { CheckField } from "../../../components/form/CheckField";
import { LineList } from "../../../components/LineList";
import { OpDialog } from "../../../components/op/OpDialog";
import { ActionBar } from "../../../components/shell/ActionBar";
import { Button } from "../../../components/ui/button";
import { useOperation } from "../../../hooks/useOperation";
import { takeSecret } from "../../../lib/secret";
import { NEXT_SECTIONS } from "../../importFile/fileKind";
import { ImportAside } from "../../importFile/ImportAside";
import { InstallTarget, useInstallTarget } from "./InstallTarget";
import { SkillsInstalled } from "./SkillsInstalled";

interface Props {
  path: string;
  /** Lo que dice DetectFile del archivo. */
  detail: Line[];
  tool?: string;
  account?: string;
  onHome: { label: string; run: () => void };
}

const [REVIEW, WHERE, MORE] = NEXT_SECTIONS.extensions;

/** Apartados 2-4 de traer skills de un archivo: qué es, en qué cuenta y qué más. Antes de escribir se ve el plan, con lo que ejecuta código. */
export function SkillsImportPanel({ path, detail, tool, account, onHome }: Props) {
  const op = useOperation();
  const target = useInstallTarget(tool, account);
  const pass = useRef<HTMLInputElement>(null);
  const [replace, setReplace] = useState(false);
  const [withSecrets, setSecrets] = useState(false);
  const [problem, setProblem] = useState("");
  const install = () => {
    const secret = withSecrets ? takeSecret(pass) : "";
    if (withSecrets && !secret) { setProblem("Falta la frase de paso."); return pass.current?.focus(); }
    setProblem("");
    void op.run((b) => b.StartExtImport({ path, ...target.to, replace, withSecrets }, secret));
  };
  if (op.state.phase === "done") return <SkillsInstalled result={op.state.result} onHome={onHome} />;
  return (
    <>
      <FlowSection n={2} title={REVIEW!} status="done" description="Todavía no se ha instalado nada.">
        <LineList lines={detail} label="Contenido del archivo" />
        <Callout tone="warn" title="Una skill puede ejecutar código en este equipo">
          <p>Al pulsar Instalar verás una a una las que trae y qué ejecutan, y lo confirmarás. Instálalas solo si te fías de quien las hizo.</p>
        </Callout>
      </FlowSection>
      <FlowSection n={3} title={WHERE!} status="done" description="Ya elegido lo habitual."><InstallTarget t={target} /></FlowSection>
      <FlowSection n={4} title={MORE!} status="done">
        <CheckField label="Reemplazar lo que ya hay con otro contenido" checked={replace} onChange={setReplace} hint="Lo de antes se guarda en un respaldo. Sin marcar, no se toca." />
        <SecretsField checked={withSecrets} onChange={setSecrets} hint="Sin marcar, los valores secretos que traiga no se instalan." open={pass} />
        {problem && <p role="alert" className="text-[13px] text-danger">{problem}</p>}
      </FlowSection>
      <ActionBar hint="Antes de instalar verás qué trae y podrás cancelar.">
        <Button variant="primary" disabled={op.state.phase !== "idle"} onClick={install}><Download aria-hidden="true" /> Instalar skills</Button>
      </ActionBar>
      <ImportAside path={path} kind="extensions" extra={[{ label: "Se instala en", value: target.label }]} />
      <OpDialog title="Traer skills" op={op} inlineDone />
    </>
  );
}
