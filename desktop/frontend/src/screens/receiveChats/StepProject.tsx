import { useBridge } from "../../bridge/context";
import { ChoiceCard } from "../../components/ChoiceCard";
import { PathField } from "../../components/PathField";
import type { ImportForm } from "./importForm";

export function StepProject({ form, patch }: { form: ImportForm; patch: (p: Partial<ImportForm>) => void }) {
  const bridge = useBridge();
  const pick = (v: string) => patch({ otherFolder: v === "other" });
  return (
    <div className="stack">
      <p className="muted">
        Cada conversación recuerda en qué carpeta estaba tu proyecto. Si en este equipo el proyecto está en otro sitio,
        elígelo: así el asistente encuentra tus archivos y se corrigen las rutas.
      </p>
      <div className="choices" role="radiogroup" aria-label="Carpeta del proyecto">
        <ChoiceCard name="dest" value="same" checked={!form.otherFolder} onSelect={pick} title="La misma carpeta que en el otro equipo" recommended>
          Si copiaste el proyecto con la misma ruta.
        </ChoiceCard>
        <ChoiceCard name="dest" value="other" checked={form.otherFolder} onSelect={pick} title="Está en otra carpeta">
          Eliges dónde está el proyecto en este equipo.
        </ChoiceCard>
      </div>
      {form.otherFolder && (
        <PathField label="Carpeta del proyecto en este equipo" value={form.destCwd} onChange={(destCwd) => patch({ destCwd })}
          onPick={() => bridge.PickDir("Carpeta del proyecto")} />
      )}
    </div>
  );
}
