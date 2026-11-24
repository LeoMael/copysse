import type { RefObject } from "react";
import { useBridge } from "../../bridge/context";
import { ErrorNote } from "../../components/ErrorNote";
import { FlowSection } from "../../components/flow/FlowSection";
import type { PassphraseState } from "../../components/flow/passphrase";
import type { StepStatus } from "../../components/flow/StepBadge";
import { PassphrasePair } from "../../components/flow/PassphrasePair";
import { PathField } from "../../components/PathField";
import { Disclosure } from "../../components/ui/collapsible";
import { baseName } from "../../lib/format";
import type { SendForm } from "./sendForm";
import { SshFields } from "./SshFields";

interface Props {
  n: number;
  status: StepStatus;
  form: SendForm;
  patch: (p: Partial<SendForm>) => void;
  out: string;
  p1: RefObject<HTMLInputElement | null>;
  p2: RefObject<HTMLInputElement | null>;
  onPassphrase: (s: PassphraseState) => void;
  /** Lo que impidió crear el archivo (frase corta o distinta), junto a los campos. */
  error: string;
  formId: string;
  onSubmit: () => void;
}

/** A dónde va: archivo cifrado (ruta ya puesta + frase de paso dos veces) o, plegado, directo por SSH. */
export function DestinationSection({ n, status, form, patch, out, p1, p2, onPassphrase, error, formId, onSubmit }: Props) {
  const bridge = useBridge();
  const ssh = form.via === "ssh";
  return (
    <FlowSection n={n} status={status} title={ssh ? "Envío directo por SSH" : "Archivo cifrado y frase de paso"}
      description={ssh ? "Sin archivo: se instala en el otro equipo al momento." : "Lo copias al otro equipo (USB, correo…). Sin la frase de paso nadie puede abrirlo."}>
      <form id={formId} aria-label="Llevar la cuenta" className="flex flex-col gap-4" onSubmit={(e) => { e.preventDefault(); onSubmit(); }}>
        {/* Oculto (no desmontado) con SSH: al volver al archivo, la frase escrita sigue ahí. */}
        <div hidden={ssh} className="flex flex-col gap-4">
          <PathField label="Dónde se guarda" value={out} onChange={(o) => patch({ out: o })}
            onPick={() => bridge.SaveFile("Guardar archivo cifrado", baseName(out))} />
          <PassphrasePair first={p1} second={p2} onChange={onPassphrase} />
        </div>
        <ErrorNote message={error || undefined} todo="revisa los dos campos: lo que escribiste sigue ahí." />
        <Disclosure label="Enviar directo por SSH, sin archivo" open={ssh} onOpenChange={(open) => patch({ via: open ? "ssh" : "file" })}>
          <SshFields form={form} patch={patch} />
        </Disclosure>
      </form>
    </FlowSection>
  );
}
