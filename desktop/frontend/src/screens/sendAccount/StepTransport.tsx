import { useRef, useState } from "react";
import { useBridge } from "../../bridge/context";
import type { AuthExportMode } from "../../bridge/types";
import { ChoiceCard } from "../../components/ChoiceCard";
import { ErrorNote } from "../../components/ErrorNote";
import { TextField } from "../../components/fields";
import { PassphrasePair } from "../../components/PassphrasePair";
import { PathField } from "../../components/PathField";
import type { Operation } from "../../hooks/useOperation";
import { baseName } from "../../lib/format";
import { takeSecret } from "../../lib/secret";
import type { SendForm } from "./sendForm";

interface Props {
  form: SendForm;
  patch: (p: Partial<SendForm>) => void;
  out: string;
  target: { tool: string; account: string; mode: AuthExportMode };
  op: Operation;
  hasKey: boolean;
}

function SshFields({ form, patch }: Pick<Props, "form" | "patch">) {
  return (
    <>
      <div className="note note-warn">
        <p><strong>Requisitos:</strong></p>
        <ul>
          <li>Entrar por SSH con una clave o un agente SSH, sin escribir contraseña (esta app no tiene terminal para pedirla).</li>
          <li>copysse instalado en el otro equipo.</li>
        </ul>
        <p>
          ¿No los cumples?{" "}
          <button type="button" className="link-btn link-accent" onClick={() => patch({ via: "file" })}>Usa un archivo cifrado</button>.
        </p>
      </div>
      <TextField label="Otro equipo (usuario@equipo)" value={form.host} onChange={(host) => patch({ host })} placeholder="ana@portatil" />
      <TextField label="Cuenta en el otro equipo (opcional)" value={form.remote} onChange={(remote) => patch({ remote })} placeholder="Vacío: la principal" />
    </>
  );
}

export function StepTransport({ form, patch, out, target, op, hasKey }: Props) {
  const bridge = useBridge();
  const p1 = useRef<HTMLInputElement>(null);
  const p2 = useRef<HTMLInputElement>(null);
  const [mismatch, setMismatch] = useState(false);
  const { tool, account, mode } = target;
  const submit = () => {
    if (form.via === "ssh") return void op.run((b) => b.StartAuthSend(tool, account, form.host.trim(), form.remote.trim(), mode));
    const a = takeSecret(p1);
    const b = takeSecret(p2);
    setMismatch(a !== b);
    if (a === b) void op.run((br) => br.StartAuthExport(tool, account, mode, out, a));
  };
  const pick = (v: string) => patch({ via: v as SendForm["via"] });
  return (
    <form className="stack" aria-label="Cómo llevarla" onSubmit={(e) => { e.preventDefault(); submit(); }}>
      {hasKey && mode === "token" && <p className="note note-ok">✓ Ya tienes una llave guardada.</p>}
      <div className="choices" role="radiogroup" aria-label="Cómo llevarla">
        <ChoiceCard name="via" value="file" checked={form.via === "file"} onSelect={pick} title="Archivo cifrado (USB, correo…)" recommended>
          Se crea un archivo protegido con una frase de paso.
        </ChoiceCard>
        <ChoiceCard name="via" value="ssh" checked={form.via === "ssh"} onSelect={pick} title="Directo por SSH">
          Se envía al otro equipo sin crear archivos. Requiere clave SSH y copysse en el otro equipo.
        </ChoiceCard>
      </div>
      {form.via === "file" ? (
        <>
          <PathField label="Dónde guardar el archivo" value={out} onChange={(o) => patch({ out: o })} pickLabel="Cambiar…"
            onPick={() => bridge.SaveFile("Guardar archivo cifrado", baseName(out))} />
          <PassphrasePair first={p1} second={p2} />
          <ErrorNote message={mismatch ? "Las dos frases de paso no coinciden." : undefined} todo="escríbelas otra vez, iguales." />
        </>
      ) : <SshFields form={form} patch={patch} />}
      <div className="actions actions-start">
        <button type="submit" className="btn btn-primary" disabled={op.state.phase !== "idle" || (form.via === "ssh" && !form.host.trim())}>
          {form.via === "file" ? "Crear archivo cifrado" : "Enviar por SSH"}
        </button>
      </div>
    </form>
  );
}
