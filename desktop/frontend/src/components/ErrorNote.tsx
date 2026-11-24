import type { ReactNode } from "react";
import { Callout } from "./Callout";

/** Error en lenguaje llano (mensaje ya saneado del backend), con el detalle si lo hay y "Qué hacer". */
export function ErrorNote({ message, todo, children }: { message: string | undefined; todo?: string; children?: ReactNode }) {
  if (!message) return null;
  return (
    <Callout tone="danger" role="alert" title={message}>
      {children}
      {todo && <p className="text-muted-foreground"><strong className="font-medium text-foreground">Qué hacer:</strong> {todo}</p>}
    </Callout>
  );
}
