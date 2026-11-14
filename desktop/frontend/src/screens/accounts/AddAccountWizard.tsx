import { useState } from "react";
import { useBridge } from "../../bridge/context";
import { CommandBox } from "../../components/CommandBox";
import { CheckField, TextField } from "../../components/fields";
import { LineList } from "../../components/LineList";
import { OpDialog } from "../../components/op/OpDialog";
import { SuccessPanel } from "../../components/SuccessPanel";
import { Wizard } from "../../components/wizard/Wizard";
import { useSteps } from "../../components/wizard/useSteps";
import { useLoad } from "../../hooks/useLoad";
import { useOperation } from "../../hooks/useOperation";
import type { Navigate } from "../types";

interface NameForm {
  name: string;
  command: string;
}

function StepName({ tool, form, patch }: { tool: string; form: NameForm; patch: (p: Partial<NameForm>) => void }) {
  return (
    <div className="stack">
      <TextField label="Nombre de la cuenta" value={form.name} onChange={(name) => patch({ name })} placeholder="trabajo" />
      <p className="hint">Un nombre corto para reconocerla: minúsculas, números y guiones.</p>
      <TextField label="Comando para abrirla (opcional)" value={form.command} onChange={(command) => patch({ command })}
        placeholder={`${tool}-${form.name || "trabajo"}`} />
      <p className="hint">Lo que escribirás en la terminal para usar esta cuenta. Si lo dejas vacío, copysse elige uno.</p>
    </div>
  );
}

const IDS = ["name", "copy", "login"] as const;
const TITLES = ["Nombre y comando", "Qué copiar", "Iniciar sesión"];

interface Props {
  tool: string;
  toolName: string;
  onDone: () => void;
  onNavigate: Navigate;
}

export function AddAccountWizard({ tool, toolName, onDone, onNavigate }: Props) {
  const bridge = useBridge();
  const items = useLoad(() => bridge.ProvisionItems(tool), `prov:${tool}`);
  const [form, setForm] = useState({ name: "", command: "", picked: null as string[] | null });
  const copy = form.picked ?? items.data?.defaults ?? [];
  const toggle = (item: string, on: boolean) => setForm((f) => ({ ...f, picked: on ? [...copy, item] : copy.filter((x) => x !== item) }));
  const op = useOperation();
  const steps = useSteps(IDS, "name");
  const id = op.state.phase === "done" ? "login" : steps.id;
  const create = () => op.run((b) => b.StartAddAccount({ tool, name: form.name.trim(), command: form.command.trim(), copy }));

  return (
    <Wizard title={`Añadir una cuenta de ${toolName}`} steps={TITLES} current={IDS.indexOf(id)}
      onBack={id === "copy" ? steps.back : id === "name" ? onDone : undefined}
      onNext={id === "name" ? steps.next : undefined} nextDisabled={!form.name.trim()}>
      {id === "name" && <StepName tool={tool} form={form} patch={(p) => setForm((f) => ({ ...f, ...p }))} />}
      {id === "copy" && (
        <div className="stack">
          <p className="muted">Se copian de tu cuenta principal para que la nueva funcione igual. Lo marcado es lo recomendado.</p>
          <fieldset className="options">
            <legend>Copiar de la cuenta principal</legend>
            {(items.data?.all ?? []).map((item) => (
              <CheckField key={item} label={item} checked={copy.includes(item)} onChange={(on) => toggle(item, on)} />
            ))}
          </fieldset>
          <div className="actions actions-start">
            <button type="button" className="btn btn-primary" onClick={() => void create()} disabled={op.state.phase !== "idle"}>Crear cuenta</button>
          </div>
        </div>
      )}
      {id === "login" && (
        <SuccessPanel title={`Cuenta «${form.name.trim()}» creada`} nextTitle="Para iniciar sesión en ella"
          next={["Abre una terminal y escribe el comando de la cuenta.", "Sigue las instrucciones para iniciar sesión."]}
          actions={<>
            <button type="button" className="btn" onClick={() => onNavigate({ screen: "receiveAccount", tool })}>Traerla de otro equipo</button>
            <button type="button" className="btn btn-primary" onClick={onDone}>Terminar</button>
          </>}>
          {form.command.trim() && <CommandBox command={form.command.trim()} />}
          <LineList lines={op.state.result} />
        </SuccessPanel>
      )}
      <OpDialog title="Añadir cuenta" op={op} inlineDone />
    </Wizard>
  );
}
