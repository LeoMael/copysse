import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { ImportFlow } from "../importFile/ImportFlow";
import type { WizardProps } from "../types";

/** Traer mi cuenta a este equipo: 1) el archivo, 2) su frase de paso, 3) en qué cuenta (ya elegido) → Instalar. */
export function ReceiveAccountScreen(props: WizardProps) {
  return (
    <Page size="form">
      <PageHeader title="Traer mi cuenta a este equipo" description="Instala aquí la cuenta que llevaste desde otro equipo. No necesitas navegador: solo el archivo y su frase de paso." />
      <ImportFlow expected="account" {...props} />
    </Page>
  );
}
