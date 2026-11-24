import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import type { WizardProps } from "../types";
import { ImportFlow } from "./ImportFlow";

/** Entrada "Importar archivo" de la barra lateral: cualquier archivo de copysse, en una pantalla. */
export function ImportFileScreen(props: WizardProps) {
  return (
    <Page size="form">
      <PageHeader title="Importar archivo" description="Trae a este equipo lo que exportaste en otro: tu cuenta o un paquete de conversaciones." />
      <ImportFlow {...props} />
    </Page>
  );
}
