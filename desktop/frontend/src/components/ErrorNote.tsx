import { Callout } from "./Callout";

/** Error en lenguaje llano (mensaje ya saneado del backend) con "Qué hacer". */
export function ErrorNote({ message, todo }: { message: string | undefined; todo?: string }) {
  if (!message) return null;
  return (
    <Callout tone="danger" role="alert" title={message}>
      {todo && <p className="text-muted-foreground"><strong className="font-medium text-foreground">Qué hacer:</strong> {todo}</p>}
    </Callout>
  );
}
