import { useState } from "react";
import { useBridge } from "../../bridge/context";
import { ErrorNote } from "../../components/ErrorNote";
import { OpDialog } from "../../components/op/OpDialog";
import { PathField } from "../../components/PathField";
import { Wizard } from "../../components/wizard/Wizard";
import { useSteps } from "../../components/wizard/useSteps";
import { useLoad } from "../../hooks/useLoad";
import { useOperation } from "../../hooks/useOperation";
import { useSelection } from "../../hooks/useSelection";
import { useToolAccount } from "../../hooks/useToolAccount";
import { baseName } from "../../lib/format";
import type { WizardProps } from "../types";
import { EMPTY_CHATS, type ChatsForm } from "./chatsForm";
import { SendChatsDone } from "./SendChatsDone";
import { StepInclude } from "./StepInclude";
import { StepPick } from "./StepPick";
import { StepSource } from "./StepSource";

const IDS = ["source", "pick", "include", "save", "done"] as const;
const TITLES = ["Origen", "Conversaciones", "Qué incluir", "Dónde guardar", "Listo"];

/** Asistente C: llevar conversaciones a otro equipo. */
export function SendChatsWizard({ tool, account, onNavigate }: WizardProps) {
  const bridge = useBridge();
  const ta = useToolAccount("export", { tool, account });
  const [form, setForm] = useState<ChatsForm>(EMPTY_CHATS);
  const patch = (p: Partial<ChatsForm>) => setForm((f) => ({ ...f, ...p }));
  const toolId = ta.tool?.id ?? "";
  const project = form.all ? "" : form.project;
  const scope = JSON.stringify([toolId, ta.account, project, form.all]);
  const list = useLoad(() => (toolId ? bridge.Sessions(toolId, ta.account, project, form.all) : Promise.resolve(undefined)), scope);
  const selection = useSelection(scope);
  const defOut = useLoad(() => (toolId ? bridge.DefaultExportPath(toolId, ta.account, project) : Promise.resolve("")), `out:${scope}`);
  const out = form.out ?? defOut.data ?? "";
  const op = useOperation();
  const steps = useSteps(IDS, "source");
  const id = op.state.phase === "done" ? "done" : steps.id;
  const start = () => op.run((b) => b.StartExport({ tool: toolId, account: ta.account, ids: selection.ids, project,
    withMemory: form.withMemory, withCheckpoints: form.withCheckpoints, out }));
  const canNext = id === "source" ? !!toolId && (form.all || !!form.project) : id === "pick" ? selection.ids.length > 0 : true;

  return (
    <Wizard title="Llevar conversaciones a otro equipo" steps={TITLES} current={IDS.indexOf(id)}
      onBack={id !== "source" && id !== "done" ? steps.back : undefined}
      onNext={id === "save" || id === "done" ? undefined : steps.next} nextDisabled={!canNext}>
      <ErrorNote message={ta.toolsError ?? list.error} todo="comprueba la carpeta o elige otra cuenta." />
      {id === "source" && <StepSource ta={ta} form={form} patch={patch} />}
      {id === "pick" && <StepPick list={list.data} form={form} patch={patch} selection={selection} />}
      {id === "include" && <StepInclude form={form} patch={patch} />}
      {id === "save" && (
        <form className="stack" aria-label="Dónde guardar" onSubmit={(e) => { e.preventDefault(); void start(); }}>
          <PathField label="Archivo" value={out} onChange={(o) => patch({ out: o })} pickLabel="Cambiar…"
            onPick={() => bridge.SaveFile("Guardar conversaciones", baseName(out) || "conversaciones.copysse")} />
          <div className="actions actions-start">
            <button type="submit" className="btn btn-primary" disabled={!out || selection.ids.length === 0 || op.state.phase !== "idle"}>Crear el archivo</button>
          </div>
        </form>
      )}
      {id === "done" && <SendChatsDone out={out} count={selection.ids.length} result={op.state.result} onHome={() => onNavigate({ screen: "home" })} />}
      <OpDialog title="Llevar conversaciones" op={op} inlineDone />
    </Wizard>
  );
}
