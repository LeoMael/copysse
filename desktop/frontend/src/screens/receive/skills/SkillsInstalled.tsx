import type { Line } from "../../../bridge/types";
import { LineList } from "../../../components/LineList";
import { SuccessPanel } from "../../../components/SuccessPanel";
import { Button } from "../../../components/ui/button";

/** Terminado: qué se instaló y qué no (lo dice el motor) y cómo usarlo. */
export function SkillsInstalled({ result, onHome }: { result: Line[]; onHome: { label: string; run: () => void } }) {
  return (
    <SuccessPanel title="Instalación terminada" next={["Abre una sesión nueva de la herramienta: las sesiones abiertas no cargan lo instalado ahora."]}
      actions={<Button variant="primary" onClick={onHome.run}>{onHome.label}</Button>}>
      <LineList lines={result} label="Resultado" />
    </SuccessPanel>
  );
}
