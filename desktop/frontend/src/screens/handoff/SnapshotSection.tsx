import type { HandoffSnapshot } from "../../bridge/handoffTypes";
import { FlowSection } from "../../components/flow/FlowSection";
import { CheckField } from "../../components/form/CheckField";
import { RadioCard, RadioGroup } from "../../components/ui/radio-group";
import { countText } from "../../lib/format";
import type { HandoffState } from "./useHandoffForm";

/**
 * Apartado 4: la foto del proyecto. Con git (lo normal) viaja el estado de ahora con lo que no tiene commit, sin la
 * historia de la rama (salvo que la marques) y sin tocar tu rama ni tu índice; sin git, el árbol entero. Ninguna lleva
 * los archivos que suelen tener secretos.
 */
export function SnapshotSection({ n, s }: { n: number; s: HandoffState }) {
  const plan = s.plan.data?.ready ? s.plan.data : undefined;
  const effective = s.form.snapshot || plan?.snapshot || (s.git === false ? "rsync" : "git");
  const noGit = s.git === false;
  const changes = plan?.snapshot === "git" ? plan.changes : undefined;
  return (
    <FlowSection n={n} title="Qué se lleva de tu código" status={s.project ? "done" : "pending"}
      description="Una foto del proyecto tal como está ahora. Al volver, copysse junta lo del servidor con lo que cambies aquí sin perder nada.">
      <RadioGroup aria-label="Qué se lleva de tu código" value={effective}
        onValueChange={(v) => s.patch({ snapshot: (v === (s.git === false ? "rsync" : "git") ? "" : v) as HandoffSnapshot })}>
        <RadioCard value="git" title="Tu código con git" recommended={!noGit} disabled={noGit}>
          {noGit ? "Esta carpeta no es un repositorio git."
            : `Tu proyecto tal como está, también lo que aún no tiene commit${changes === undefined ? "" : ` (${countText(changes, "cambio sin guardar", "cambios sin guardar")})`}, sin lo ignorado ni la historia de la rama. No toca tu rama ni tu índice.`}
        </RadioCard>
        <RadioCard value="rsync" title="El árbol entero" recommended={noGit}>
          Todos los archivos de la carpeta salvo .git, lo ignorado y los que suelen tener secretos. Para carpetas sin git.
        </RadioCard>
      </RadioGroup>
      {effective === "git" && !noGit && (
        <CheckField label="Llevar también la historia de la rama" checked={s.form.history} onChange={(history) => s.patch({ history })}
          hint="Con los commits que aún no subiste y lo que se borró en ellos (también secretos que se quitaron después). Déjalo apagado si el agente solo necesita el código de ahora." />
      )}
    </FlowSection>
  );
}
