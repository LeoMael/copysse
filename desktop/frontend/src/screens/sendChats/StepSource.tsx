import { useBridge } from "../../bridge/context";
import { ChoiceCard } from "../../components/ChoiceCard";
import { PathField } from "../../components/PathField";
import { ToolAccountPicker } from "../../components/ToolAccountPicker";
import type { ToolAccount } from "../../hooks/useToolAccount";
import type { ChatsForm } from "./chatsForm";

interface Props {
  ta: ToolAccount;
  form: ChatsForm;
  patch: (p: Partial<ChatsForm>) => void;
}

export function StepSource({ ta, form, patch }: Props) {
  const bridge = useBridge();
  const pick = (v: string) => patch({ all: v === "all" });
  return (
    <div className="stack">
      <div className="toolbar"><ToolAccountPicker ta={ta} cap="export" /></div>
      <div className="choices" role="radiogroup" aria-label="Proyecto">
        <ChoiceCard name="scope" value="all" checked={form.all} onSelect={pick} title="Todos los proyectos" recommended>
          Verás todas tus conversaciones y eliges cuáles llevar.
        </ChoiceCard>
        <ChoiceCard name="scope" value="one" checked={!form.all} onSelect={pick} title="Solo las de una carpeta">
          Las conversaciones que abriste en esa carpeta de proyecto.
        </ChoiceCard>
      </div>
      {!form.all && (
        <PathField label="Carpeta del proyecto" value={form.project} onChange={(project) => patch({ project })}
          onPick={() => bridge.PickDir("Carpeta del proyecto")} />
      )}
    </div>
  );
}
