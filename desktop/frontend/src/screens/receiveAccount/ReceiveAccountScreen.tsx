import { Page, PageHeader } from "../../components/shell/PageHeader";
import { ImportFlow } from "../importFile/ImportFlow";
import type { WizardProps } from "../types";

/** Traer mi cuenta a este equipo: soltar el archivo, escribir la frase de paso e Instalar. */
export function ReceiveAccountScreen(props: WizardProps) {
  return (
    <Page>
      <PageHeader title="Traer mi cuenta a este equipo" description="Instala aquí la cuenta que llevaste desde otro equipo. No necesitas navegador: solo el archivo y su frase de paso." />
      <ImportFlow expected="account" {...props} />
    </Page>
  );
}
