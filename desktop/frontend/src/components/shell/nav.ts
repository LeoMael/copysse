import { ArrowDownToLine, ArrowUpFromLine, FolderCog, House, Laptop, Server, type LucideIcon } from "lucide-react";
import type { ScreenId } from "../../screens/types";

export interface NavItem {
  id: ScreenId;
  label: string;
  icon: LucideIcon;
}

/** El menú entero: seis pantallas. Lo demás son pestañas o acciones dentro de ellas. */
export const NAV_ITEMS: NavItem[] = [
  { id: "home", label: "Inicio", icon: House },
  { id: "manage", label: "Gestión", icon: FolderCog },
  { id: "send", label: "Llevar", icon: ArrowUpFromLine },
  { id: "receive", label: "Traer", icon: ArrowDownToLine },
  { id: "server", label: "Servidor", icon: Server },
  { id: "device", label: "Este equipo", icon: Laptop },
];
