import type { WizardProps } from "../types";
import { ImportAnyFile } from "./ImportAnyFile";

/** Entrada "Importar archivo" de la barra lateral. */
export function ImportFileScreen({ tool, onNavigate }: WizardProps) {
  return (
    <div className="screen">
      <header className="screen-head"><h1>Importar archivo</h1></header>
      <p className="muted">Para traer a este equipo lo que exportaste en otro, sea un paquete de conversaciones o tu cuenta.</p>
      <ImportAnyFile tool={tool || undefined} onNavigate={onNavigate} big />
    </div>
  );
}
