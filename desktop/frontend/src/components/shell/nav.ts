import { ArrowDownToLine, ArrowUpFromLine, FolderCog, House, Laptop, Server, Settings, type LucideIcon } from "lucide-react";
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

/** Ajustes (tema, tamaño del texto, densidad y Acerca de): no es una tarea, así que va aparte, abajo del todo. */
export const SETTINGS_ITEM: NavItem = { id: "settings", label: "Ajustes", icon: Settings };

/** Lo que dice la barra superior de cada pantalla. */
export function navItem(id: ScreenId): NavItem | undefined {
  return id === SETTINGS_ITEM.id ? SETTINGS_ITEM : NAV_ITEMS.find((n) => n.id === id);
}
