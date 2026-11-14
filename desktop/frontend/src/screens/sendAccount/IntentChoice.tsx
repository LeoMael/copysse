import { ArrowRightLeft, KeyRound, LogIn, MonitorSmartphone } from "lucide-react";
import type { AuthExportMode } from "../../bridge/types";
import { Callout } from "../../components/Callout";
import { RadioCard, RadioGroup } from "../../components/ui/radio-group";
import type { Intent, KeepMethod, SendForm } from "./sendForm";

interface Props {
  form: SendForm;
  patch: (p: Partial<SendForm>) => void;
  modes: AuthExportMode[];
  toolName: string;
}

/** Si sigues usándola aquí: iniciar sesión allí (recomendado) o, si la herramienta la tiene, una llave. */
function KeepMethods({ form, patch, modes }: Omit<Props, "toolName">) {
  return (
    <div className="flex flex-col gap-2 rounded-lg bg-surface-muted/60 p-3">
    <p className="px-1 text-[13px] font-medium text-muted-foreground">¿Cómo la usarás en el otro equipo?</p>
    <RadioGroup aria-label="Cómo llevarla" value={form.keepMethod} onValueChange={(v) => patch({ keepMethod: v as KeepMethod })}>
      <RadioCard value="login" icon={<LogIn />} title="Iniciar sesión en el otro equipo" recommended>
        Cada equipo con su propia sesión: no hay que llevar nada y no se desconecta ninguno.
      </RadioCard>
      {modes.includes("token") && (
        <RadioCard value="token" icon={<KeyRound />} title="Llave de acceso">
          Dura 1 año y no desconecta a nadie. Se crea aquí y se lleva en un archivo cifrado.
        </RadioCard>
      )}
    </RadioGroup>
    </div>
  );
}

/**
 * La pregunta que decide qué llevar. Copiar la sesión sirve para MOVERLA: si los dos equipos la usan, al
 * renovarse en uno el otro se cierra. Por eso no hay nada elegido de antemano.
 */
export function IntentChoice({ form, patch, modes, toolName }: Props) {
  return (
    <div className="flex flex-col gap-3">
      <RadioGroup aria-label={`¿Vas a seguir usando ${toolName} en este equipo?`} value={form.intent ?? ""}
        onValueChange={(v) => patch({ intent: v as Intent })} className="sm:grid-cols-2">
        <RadioCard value="keep" icon={<MonitorSmartphone />} title={`Voy a seguir usando ${toolName} en este equipo también`}>
          Los dos equipos a la vez.
        </RadioCard>
        <RadioCard value="move" icon={<ArrowRightLeft />} title="Me paso al otro equipo (dejo de usar este)">
          Se mueve tu sesión actual: «Mover mi sesión».
        </RadioCard>
      </RadioGroup>
      {form.intent === "keep" && <KeepMethods form={form} patch={patch} modes={modes} />}
      {form.intent === "move" && (
        <Callout tone="warn" title="Mover mi sesión">
          <p>Si vuelves a usar {toolName} aquí, uno de los dos equipos se cerrará y tendrás que iniciar sesión otra vez.</p>
        </Callout>
      )}
    </div>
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
