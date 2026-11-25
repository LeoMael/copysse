import { useBridge } from "../../bridge/context";
import type { AuthExportMode } from "../../bridge/types";
import { ErrorNote } from "../../components/ErrorNote";
import { FlowSection } from "../../components/flow/FlowSection";
import type { StepStatus } from "../../components/flow/StepBadge";
import { PassphrasePair } from "../../components/flow/PassphrasePair";
import { PathField } from "../../components/PathField";
import { Disclosure } from "../../components/ui/collapsible";
import { baseName } from "../../lib/format";
import { ServerDelivery } from "./ServerDelivery";
import type { Via } from "./sendForm";
import { SshFields } from "./SshFields";
import type { SendAccountState } from "./useSendAccount";
import { ViaChoice } from "./ViaChoice";

interface Props {
  n: number;
  status: StepStatus;
  s: SendAccountState;
  /** Lo que se lleva (la llave o la sesión). */
  mode: AuthExportMode;
  formId: string;
  onSubmit: () => void;
}

const TEXT: Record<Via, { title: string; description: string; phrase?: string; note?: string }> = {
  file: { title: "Archivo cifrado y frase de paso", description: "Lo copias al otro equipo (USB, correo…). Sin la frase de paso nadie puede abrirlo." },
  server: { title: "Por tu servidor y frase de entrega", description: "Sin archivo: el otro equipo la trae de tu servidor con la frase de entrega.",
    phrase: "Frase de entrega", note: "Invéntala para esta entrega y apúntala aparte: el otro equipo la pedirá. No es la de tu espacio y copysse no la guarda." },
  ssh: { title: "Envío directo por SSH", description: "Sin archivo: se instala en el otro equipo al momento." },
};

/** A dónde va: archivo cifrado (ruta ya puesta), tu servidor (si lo hay) o, plegado, directo por SSH; con la frase dos veces. */
export function DestinationSection({ n, status, s, mode, formId, onSubmit }: Props) {
  const bridge = useBridge();
  const { form, patch, send, server } = s;
  const t = TEXT[form.via];
  return (
    <FlowSection n={n} status={status} title={t.title} description={t.description}>
      <form id={formId} aria-label="Llevar la cuenta" className="flex flex-col gap-4" onSubmit={(e) => { e.preventDefault(); onSubmit(); }}>
        {server && form.via !== "ssh" && <ViaChoice via={form.via} serverName={server.name} onChange={(via) => patch({ via })} />}
        {/* Oculto (no desmontado) con SSH: al volver, la frase escrita sigue ahí. */}
        <div hidden={form.via === "ssh"} className="flex flex-col gap-4">
          {form.via === "file" && <PathField label="Dónde se guarda" value={s.out} onChange={(o) => patch({ out: o })}
            onPick={() => bridge.SaveFile("Guardar archivo cifrado", baseName(s.out))} />}
          {form.via === "server" && server && <ServerDelivery form={form} patch={patch} mode={mode} modes={s.tool.authModes} serverName={server.name} />}
          <PassphrasePair first={send.p1} second={send.p2} onChange={send.onPassphrase} label={t.phrase} note={t.note} />
        </div>
        <ErrorNote message={send.error || undefined} todo="revisa los dos campos: lo que escribiste sigue ahí." />
        {form.via !== "server" && (
          <Disclosure label="Enviar directo por SSH, sin archivo" open={form.via === "ssh"} onOpenChange={(open) => patch({ via: open ? "ssh" : "file" })}>
            <SshFields form={form} patch={patch} />
          </Disclosure>
        )}
      </form>
    </FlowSection>
  );
}
