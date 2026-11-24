import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { ImportFlow } from "../importFile/ImportFlow";
import type { WizardProps } from "../types";

/** Traer conversaciones a este equipo: 1) el archivo, 2) su contenido, 3) dónde está el proyecto, 4) qué más → Traer. */
export function ReceiveChatsScreen(props: WizardProps) {
  return (
    <Page size="form">
      <PageHeader title="Traer conversaciones a este equipo" description="Continúa aquí los chats que empezaste en otro equipo." />
      <ImportFlow expected="conversations" {...props} />
    </Page>
  );
}
