import { Server as ServerIcon } from "lucide-react";
import { EmptyState } from "../../components/EmptyState";
import { Button } from "../../components/ui/button";
import type { Navigate } from "../types";

/** Sin servidor ni grupo: para qué sirve y cómo empezar. */
export function NoServer({ onNavigate }: { onNavigate: Navigate }) {
  return (
    <EmptyState icon={<ServerIcon />} title="Aún no tienes un servidor preparado."
      action={<>
        <Button variant="primary" onClick={() => onNavigate({ screen: "server", flow: "setup" })}>Preparar mi servidor</Button>
        <Button onClick={() => onNavigate({ screen: "server", flow: "joinTeam" })}>Unirme a un grupo</Button>
        <Button onClick={() => onNavigate({ screen: "server", flow: "createTeam" })}>Crear un grupo</Button>
      </>}>
      Con tu propio servidor SSH guardas, cifradas, tus conversaciones y tus skills, las sigues en cualquier equipo y dejas a un agente
      trabajando allí. Si tu equipo de trabajo ya tiene un grupo, únete a él.
    </EmptyState>
  );
}
