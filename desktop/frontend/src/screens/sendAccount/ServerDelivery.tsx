import { KeyRound } from "lucide-react";
import type { AuthExportMode } from "../../bridge/types";
import { Callout } from "../../components/Callout";
import { CheckField } from "../../components/form/CheckField";
import { SelectField } from "../../components/form/SelectField";
import { Button } from "../../components/ui/button";
import type { Method, SendForm } from "./sendForm";

interface Props {
  form: SendForm;
  patch: (p: Partial<SendForm>) => void;
  /** Lo que se entrega: con «Copiar mi sesión» se avisa de la rotación y se recomienda la llave. */
  mode: AuthExportMode;
  modes: AuthExportMode[];
  serverName: string;
  /** Al encender o apagar la frase. */
  onPhrase: (on: boolean) => void;
}

const TTL_OPTIONS = [
  { value: "1", label: "1 hora" },
  { value: "6", label: "6 horas" },
  { value: "24", label: "24 horas", hint: "Recomendado" },
  { value: "72", label: "3 días" },
  { value: "168", label: "7 días (lo máximo)" },
];

/** El aviso honesto de «Copiar mi sesión» por el servidor (aquí y antes de confirmar). */
export const ROTATION_NOTE = "Con «Copiar mi sesión», cuando uno de los dos equipos renueve la sesión el otro se quedará fuera: el servicio "
  + "cambia la sesión al renovarla. La llave de acceso dura un año y no tiene ese problema.";

/** La frase extra: encendida por defecto. Apagarla dice qué se pierde (y el backend lo confirma como peligro). */
function PhraseOption({ on, serverName, onChange }: { on: boolean; serverName: string; onChange: (on: boolean) => void }) {
  return (
    <div className="flex flex-col gap-3">
      <CheckField label="Proteger con una frase extra (recomendado)" checked={on} onChange={onChange}
        hint="El otro equipo la pedirá para instalar la cuenta. Es una segunda cerradura, además de la llave de tu espacio." />
      {!on && (
        <Callout tone="danger" title="Sin la frase se pierde la segunda cerradura">
          <p className="text-[0.8125rem]">
            Quien entre en cualquiera de tus equipos conectados, o robe la llave de tu espacio, y llegue a {serverName} podrá usar esta
            cuenta mientras no caduque ni se instale. El servidor por sí solo sigue sin poder abrirla. Antes de subirla te lo
            volveremos a preguntar.
          </p>
        </Callout>
      )}
    </div>
  );
}

/**
 * Entregar la cuenta por tu servidor: cuándo caduca, que sirve una sola vez y, según lo que se entregue, la
 * llave de acceso como recomendación (con un botón para cambiar a ella) o la confirmación de que ya se usa.
 */
export function ServerDelivery({ form, patch, mode, modes, serverName, onPhrase }: Props) {
  return (
    <div className="flex flex-col gap-3">
      <PhraseOption on={form.phrase} serverName={serverName} onChange={onPhrase} />
      <SelectField label="Caduca en" value={String(form.ttl)} onChange={(v) => patch({ ttl: Number(v) })} options={TTL_OPTIONS} className="sm:max-w-60" />
      <Callout tone="info" title="Un solo uso">
        <p className="text-[0.8125rem]">
          La entrega se guarda en {serverName} y se borra en cuanto la instalas en otro equipo (o al caducar). {form.phrase
            ? "Va cifrada dos veces: con la llave de tu espacio y con la frase de entrega, que no se guarda en ningún sitio."
            : "Va cifrada con la llave de tu espacio."}
        </p>
      </Callout>
      {mode === "creds" ? (
        <Callout tone="warn" title="Te recomendamos la llave de acceso">
          <p className="text-[0.8125rem]">{ROTATION_NOTE}</p>
          {modes.includes("token") && (
            <Button size="sm" className="w-fit" onClick={() => patch({ method: "token" satisfies Method })}><KeyRound aria-hidden="true" /> Usar la llave de acceso</Button>
          )}
        </Callout>
      ) : (
        <Callout tone="ok">Se entrega la llave de acceso: lo recomendado para el servidor. Dura un año y no desconecta a nadie.</Callout>
      )}
    </div>
  );
}
