import { ArrowDownToLine, CloudCog, KeyRound, MessageSquareShare, MonitorUp } from "lucide-react";
import { TaskCard } from "../home/TaskCard";
import type { Navigate } from "../types";

/** Lo que se hace con el servidor, cada cosa en su pantalla (con el servidor ya elegido). */
export function ServerTasks({ onNavigate }: { onNavigate: Navigate }) {
  const tasks = [
    { key: "content", icon: CloudCog, title: "Lo que hay en tu servidor", desc: "El trabajo que sigue allí y las conversaciones guardadas",
      go: () => onNavigate({ screen: "serverContent" }) },
    { key: "chats", icon: MessageSquareShare, title: "Conversaciones en tu servidor", desc: "Sube tus chats o tráelos para seguirlos aquí",
      go: () => onNavigate({ screen: "hubChats" }) },
    { key: "send", icon: KeyRound, title: "Compartir mi sesión por el servidor", desc: "Para usar tu cuenta en otro equipo sin archivo",
      go: () => onNavigate({ screen: "sendAccount", via: "server" }) },
    { key: "receive", icon: ArrowDownToLine, title: "Traer mi cuenta desde el servidor", desc: "La sesión que dejaste allí desde otro equipo",
      go: () => onNavigate({ screen: "receiveAccount", via: "server" }) },
    { key: "handoff", icon: MonitorUp, title: "Pasar el trabajo al servidor", desc: "El agente sigue allí aunque apagues este equipo",
      go: () => onNavigate({ screen: "handoff" }) },
  ];
  return (
    <section aria-label="Qué puedes hacer" className="@container flex flex-col gap-3">
      <h2 className="text-[13px] font-semibold text-muted-foreground">Qué puedes hacer</h2>
      <ul className="grid gap-3 @3xl:grid-cols-2">
        {tasks.map((t) => <li key={t.key}><TaskCard icon={t.icon} title={t.title} desc={t.desc} onClick={t.go} /></li>)}
      </ul>
    </section>
  );
}
