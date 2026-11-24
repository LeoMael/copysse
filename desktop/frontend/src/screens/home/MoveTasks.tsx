import { ArrowDownToLine, ArrowUpFromLine, KeyRound, MessagesSquare, type LucideIcon } from "lucide-react";
import type { Caps } from "../../bridge/types";
import { useTools } from "../../hooks/queries";
import { listText } from "../../lib/format";
import { namesWith } from "../../lib/tools";
import type { Navigate, ScreenId } from "../types";
import { TaskCard } from "./TaskCard";

interface Task {
  screen: ScreenId;
  icon: LucideIcon;
  title: string;
  desc: string;
  /** Solo se puede si alguna herramienta detectada tiene esta capacidad. */
  cap: keyof Caps;
}

function tasks(authNames: string): Task[] {
  return [
    { screen: "sendAccount", icon: KeyRound, title: "Llevar mi cuenta a otro equipo", desc: `Para usar ${authNames} en otro PC`, cap: "auth" },
    { screen: "sendChats", icon: ArrowUpFromLine, title: "Llevar conversaciones a otro equipo", desc: "Para continuar un chat en otro PC", cap: "export" },
    { screen: "receiveAccount", icon: ArrowDownToLine, title: "Traer mi cuenta a este equipo", desc: "Tienes un archivo de cuenta de otro equipo", cap: "auth" },
    { screen: "receiveChats", icon: MessagesSquare, title: "Traer conversaciones a este equipo", desc: "Tienes un archivo de conversaciones", cap: "import" },
  ];
}

/** Las cuatro tareas entre equipos, lo más frecuente de la app. */
export function MoveTasks({ onNavigate }: { onNavigate: Navigate }) {
  const tools = useTools().data;
  const authNames = listText(tools ? namesWith(tools, "auth") : []) || "tus herramientas";
  return (
    <ul className="@container grid gap-3 sm:grid-cols-2">
      {tasks(authNames).map((t) => {
        // Mientras se cargan las herramientas no se desactiva nada (no parpadea).
        const off = !!tools && namesWith(tools, t.cap).length === 0;
        return (
          <li key={t.screen}>
            <TaskCard icon={t.icon} title={t.title} desc={off ? "Ninguna herramienta de este equipo lo permite" : t.desc} disabled={off}
              onClick={() => onNavigate({ screen: t.screen })} />
          </li>
        );
      })}
    </ul>
  );
}
