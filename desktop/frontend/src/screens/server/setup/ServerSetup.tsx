import { Page } from "../../../components/shell/Page";
import { PageHeader } from "../../../components/shell/PageHeader";
import type { Navigate } from "../../types";
import { ServerSetupForm } from "./ServerSetupForm";

/** Preparar (o añadir) un servidor: un asistente que ocupa Servidor mientras dura. */
export function ServerSetup({ onNavigate }: { onNavigate: Navigate }) {
  const status = () => onNavigate({ screen: "server", tab: "status" });
  return (
    <Page size="form">
      <PageHeader title="Preparar mi servidor" back={{ label: "Servidor", run: status }}
        description="Para guardar tus conversaciones y tu cuenta, cifradas, en tu propio servidor SSH. copysse no tiene nube: solo habla con él por ssh." />
      <ServerSetupForm onCancel={status} onDone={status} onNavigate={onNavigate} />
    </Page>
  );
}
