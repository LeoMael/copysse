import type { AuthExportMode, TokenSetup } from "../../bridge/types";
import { ChoiceCard } from "../../components/ChoiceCard";
import { LineList } from "../../components/LineList";
import { Skeleton } from "../../components/Skeleton";

interface Props {
  /** Modos que admite la herramienta (Tool.authModes). */
  modes: AuthExportMode[];
  /** Solo si admite "token" (TokenSetupInfo). */
  setup: TokenSetup | undefined;
  mode: AuthExportMode;
  onMode: (m: AuthExportMode) => void;
  toolName: string;
}

export function StepMethod({ modes, setup, mode, onMode, toolName }: Props) {
  if (modes.length === 0) return <p className="note note-warn">{toolName} no permite llevar el inicio de sesión a otro equipo.</p>;
  if (!modes.includes("token")) {
    return (
      <div className="stack">
        <div className="note note-warn">
          <p><strong>Se mueve tu inicio de sesión.</strong> {toolName} no tiene llaves de acceso, así que se copia tu sesión actual.</p>
          <p>Después tendrás que cerrar la sesión aquí o volver a iniciarla en el otro equipo: las dos a la vez pueden desconectarse.</p>
        </div>
      </div>
    );
  }
  if (!setup) return <Skeleton rows={2} />;
  const pick = (v: string) => onMode(v as AuthExportMode);
  return (
    <div className="stack">
      <LineList lines={setup.intro} />
      <div className="choices" role="radiogroup" aria-label="Método">
        {/* El recomendado es el primero de Tool.authModes (en Windows, creds para la principal). */}
        <ChoiceCard name="mode" value="token" checked={mode === "token"} onSelect={pick} title="Llave de acceso (token)" recommended={modes[0] === "token"}>
          Dura 1 año y es la forma oficial.
          {setup.hasToken && <span className="text-ok"> ✓ Ya tienes una llave guardada.</span>}
        </ChoiceCard>
        {modes.includes("creds") && (
          <ChoiceCard name="mode" value="creds" checked={mode === "creds"} onSelect={pick} title="Copiar mi sesión actual" tone="warn" recommended={modes[0] === "creds"}>
            Rápido, pero no es oficial y puede desconectar la sesión del otro equipo.
          </ChoiceCard>
        )}
      </div>
    </div>
  );
}
