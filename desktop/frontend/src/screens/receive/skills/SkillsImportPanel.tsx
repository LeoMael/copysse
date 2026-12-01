import { Download } from "lucide-react";
import { useRef, useState } from "react";
import type { Line } from "../../../bridge/types";
import { Callout } from "../../../components/Callout";
import { ErrorNote } from "../../../components/ErrorNote";
import { PluginField } from "../../../components/ext/PluginField";
import { SecretsField } from "../../../components/ext/SecretsField";
import { FlowStack } from "../../../components/flow/FlowGrid";
import { FlowSection } from "../../../components/flow/FlowSection";
import { CheckField } from "../../../components/form/CheckField";
import { LineList } from "../../../components/LineList";
import { OpDialog } from "../../../components/op/OpDialog";
import { ActionBar } from "../../../components/shell/ActionBar";
import { Button } from "../../../components/ui/button";
import { Skeleton } from "../../../components/ui/skeleton";
import { useExtBundle } from "../../../hooks/extQueries";
import { useOperation } from "../../../hooks/useOperation";
import { takeSecret } from "../../../lib/secret";
import { NEXT_SECTIONS } from "../../importFile/fileKind";
import { ImportAside } from "../../importFile/ImportAside";
import { BundleExts } from "./BundleExts";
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

/** Apartados 2-4 de traer skills de un archivo: qué es, en qué cuenta y qué más. Se ve lo que trae y lo que ejecuta antes de instalar. */
export function SkillsImportPanel({ path, detail, tool, account, onHome }: Props) {
  const op = useOperation();
  const target = useInstallTarget(tool, account);
  const pass = useRef<HTMLInputElement>(null);
  const [replace, setReplace] = useState(false);
  const [withSecrets, setSecrets] = useState(false);
  const [allowPlugin, setPlugin] = useState(false);
  const bundle = useExtBundle(path);
  const [problem, setProblem] = useState("");
  const install = () => {
    const secret = withSecrets ? takeSecret(pass) : "";
    if (withSecrets && !secret) { setProblem("Falta la frase de paso."); return pass.current?.focus(); }
    setProblem("");
    void op.run((b) => b.StartExtImport({ path, ...target.to, replace, withSecrets, allowPlugin }, secret));
  };
  if (op.state.phase === "done") return <SkillsInstalled result={op.state.result} onHome={onHome} />;
  return (
    <>
      <FlowSection n={2} title={REVIEW!} status="done" description="Todavía no se ha instalado nada.">
        <LineList lines={detail} label="Contenido del archivo" />
        <ErrorNote message={bundle.error} todo="pide otro archivo a quien te lo pasó: este no se puede leer." />
        {bundle.loading && <div role="status" aria-label="Leyendo el archivo…"><Skeleton className="h-32" /></div>}
        {bundle.data && <BundleExts bundle={bundle.data} />}
        <Callout tone="warn" title="Una skill puede ejecutar código en este equipo">
          <p>Mira lo que trae y qué ejecuta. Al pulsar Instalar lo confirmarás otra vez. Instálalas solo si te fías de quien las hizo.</p>
        </Callout>
      </FlowSection>
      <FlowStack>
        <FlowSection n={3} title={WHERE!} status="done" description="Ya elegido lo habitual."><InstallTarget t={target} /></FlowSection>
        <FlowSection n={4} title={MORE!} status="done">
          <CheckField label="Reemplazar lo que ya hay con otro contenido" checked={replace} onChange={setReplace} hint="Lo de antes se guarda en un respaldo. Sin marcar, no se toca." />
          <PluginField exts={bundle.data?.items ?? []} checked={allowPlugin} onChange={setPlugin} />
          <SecretsField checked={withSecrets} onChange={setSecrets} hint="Sin marcar, los valores secretos que traiga no se instalan." open={pass} />
          {problem && <p role="alert" className="text-[0.8125rem] text-danger">{problem}</p>}
        </FlowSection>
      </FlowStack>
      <ActionBar hint="Antes de instalar verás qué trae y podrás cancelar.">
        <Button variant="primary" disabled={!bundle.data || op.state.phase !== "idle"} onClick={install}><Download aria-hidden="true" /> Instalar skills</Button>
      </ActionBar>
      <ImportAside path={path} kind="extensions" extra={[{ label: "Se instala en", value: target.label }]} />
      <OpDialog title="Traer skills" op={op} inlineDone />
    </>
  );
}
