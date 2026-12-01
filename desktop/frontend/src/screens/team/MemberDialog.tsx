import { KeyRound } from "lucide-react";
import { useState } from "react";
import { useBridge } from "../../bridge/context";
import type { ServerSetupReq } from "../../bridge/serverTypes";
import { Callout } from "../../components/Callout";
import { PathText } from "../../components/flow/PathText";
import { TextField } from "../../components/form/TextField";
import { Button } from "../../components/ui/button";
import { Dialog, DialogContent, DialogFooter } from "../../components/ui/dialog";
import { hostOf, PERSONAL_SETUP, validTarget } from "../../lib/server";
import { validMemberLabel } from "../../lib/team";
import type { KnownKeys, MemberAsk, MemberMode } from "./useTeamActions";

interface Props {
  ask: MemberAsk;
  /** Las llaves de este grupo que ya se vieron aquí («Ver sus llaves»): para elegir a quién quitar. */
  known?: KnownKeys;
  onSubmit: (req: ServerSetupReq, mode: MemberMode) => void;
  onClose: () => void;
}

const TITLE: Record<MemberMode, (team: string) => string> = {
  add: (t) => `Añadir a alguien al grupo ${t}`,
  remove: (t) => `Quitar a alguien del grupo ${t}`,
  list: (t) => `Ver las llaves del grupo ${t}`,
};
const ABOUT: Record<MemberMode, string> = {
  add: "Lo hace quien administra el servidor: copysse se conecta una vez como administrador y añade su llave.",
  remove: "Lo hace quien administra el servidor: copysse se conecta una vez como administrador y quita su llave.",
  list: "Lo hace quien administra el servidor: copysse se conecta una vez como administrador y lee quién tiene llave, sin cambiar nada.",
};
const SUBMIT: Record<MemberMode, string> = { add: "Añadir su llave…", remove: "Quitar su llave…", list: "Ver las llaves…" };

function problemOf(admin: string, member: string, key: string, mode: MemberMode): string {
  if (!validTarget(admin)) return "Escribe el administrador como usuario@equipo.";
  if (mode === "list") return "";
  if (!validMemberLabel(member)) return "El nombre de su llave: minúsculas, números y guiones (por ejemplo, ana).";
  if (mode === "add" && !key) return "Elige su llave pública (el archivo .pub que te pasó).";
  return "";
}

function KeyPicker({ path, onPick }: { path: string; onPick: () => void }) {
  return (
    <div className="flex items-center gap-3 rounded-md border border-border px-3 py-2">
      {path ? <PathText path={path} /> : <span className="flex-1 text-[0.8125rem] text-muted-foreground">Su llave pública ssh (.pub): nunca la privada.</span>}
      <Button size="sm" onClick={onPick}><KeyRound aria-hidden="true" /> {path ? "Elegir otra…" : "Elegir su llave pública…"}</Button>
    </div>
  );
}

/** Las llaves que se vieron en el servidor: pulsar una la elige para quitarla. */
function KnownLabels({ labels, onPick }: { labels: string[]; onPick: (label: string) => void }) {
  if (labels.length === 0) return <p className="text-[0.8125rem] text-muted-foreground">El grupo no tenía ninguna llave la última vez que las viste.</p>;
  return (
    <div className="flex flex-col gap-1.5">
      <p className="text-[0.8125rem] text-muted-foreground">Llaves que tiene el grupo en el servidor:</p>
      <ul aria-label="Llaves del grupo" className="flex flex-wrap gap-1.5">
        {labels.map((l) => <li key={l}><Button size="sm" variant="ghost" onClick={() => onPick(l)} aria-label={`Elegir la llave ${l}`}>{l}</Button></li>)}
      </ul>
    </div>
  );
}

function RemoveNote() {
  return (
    <Callout tone="warn">Ya no podrá entrar en el servidor del grupo y se cortan sus sesiones abiertas. Lo que ya trajo sigue en su equipo.
      Si este equipo está en el grupo, su nombre también sale de la lista de miembros.</Callout>
  );
}

/**
 * Añadir o quitar a alguien de un grupo, o ver quién tiene llave: el administrador del servidor (copysse lo usa una vez) y,
 * al añadir o quitar, el nombre de su llave y, al añadir, su llave pública. La orden como root y la confirmación de
 * peligro llegan después; ver las llaves no cambia nada.
 */
export function MemberDialog({ ask, known, onSubmit, onClose }: Props) {
  const bridge = useBridge();
  const { mode } = ask;
  const team = ask.team.team;
  const [admin, setAdmin] = useState(known?.admin ?? "");
  const [member, setMember] = useState("");
  const [key, setKey] = useState("");
  const [tried, setTried] = useState(false);
  const problem = problemOf(admin, member.trim(), key, mode);
  const pick = () => { bridge.PickFile("Llave pública del miembro", "*.pub").then((p) => p && setKey(p), () => {}); };
  const submit = () => {
    setTried(true);
    if (problem) return;
    const m = mode === "list" ? "" : member.trim();
    onSubmit({ ...PERSONAL_SETUP, admin: admin.trim(), team, member: mode === "add" ? m : "", memberKey: mode === "add" ? key : "",
      removeMember: mode === "remove" ? m : "" }, mode);
  };
  return (
    <Dialog open>
      <DialogContent title={TITLE[mode](team)} onEscape={onClose} description={ABOUT[mode]}>
        <TextField label="Administrador del servidor (usuario@equipo)" value={admin} onChange={setAdmin}
          placeholder={`root@${hostOf(ask.team.target) || "vps.example.com"}`} hint="Un usuario con sudo, o root. No se guarda." />
        {mode !== "list" && <TextField label="Nombre de su llave" value={member} onChange={setMember} placeholder="ana"
          hint={mode === "remove" ? "El nombre con el que se añadió su llave." : "Minúsculas, números y guiones: así se llamará su llave en el servidor."} />}
        {mode === "add" && <KeyPicker path={key} onPick={pick} />}
        {mode === "remove" && known && <KnownLabels labels={known.labels} onPick={setMember} />}
        {mode === "remove" && <RemoveNote />}
        {tried && problem && <p role="alert" className="text-[0.8125rem] text-danger">{problem}</p>}
        <DialogFooter>
          <Button onClick={onClose} data-autofocus>Cancelar</Button>
          <Button variant="primary" onClick={submit}>{SUBMIT[mode]}</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
