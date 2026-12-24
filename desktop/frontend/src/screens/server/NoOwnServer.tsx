import { Server as ServerIcon } from "lucide-react";
import type { ReactNode } from "react";
import { EmptyState } from "../../components/EmptyState";
import { Button } from "../../components/ui/button";
import type { Navigate } from "../types";

/** Una pestaña que necesita un servidor tuyo cuando solo hay grupos: qué falta y cómo conectarlo. */
export function NoOwnServer({ children, onNavigate }: { children: ReactNode; onNavigate: Navigate }) {
  return (
    <EmptyState icon={<ServerIcon />} title="Aquí hace falta un servidor tuyo."
      action={<Button variant="primary" onClick={() => onNavigate({ screen: "server", flow: "connect" })}>Conectar un servidor</Button>}>
      {children}
    </EmptyState>
  );
}
