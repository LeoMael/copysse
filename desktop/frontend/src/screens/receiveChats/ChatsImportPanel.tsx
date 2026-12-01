import { useState } from "react";
import { ErrorNote } from "../../components/ErrorNote";
import { FlowStack } from "../../components/flow/FlowGrid";
import { FlowSection } from "../../components/flow/FlowSection";
import { OpDialog } from "../../components/op/OpDialog";
import { Skeleton } from "../../components/ui/skeleton";
import { useBundle, useTools } from "../../hooks/queries";
import { useAccountChoice } from "../../hooks/useAccountChoice";
import { useOperation } from "../../hooks/useOperation";
import { toolNameIn } from "../../lib/tools";
import { NEXT_SECTIONS } from "../importFile/fileKind";
import { ImportAside } from "../importFile/ImportAside";
import { BundleContents, BundleSummaryView } from "./BundleSummaryView";
import { ChatsImportActions } from "./ChatsImportActions";
import { ExtrasSection } from "./ExtrasSection";
import { destOf, EMPTY_IMPORT, type ImportForm } from "./importForm";
import { ProjectSection } from "./ProjectSection";
import { ReceiveChatsDone } from "./ReceiveChatsDone";

const [REVIEW_TITLE] = NEXT_SECTIONS.conversations;

/** Apartados 2–4 de traer conversaciones de un archivo: el resumen del paquete, dónde está el proyecto y qué más traer; un botón. */
export function ChatsImportPanel({ path, onHome }: { path: string; onHome: { label: string; run: () => void } }) {
  const bundle = useBundle(path, true);
  const [form, setForm] = useState<ImportForm>(EMPTY_IMPORT);
  const patch = (p: Partial<ImportForm>) => setForm((f) => ({ ...f, ...p }));
  const op = useOperation();
  const target = useAccountChoice("import");
  const tools = useTools().data;
  const s = bundle.data;
  if (op.state.phase === "done") return <ReceiveChatsDone state={op.state} dryRun={form.dryRun} onHome={onHome} onReal={() => { patch({ dryRun: false }); op.reset(); }} />;
  if (!s) {
    return (
      <FlowSection n={2} wide title={REVIEW_TITLE!} status="active">
        {bundle.error ? <ErrorNote message={bundle.error} todo="pide que te vuelvan a enviar el archivo o elige otro." />
          : <div role="status" aria-label="Revisando el archivo…"><Skeleton className="h-40" /></div>}
      </FlowSection>
    );
  }
  const dest = form.override && target.value ? target.value : { tool: "", account: "" };
  const start = () => void op.run((b) => b.StartImport({ path, ...dest, destCwd: destOf(form), force: form.force, noRewrite: form.noRewrite, dryRun: form.dryRun,
    withMemory: (form.withMemory ?? true) && s.hasMemory, withCheckpoints: (form.withCheckpoints ?? true) && s.hasCheckpoints }));
  return (
    <>
      <FlowSection n={2} title={REVIEW_TITLE!} status="done" description="Lo que trae el archivo, antes de traer nada."><BundleSummaryView summary={s} /></FlowSection>
      <FlowStack>
        <ProjectSection n={3} form={form} patch={patch} toolName={toolNameIn(tools, s.tool)} />
        <ExtrasSection n={4} form={form} patch={patch} s={s} target={target} />
      </FlowStack>
      <ChatsImportActions form={form} count={s.sessions.length} disabled={op.state.phase !== "idle"} onStart={start} />
      <ImportAside path={path} kind="conversations" contents={<BundleContents summary={s} />} />
      <OpDialog title="Traer conversaciones" op={op} inlineDone />
    </>
  );
}
