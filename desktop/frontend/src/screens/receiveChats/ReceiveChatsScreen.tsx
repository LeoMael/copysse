import { Page, PageHeader } from "../../components/shell/PageHeader";
import { ImportFlow } from "../importFile/ImportFlow";
import type { WizardProps } from "../types";

/** Traer conversaciones a este equipo: soltar el archivo, revisar el resumen y Traer. */
export function ReceiveChatsScreen(props: WizardProps) {
  return (
    <Page>
      <PageHeader title="Traer conversaciones a este equipo" description="Continúa aquí los chats que empezaste en otro equipo." />
      <ImportFlow expected="conversations" {...props} />
    </Page>
  );
}
