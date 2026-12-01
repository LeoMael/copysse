import { Callout } from "../../../components/Callout";
import { Button } from "../../../components/ui/button";

/** En un grupo sin tu consentimiento: no se puede subir hasta darlo (en Grupos). Traer sí. */
export function NoConsentNote({ team, onGo }: { team: string; onGo: () => void }) {
  return (
    <Callout tone="warn" title={`Falta tu consentimiento para compartir con el grupo ${team}`}>
      <p>Puedes traer sus conversaciones, pero para subir las tuyas antes tienes que aceptar que el grupo podrá leerlas enteras.</p>
      <div><Button size="sm" onClick={onGo}>Ir a Grupos</Button></div>
    </Callout>
  );
}

/** Una herramienta experimental en el servidor (Antigravity): se sube, pero puede no reanudarse con otra cuenta. */
export function ExperimentalNote({ toolName }: { toolName: string }) {
  return (
    <Callout tone="warn" title={`${toolName} es experimental en el servidor`}>
      Sus conversaciones se suben y se traen, pero en otro equipo solo se reanudan con la misma cuenta con la que se escribieron:
      con otra puede fallar o empezar una nueva. Antes de traerlas te lo preguntaremos.
    </Callout>
  );
}
