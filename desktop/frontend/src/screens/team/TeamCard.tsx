import { KeyRound, LogOut, MessageSquareShare, ShieldCheck, UserMinus, UserPlus, UsersRound } from "lucide-react";
import type { TeamEntry } from "../../bridge/teamTypes";
import { Badge } from "../../components/ui/badge";
import { Button } from "../../components/ui/button";
import { Card } from "../../components/ui/card";
import { Disclosure } from "../../components/ui/collapsible";
import { StatusDot } from "../../components/ui/status-dot";
import { conversationsText } from "../../lib/format";
import { teamStatus } from "../../lib/team";
import type { MemberMode } from "./useTeamActions";

interface Props {
  team: TeamEntry;
  busy: boolean;
  onConsent: () => void;
  onJoin: () => void;
  onChats: () => void;
  onMembers: (mode: MemberMode) => void;
  onLeave: () => void;
}

function Members({ t }: { t: TeamEntry }) {
  if (!t.joined) return <p className="text-[0.8125rem] text-muted-foreground">Su servidor está registrado en este equipo, pero aún no te has unido: necesitas la frase del grupo.</p>;
  return (
    <div className="flex flex-col gap-1.5">
      <h3 className="text-[0.8125rem] font-semibold text-muted-foreground">Miembros ({t.members.length})</h3>
      <ul aria-label={`Miembros de ${t.team}`} className="flex flex-wrap gap-1.5">
        {t.members.map((m) => <li key={m}><Badge>{m}</Badge></li>)}
      </ul>
      <p className="text-xs text-muted-foreground">Cada uno dice su nombre al unirse: es declarado, no una firma. Quién puede entrar lo decide su llave.</p>
    </div>
  );
}

function Actions({ team: t, busy, onConsent, onJoin, onChats, onLeave }: Omit<Props, "onMembers">) {
  const leave = <Button variant="ghost" disabled={busy} onClick={onLeave} aria-label={`Salir del grupo ${t.team}…`}><LogOut aria-hidden="true" /> Salir…</Button>;
  if (!t.joined) return <><Button variant="primary" disabled={busy} onClick={onJoin} aria-label={`Unirme al grupo ${t.team}…`}>Unirme…</Button>{leave}</>;
  return (
    <>
      {!t.consent && <Button variant="primary" disabled={busy} onClick={onConsent} aria-label={`Dar mi consentimiento en el grupo ${t.team}`}>
        <ShieldCheck aria-hidden="true" /> Dar mi consentimiento</Button>}
      <Button disabled={busy} onClick={onChats} aria-label={`Ver las conversaciones del grupo ${t.team}`}><MessageSquareShare aria-hidden="true" /> Ver conversaciones</Button>
      {leave}
    </>
  );
}

/** Un grupo: su estado aquí, dónde vive, sus miembros y conversaciones, lo que toca hacer (también salir) y, plegado, administrar miembros. */
export function TeamCard(props: Props) {
  const { team: t, busy, onMembers } = props;
  const status = teamStatus(t);
  return (
    <Card className="flex flex-col gap-3 px-5 py-4" aria-label={`Grupo ${t.team}`} role="region">
      <div className="flex flex-wrap items-start gap-3">
        <span className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-primary-soft text-primary-soft-foreground [&_svg]:size-5"><UsersRound aria-hidden="true" /></span>
        <div className="flex min-w-0 flex-1 basis-56 flex-col gap-0.5">
          <h2 className="text-[0.9375rem] font-semibold leading-6">{t.team}</h2>
          <p className="flex flex-wrap items-center gap-x-2 text-[0.8125rem] text-muted-foreground">
            <span className="inline-flex items-center gap-1.5"><StatusDot tone={status.tone} />{status.label}</span>
            <span>· en <code className="rounded bg-surface-muted px-1 py-0.5">{t.target || t.server}</code></span>
            {t.joined && <span>· {conversationsText(t.chats)}</span>}
          </p>
        </div>
        <div className="flex flex-wrap gap-2"><Actions {...props} /></div>
      </div>
      {t.error && <p role="alert" className="text-[0.8125rem]">No se pudo leer este grupo ahora (los demás sí): {t.error}</p>}
      {t.joined && !t.consent && <p className="text-[0.8125rem]">Para subir tus conversaciones al grupo, antes acepta que sus personas podrán leerlas enteras.</p>}
      <Members t={t} />
      <Disclosure label="Administrar miembros">
        <div className="flex flex-col gap-2">
          <p className="text-[0.8125rem] text-muted-foreground">Lo hace quien administra el servidor, con su usuario con sudo. Cada miembro entra con su llave, limitada al almacén del grupo.</p>
          <div className="flex flex-wrap gap-2">
            <Button size="sm" disabled={busy} onClick={() => onMembers("add")}><UserPlus aria-hidden="true" /> Añadir miembro…</Button>
            <Button size="sm" variant="ghost" disabled={busy} onClick={() => onMembers("remove")}><UserMinus aria-hidden="true" /> Quitar miembro…</Button>
            <Button size="sm" variant="ghost" disabled={busy} onClick={() => onMembers("list")}><KeyRound aria-hidden="true" /> Ver sus llaves…</Button>
          </div>
        </div>
      </Disclosure>
    </Card>
  );
}
