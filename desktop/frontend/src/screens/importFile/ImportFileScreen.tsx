import { Page, PageHeader } from "../../components/shell/PageHeader";
import type { WizardProps } from "../types";
import { ImportFlow } from "./ImportFlow";

/** Entrada "Importar archivo" de la barra lateral: cualquier archivo de copysse, en una pantalla. */
export function ImportFileScreen(props: WizardProps) {
  return (
    <Page>
      <PageHeader title="Importar archivo" description="Trae a este equipo lo que exportaste en otro: tu cuenta o un paquete de conversaciones." />
      <ImportFlow {...props} />
    </Page>
  );
}
