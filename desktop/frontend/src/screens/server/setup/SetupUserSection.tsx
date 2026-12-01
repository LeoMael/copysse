import { FlowSection } from "../../../components/flow/FlowSection";
import { RadioCard, RadioGroup } from "../../../components/ui/radio-group";
import type { ServerSetupState } from "./useServerSetup";

/**
 * Apartado 1: con qué usuario entrará copysse. Dos opciones al mismo nivel: uno que ya existe (sin administrador ni
 * cambios en el servidor) o el dedicado que crea copysse, que es el recomendado para pasar el trabajo.
 */
export function SetupUserSection({ n, s }: { n: number; s: ServerSetupState }) {
  return (
    <FlowSection n={n} title="Con qué usuario entrará copysse" status="done"
      description="Para guardar conversaciones valen los dos: van cifradas y en el servidor no se ejecuta nada.">
      <RadioGroup aria-label="Con qué usuario entrará copysse" value={s.form.existing ? "use" : "create"} onValueChange={(v) => s.setExisting(v === "use")}>
        <RadioCard value="use" title="Usar un usuario que ya tengo">
          El tuyo de siempre, con tu llave ssh. Sin administrador y sin cambios en el servidor: solo se crea la carpeta del almacén.
          Si pasas el trabajo, el agente podrá leer todo lo de ese usuario.
        </RadioCard>
        <RadioCard value="create" title="Crear el usuario de copysse (necesita administrador)">
          Un usuario dedicado, sin contraseña ni sudo y sin nada más dentro. Es lo recomendado si vas a pasar el trabajo al servidor.
        </RadioCard>
      </RadioGroup>
    </FlowSection>
  );
}
