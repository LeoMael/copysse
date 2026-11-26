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
import type { MemberAsk } from "./useTeamActions";

interface Props {
  ask: MemberAsk;
  onSubmit: (req: ServerSetupReq) => void;
  onClose: () => void;
}

function problemOf(admin: string, member: string, key: string, remove: boolean): string {
  if (!validTarget(admin)) return "Escribe el administrador como usuario@equipo.";
  if (!validMemberLabel(member)) return "El nombre de su llave: minúsculas, números y guiones (por ejemplo, ana).";
  if (!remove && !key) return "Elige su llave pública (el archivo .pub que te pasó).";
  return "";
}

function KeyPicker({ path, onPick }: { path: string; onPick: () => void }) {
  return (
    <div className="flex items-center gap-3 rounded-md border border-border px-3 py-2">
      {path ? <PathText path={path} /> : <span className="flex-1 text-[13px] text-muted-foreground">Su llave pública ssh (.pub): nunca la privada.</span>}
      <Button size="sm" onClick={onPick}><KeyRound aria-hidden="true" /> {path ? "Elegir otra…" : "Elegir su llave pública…"}</Button>
    </div>
  );
}

/**
 * Añadir o quitar a alguien de un grupo: el administrador del servidor (copysse lo usa una vez), el nombre de su llave
 * y, al añadir, su llave pública. La orden como root y la confirmación de peligro llegan después.
 */
export function MemberDialog({ ask, onSubmit, onClose }: Props) {
  const bridge = useBridge();
  const remove = ask.mode === "remove";
  const team = ask.team.team;
  const [admin, setAdmin] = useState("");
  const [member, setMember] = useState("");
  const [key, setKey] = useState("");
  const [tried, setTried] = useState(false);
  const problem = problemOf(admin, member.trim(), key, remove);
  const pick = () => { bridge.PickFile("Llave pública del miembro", "*.pub").then((p) => p && setKey(p), () => {}); };
  const submit = () => {
    setTried(true);
    if (problem) return;
    const m = member.trim();
    onSubmit({ ...PERSONAL_SETUP, admin: admin.trim(), team, member: remove ? "" : m, memberKey: remove ? "" : key, removeMember: remove ? m : "" });
  };
  return (
    <Dialog open>
      <DialogContent title={remove ? `Quitar a alguien del grupo ${team}` : `Añadir a alguien al grupo ${team}`} onEscape={onClose}
        description="Lo hace quien administra el servidor: copysse se conecta una vez como administrador y añade o quita su llave.">
        <TextField label="Administrador del servidor (usuario@equipo)" value={admin} onChange={setAdmin}
          placeholder={`root@${hostOf(ask.team.target) || "vps.example.com"}`} hint="Un usuario con sudo, o root. No se guarda." />
        <TextField label="Nombre de su llave" value={member} onChange={setMember} placeholder="ana"
          hint={remove ? "El nombre con el que se añadió su llave." : "Minúsculas, números y guiones: así se llamará su llave en el servidor."} />
        {!remove && <KeyPicker path={key} onPick={pick} />}
        {remove && (
          <Callout tone="warn">Ya no podrá entrar en el servidor del grupo y se cortan sus sesiones abiertas. Lo que ya trajo sigue en su equipo, y su
            nombre sigue en la lista de miembros (es lo que cada uno declaró al unirse).</Callout>
        )}
        {tried && problem && <p role="alert" className="text-[13px] text-danger">{problem}</p>}
        <DialogFooter>
          <Button onClick={onClose} data-autofocus>Cancelar</Button>
          <Button variant="primary" onClick={submit}>{remove ? "Quitar su llave…" : "Añadir su llave…"}</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
