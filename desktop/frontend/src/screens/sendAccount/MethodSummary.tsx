import { Badge } from "../../components/ui/badge";
import { METHOD_NAME, SHARED_NOTE, type Method } from "./sendForm";

const NOTE: Record<Method, string> = {
  creds: SHARED_NOTE,
  token: "Se autoriza una vez en el navegador de este equipo; el otro solo importa el archivo.",
  login: "No se lleva nada: el otro equipo inicia su propia sesión en el navegador.",
};

/** El método elegido, en el apartado plegado: su nombre, si es el recomendado y qué implica. */
export function MethodSummary({ method }: { method: Method }) {
  return (
    <div className="flex flex-col gap-0.5">
      <p className="flex flex-wrap items-center gap-2 text-sm font-medium text-foreground">
        {METHOD_NAME[method]}
        {method === "creds" ? <Badge tone="accent">Recomendado</Badge> : <Badge>Requiere navegador</Badge>}
      </p>
      <p>{NOTE[method]}</p>
    </div>
  );
}
