import { Copy, KeyRound, LogIn } from "lucide-react";
import type { AuthExportMode } from "../../bridge/types";
import { RadioCard, RadioGroup } from "../../components/ui/radio-group";
import { SHARED_NOTE, type Method } from "./sendForm";

interface Props {
  method: Method;
  onChange: (m: Method) => void;
  modes: AuthExportMode[];
}

/**
 * Cómo llevar la cuenta: «Copiar mi sesión» (recomendado y elegido de antemano: sin navegador ni email en
 * ningún equipo) y, aparte y sin «Recomendado», las opciones avanzadas que requieren navegador. Todas en
 * el mismo grupo de radios (las flechas van de una a otra).
 */
export function MethodChoice({ method, onChange, modes }: Props) {
  return (
    <RadioGroup aria-label="Cómo llevar la cuenta" value={method} onValueChange={(v) => onChange(v as Method)} className="gap-2.5">
      {modes.includes("creds") && (
        <RadioCard value="creds" icon={<Copy />} title="Copiar mi sesión" recommended>
          Sin navegador ni email en ningún equipo: solo un archivo cifrado y su frase de paso. {SHARED_NOTE}
        </RadioCard>
      )}
      <p className="mt-2 text-xs font-semibold uppercase tracking-[0.05em] text-muted-foreground">Opciones avanzadas (requieren navegador)</p>
      {modes.includes("token") && (
        <RadioCard value="token" icon={<KeyRound />} title="Llave de acceso">
          Requiere abrir el navegador en este equipo una vez, para autorizar la llave. Dura 1 año y no desconecta a
          nadie; el otro equipo solo importa el archivo.
        </RadioCard>
      )}
      <RadioCard value="login" icon={<LogIn />} title="Iniciar sesión en el otro equipo">
        Requiere abrir el navegador e iniciar sesión en el otro equipo. Cada equipo con su propia sesión: no hay que
        llevar nada.
      </RadioCard>
    </RadioGroup>
  );
}
