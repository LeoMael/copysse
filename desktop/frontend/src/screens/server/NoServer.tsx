import { Server as ServerIcon } from "lucide-react";
import { EmptyState } from "../../components/EmptyState";
import { Button } from "../../components/ui/button";
import type { Navigate } from "../types";

/** Sin servidor ni grupo (Conversaciones en tu servidor y En tu servidor): para qué sirve y cómo empezar. */
export function NoServer({ onNavigate }: { onNavigate: Navigate }) {
  return (
    <EmptyState icon={<ServerIcon />} title="Aún no tienes un servidor preparado."
      action={<>
        <Button variant="primary" onClick={() => onNavigate({ screen: "server" })}>Preparar mi servidor</Button>
        <Button onClick={() => onNavigate({ screen: "team" })}>Unirme a un grupo</Button>
      </>}>
      Con tu propio servidor SSH puedes guardar aquí tus conversaciones, cifradas, y seguirlas en cualquier equipo. Si tu equipo de trabajo
      ya tiene un grupo, únete a él.
    </EmptyState>
  );
}
