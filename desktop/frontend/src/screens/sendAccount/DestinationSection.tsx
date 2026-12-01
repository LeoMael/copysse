import { useBridge } from "../../bridge/context";
import type { AuthExportMode } from "../../bridge/types";
import { ErrorNote } from "../../components/ErrorNote";
import { FlowSection } from "../../components/flow/FlowSection";
import type { StepStatus } from "../../components/flow/StepBadge";
import { PassphrasePair } from "../../components/flow/PassphrasePair";
import { PathField } from "../../components/PathField";
import { baseName } from "../../lib/format";
import type { Via } from "../types";
import { ServerDelivery } from "./ServerDelivery";
import { SshFields } from "./SshFields";
import type { SendAccountState } from "./useSendAccount";

interface Props {
  n: number;
  status: StepStatus;
  s: SendAccountState;
  via: Via;
  onVia: (via: Via) => void;
  /** Lo que se lleva (la llave o la sesión). */
  mode: AuthExportMode;
  formId: string;
  onSubmit: () => void;
}

interface DestText { title: string; description: string; phrase?: string; note?: string }

const NO_PHRASE: DestText = { title: "Por tu servidor, sin frase", description: "Sin archivo ni frase: el otro equipo, ya conectado, la trae de tu servidor." };

const TEXT: Record<Via, DestText> = {
  file: { title: "Archivo cifrado y frase de paso", description: "Lo copias al otro equipo (USB, correo…). Sin la frase de paso nadie puede abrirlo." },
  server: { title: "Por tu servidor y frase de entrega", description: "Sin archivo: el otro equipo la trae de tu servidor con la frase de entrega.",
    phrase: "Frase de entrega", note: "Invéntala para esta entrega y apúntala aparte: el otro equipo la pedirá. No es la de tu espacio y copysse no la guarda." },
  ssh: { title: "Envío directo por SSH", description: "Sin archivo: se instala en el otro equipo al momento." },
};

/** Lo que pide el destino: la ruta del archivo (ya puesta), la caducidad en tu servidor o el equipo por SSH; y la frase dos veces. */
export function DestinationSection({ n, status, s, via, onVia, mode, formId, onSubmit }: Props) {
  const bridge = useBridge();
  const { form, patch, send, server } = s;
  const t = via === "server" && !form.phrase ? NO_PHRASE : TEXT[via];
  const onPhrase = (phrase: boolean) => { send.forget(); patch({ phrase }); };
  return (
    <FlowSection n={n} wide={mode !== "token"} status={status} title={t.title} description={t.description}>
      <form id={formId} aria-label="Llevar la cuenta" className="flex flex-col gap-4" onSubmit={(e) => { e.preventDefault(); onSubmit(); }}>
        {via === "ssh" && <SshFields form={form} patch={patch} onFile={() => onVia("file")} />}
        {/* Oculto (no desmontado) con SSH: al volver, la frase escrita sigue ahí. Apagarla por el servidor la vacía. */}
        <div hidden={via === "ssh"} className="flex flex-col gap-4">
          {via === "file" && <PathField label="Dónde se guarda" value={s.out} onChange={(o) => patch({ out: o })}
            onPick={() => bridge.SaveFile("Guardar archivo cifrado", baseName(s.out))} />}
          {via === "server" && server && <ServerDelivery form={form} patch={patch} mode={mode} modes={s.tool.authModes} serverName={server.name} onPhrase={onPhrase} />}
          <div hidden={!send.asks}><PassphrasePair first={send.p1} second={send.p2} onChange={send.onPassphrase} label={t.phrase} note={t.note} /></div>
        </div>
        <ErrorNote message={send.error || undefined} todo="revisa los dos campos: lo que escribiste sigue ahí." />
      </form>
    </FlowSection>
  );
}
