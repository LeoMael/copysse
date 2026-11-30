import { ArrowDownToLine, ArrowUpFromLine, CloudCog, FileInput, House, KeyRound, MessageSquareShare, MessagesSquare, MonitorUp, Server, Stethoscope, Users,
  UsersRound, Wrench, type LucideIcon } from "lucide-react";
import type { ScreenId } from "../../screens/types";

export interface NavItem {
  id: ScreenId;
  label: string;
  icon: LucideIcon;
}

export const NAV_GROUPS: { label: string | null; items: NavItem[] }[] = [
  { label: null, items: [
    { id: "home", label: "Inicio", icon: House },
    { id: "importFile", label: "Importar archivo", icon: FileInput },
  ] },
  { label: "Entre equipos", items: [
    { id: "sendAccount", label: "Llevar mi cuenta", icon: KeyRound },
    { id: "receiveAccount", label: "Traer mi cuenta", icon: ArrowDownToLine },
    { id: "sendChats", label: "Llevar conversaciones", icon: ArrowUpFromLine },
    { id: "receiveChats", label: "Traer conversaciones", icon: MessagesSquare },
  ] },
  { label: "Este equipo", items: [
    { id: "accounts", label: "Mis cuentas", icon: Users },
    { id: "doctor", label: "Diagnóstico", icon: Stethoscope },
    { id: "setup", label: "Preparar este equipo", icon: Wrench },
  ] },
  { label: "Tu servidor", items: [
    { id: "server", label: "Mi servidor", icon: Server },
    { id: "serverContent", label: "En tu servidor", icon: CloudCog },
    { id: "hubChats", label: "Conversaciones en tu servidor", icon: MessageSquareShare },
    { id: "team", label: "Grupo", icon: UsersRound },
    { id: "handoff", label: "Pasar el trabajo", icon: MonitorUp },
  ] },
];

export const NAV_ITEMS: NavItem[] = NAV_GROUPS.flatMap((g) => g.items);
