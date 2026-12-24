import { Page } from "../../../components/shell/Page";
import { PageHeader } from "../../../components/shell/PageHeader";
import type { Navigate } from "../../types";
import { ServerSetupForm } from "./ServerSetupForm";

/** La opción avanzada de conectar un servidor: crear en él el usuario de copysse. Un asistente que ocupa Servidor mientras dura. */
export function ServerSetup({ onNavigate }: { onNavigate: Navigate }) {
  const status = () => onNavigate({ screen: "server", tab: "status" });
  return (
    <Page size="form">
      <PageHeader title="Preparar un usuario dedicado" back={{ label: "Servidor", run: status }}
        description="Crea en tu servidor un usuario solo para copysse, sin contraseña ni sudo: lo recomendado si vas a dejar a un agente trabajando allí." />
      <ServerSetupForm onCancel={status} onDone={status} onNavigate={onNavigate} />
    </Page>
  );
}
