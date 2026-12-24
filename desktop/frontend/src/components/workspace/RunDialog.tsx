import { FolderOpen } from "lucide-react";
import { useRef, useState } from "react";
import { useBridge } from "../../bridge/context";
import { errorMessage } from "../../bridge/errors";
import type { HandoffAuth, ServerRunReq } from "../../bridge/handoffTypes";
import { takeSecret } from "../../lib/secret";
import { ErrorNote } from "../ErrorNote";
import { CheckField } from "../form/CheckField";
import { PasswordField } from "../form/PasswordField";
import { Button } from "../ui/button";
import { Dialog, DialogContent, DialogFooter } from "../ui/dialog";
import { RadioCard, RadioGroup } from "../ui/radio-group";

interface Props {
  server: string;
  space: string;
  /** herramienta:id o el l-… de algo suelto. */
  chat: string;
  title: string;
  /** La cuenta de aquí donde está ("" = no está o es la principal). */
  account: string;
  /** Va con frase (algo suelto). */
  locked?: boolean;
  onRun: (req: ServerRunReq, secret: string) => void;
  onClose: () => void;
}

const REPLACE_HINT = "Solo si ya tienes allí un trabajo de este proyecto: se cierra su agente y se borra lo que no hayas traído.";

/** Con qué trabaja allí: la carpeta de su proyecto o ninguna. */
function ProjectChoice({ dir, noProject, onDir, onNone, onError }: { dir: string; noProject: boolean; onDir: (d: string) => void; onNone: (v: boolean) => void; onError: (e: string) => void }) {
  const bridge = useBridge();
  const pick = () => bridge.PickDir("Carpeta del proyecto").then((d) => { if (d) onDir(d); }, (e: unknown) => onError(errorMessage(e)));
  return (
    <div className="flex flex-col gap-2">
      <h3 className="text-[0.8125rem] font-semibold">Con qué trabaja</h3>
      <RadioGroup aria-label="Con qué trabaja" value={noProject ? "none" : "project"} onValueChange={(v) => onNone(v === "none")}>
        <RadioCard value="project" title="Con su proyecto" recommended>Se lleva el código de la carpeta que elijas; tiene que ser el proyecto de esta conversación.</RadioCard>
        <RadioCard value="none" title="Sin proyecto">Trabaja en una carpeta propia. Al traerla, lo que haya hecho queda en ~/copysse-work.</RadioCard>
      </RadioGroup>
      {!noProject && (
        <div className="flex flex-wrap items-center gap-3">
          <Button size="sm" onClick={pick}><FolderOpen aria-hidden="true" /> {dir ? "Cambiar de carpeta…" : "Elegir la carpeta…"}</Button>
          <span className="min-w-0 text-[0.8125rem] break-all text-muted-foreground">{dir || "Aún sin elegir."}</span>
        </div>
      )}
    </div>
  );
}

function AuthChoice({ value, onChange }: { value: HandoffAuth; onChange: (v: HandoffAuth) => void }) {
  return (
    <div className="flex flex-col gap-2">
      <h3 className="text-[0.8125rem] font-semibold">Tu cuenta allí</h3>
      <RadioGroup aria-label="Tu cuenta allí" value={value} onValueChange={(v) => onChange(v as HandoffAuth)}>
        <RadioCard value="auto" title="Automático" recommended>Si la cuenta del servidor ya tiene sesión, no va nada; si no, tu llave de acceso, si la tienes guardada aquí (se te preguntará).</RadioCard>
        <RadioCard value="login" title="Iniciaré sesión yo allí">No viaja nada: el agente te lo pide en su terminal.</RadioCard>
      </RadioGroup>
    </div>
  );
}

/** «Usar en el servidor» una conversación guardada en él: con qué proyecto y con qué cuenta. La frase se lee al enviar y se borra. */
export function RunDialog({ server, space, chat, title, account, locked = false, onRun, onClose }: Props) {
  const pass = useRef<HTMLInputElement>(null);
  const [project, setProject] = useState("");
  const [noProject, setNoProject] = useState(false);
  const [auth, setAuth] = useState<HandoffAuth>("auto");
  const [replace, setReplace] = useState(false);
  const [error, setError] = useState("");
  const submit = () => {
    if (!noProject && !project) return setError("Elige la carpeta del proyecto o «Sin proyecto».");
    const secret = locked ? takeSecret(pass) : "";
    if (locked && !secret) return setError("Falta su frase.");
    onRun({ server, space, chat, account, project: noProject ? "" : project, noProject, remoteAccount: "", auth, replace }, secret);
  };
  return (
    <Dialog open>
      <DialogContent title={`Usar «${title}» en ${server}`} onEscape={onClose} size="lg">
        <form id="server-run" aria-label="Usar en el servidor" className="flex flex-col gap-4" onSubmit={(e) => { e.preventDefault(); submit(); }}>
          <p className="text-[0.8125rem] text-muted-foreground">El agente la continúa en {server} aunque apagues este equipo. Luego la traes de vuelta desde Inicio.</p>
          {locked && <PasswordField label="Su frase" inputRef={pass} hint="La que se puso al subirla. copysse no la guarda." />}
          <ProjectChoice dir={project} noProject={noProject} onDir={(d) => { setProject(d); setError(""); }} onNone={(v) => { setNoProject(v); setError(""); }} onError={setError} />
          <AuthChoice value={auth} onChange={setAuth} />
          <CheckField label="Reemplazar el trabajo que haya allí" checked={replace} onChange={setReplace} hint={REPLACE_HINT} />
          <ErrorNote message={error || undefined} />
        </form>
        <DialogFooter>
          <Button onClick={onClose}>Cancelar</Button>
          <Button type="submit" form="server-run" variant="primary">Usar en el servidor…</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
