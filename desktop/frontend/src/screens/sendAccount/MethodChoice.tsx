import { Copy, KeyRound, LogIn } from "lucide-react";
import { useState } from "react";
import type { AuthExportMode } from "../../bridge/types";
import { Disclosure } from "../../components/ui/collapsible";
import { RadioCard, RadioGroup } from "../../components/ui/radio-group";
import { methodOf, type Method, type SendForm } from "./sendForm";

interface Props {
  form: SendForm;
  patch: (p: Partial<SendForm>) => void;
  modes: AuthExportMode[];
}

/** Aviso honesto y breve de «Copiar mi sesión» (aquí y en la pantalla de éxito). */
export const SHARED_NOTE = "Los dos equipos comparten la sesión: si uno se queda fuera, copysse te lo dirá en Mis cuentas y la vuelves a copiar.";

/**
 * Cómo llevar la cuenta: «Copiar mi sesión» (recomendado y elegido de antemano: sin navegador ni email en
 * ningún equipo) y, plegadas, las opciones que requieren navegador. Todas en el mismo grupo de radios.
 */
export function MethodChoice({ form, patch, modes }: Props) {
  const method = methodOf(form, modes);
  const [advanced, setAdvanced] = useState(method !== "creds");
  return (
    <RadioGroup aria-label="Cómo llevar la cuenta" value={method} onValueChange={(v) => patch({ method: v as Method })}>
      {modes.includes("creds") && (
        <RadioCard value="creds" icon={<Copy />} title="Copiar mi sesión" recommended>
          Sin navegador ni email en ningún equipo: solo un archivo cifrado y su frase de paso. {SHARED_NOTE}
        </RadioCard>
      )}
      <Disclosure label="Opciones avanzadas (requieren navegador)" open={advanced} onOpenChange={setAdvanced}>
        <div className="flex flex-col gap-2">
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
        </div>
      </Disclosure>
    </RadioGroup>
  );
}

/** «Iniciar sesión en el otro equipo»: solo explicación (no hay nada que llevar). */
export function LoginElsewhere({ toolName }: { toolName: string }) {
  const steps = [`Instala ${toolName} y copysse en el otro equipo.`, "Abre copysse → Mis cuentas.", "Pulsa «Iniciar sesión» en la cuenta y aprueba en el navegador."];
  return (
    <section className="flex flex-col gap-3 rounded-lg border border-border bg-surface-muted/50 p-4" aria-label="En el otro equipo">
      <p className="text-sm font-medium">En el otro equipo</p>
      <ol className="flex flex-col gap-2">
        {steps.map((s, i) => (
          <li key={s} className="flex items-start gap-3 text-sm">
            <span className="flex size-5 shrink-0 items-center justify-center rounded-full bg-primary-soft text-[11px] font-semibold text-primary-soft-foreground">{i + 1}</span>
            {s}
          </li>
        ))}
      </ol>
      <p className="text-[13px] text-muted-foreground">Es una sesión independiente: este equipo sigue conectado.</p>
    </section>
  );
}
