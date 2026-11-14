import type { RefObject } from "react";
import { useBridge } from "../../bridge/context";
import { Callout } from "../../components/Callout";
import { TextField } from "../../components/fields";
import { PassphrasePair } from "../../components/PassphrasePair";
import { PathField } from "../../components/PathField";
import { Button } from "../../components/ui/button";
import { Disclosure } from "../../components/ui/collapsible";
import { baseName } from "../../lib/format";
import type { SendForm } from "./sendForm";

interface Props {
  form: SendForm;
  patch: (p: Partial<SendForm>) => void;
  out: string;
  p1: RefObject<HTMLInputElement | null>;
  p2: RefObject<HTMLInputElement | null>;
}

function SshFields({ form, patch }: Pick<Props, "form" | "patch">) {
  return (
    <div className="flex flex-col gap-3">
      <Callout tone="info" title="Requisitos">
        <ul className="list-disc pl-4 text-[13px]">
          <li>Entrar por SSH con una clave o un agente SSH, sin escribir contraseña (esta app no tiene terminal para pedirla).</li>
          <li>copysse instalado en el otro equipo.</li>
        </ul>
        <p className="text-[13px]">¿No los cumples? <Button variant="link" size="sm" onClick={() => patch({ via: "file" })}>Usa un archivo cifrado</Button>.</p>
      </Callout>
      <div className="grid gap-3 sm:grid-cols-2">
        <TextField label="Otro equipo (usuario@equipo)" value={form.host} onChange={(host) => patch({ host })} placeholder="ana@portatil" />
        <TextField label="Cuenta en el otro equipo (opcional)" value={form.remote} onChange={(remote) => patch({ remote })} placeholder="Vacío: la principal" />
      </div>
    </div>
  );
}

/** Dónde va: archivo cifrado (ruta ya puesta + frase de paso dos veces) o, plegado, directo por SSH. */
export function Destination({ form, patch, out, p1, p2 }: Props) {
  const bridge = useBridge();
  const ssh = form.via === "ssh";
  return (
    <div className="flex flex-col gap-4">
      {!ssh && (
        <>
          <PathField label="Dónde guardar el archivo cifrado" value={out} onChange={(o) => patch({ out: o })} pickLabel="Cambiar…"
            onPick={() => bridge.SaveFile("Guardar archivo cifrado", baseName(out))} />
          <PassphrasePair first={p1} second={p2} />
        </>
      )}
      <Disclosure label="Enviar directo por SSH, sin archivo" open={ssh} onOpenChange={(open) => patch({ via: open ? "ssh" : "file" })}>
        <SshFields form={form} patch={patch} />
      </Disclosure>
    </div>
  );
}
