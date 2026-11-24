import { useBridge } from "../../bridge/context";
import { FlowSection } from "../../components/flow/FlowSection";
import { PathField } from "../../components/PathField";
import { RadioCard, RadioGroup } from "../../components/ui/radio-group";
import { missingFolder, type ImportForm } from "./importForm";

interface Props {
  n: number;
  form: ImportForm;
  patch: (p: Partial<ImportForm>) => void;
  toolName: string;
}

/**
 * Dónde está el proyecto en este equipo, y por qué se pregunta: cada conversación recuerda su carpeta; si
 * aquí está en otro sitio, copysse corrige las rutas para que la herramienta encuentre los archivos.
 */
export function ProjectSection({ n, form, patch, toolName }: Props) {
  const bridge = useBridge();
  return (
    <FlowSection n={n} title="Dónde está el proyecto en este equipo" status={missingFolder(form) ? "active" : "done"}
      description={`Cada conversación recuerda la carpeta del proyecto en la que trabajabas. Si aquí está en otro sitio, dilo: copysse corrige las rutas para que ${toolName} encuentre tus archivos al continuar.`}>
      <RadioGroup aria-label="Dónde está el proyecto en este equipo" value={form.where} onValueChange={(v) => patch({ where: v as ImportForm["where"] })}>
        <RadioCard value="same" title="En la misma carpeta que en el otro equipo">
          Si en los dos equipos el proyecto tiene la misma ruta (mismo usuario y mismas carpetas).
        </RadioCard>
        <RadioCard value="other" title="En otra carpeta">Elígela y copysse adapta las rutas de las conversaciones.</RadioCard>
      </RadioGroup>
      {form.where === "other" && (
        <PathField label="Carpeta del proyecto en este equipo" kind="folder" value={form.destCwd} onChange={(destCwd) => patch({ destCwd })}
          emptyText="Aún no has elegido ninguna carpeta." pickLabel="Elegir carpeta…" onPick={() => bridge.PickDir("Carpeta del proyecto en este equipo")} />
      )}
    </FlowSection>
  );
}
