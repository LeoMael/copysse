import { Download, FileInput, House, KeyRound, MessagesSquare, Stethoscope, Upload, Users, type LucideIcon } from "lucide-react";
import type { ScreenId } from "../screens/types";

export const NAV_ITEMS: { id: ScreenId; label: string; icon: LucideIcon }[] = [
  { id: "home", label: "Inicio", icon: House },
  { id: "importFile", label: "Importar archivo", icon: FileInput },
  { id: "sendAccount", label: "Llevar mi cuenta", icon: KeyRound },
  { id: "receiveAccount", label: "Traer mi cuenta", icon: Download },
  { id: "sendChats", label: "Llevar conversaciones", icon: Upload },
  { id: "receiveChats", label: "Traer conversaciones", icon: MessagesSquare },
  { id: "accounts", label: "Mis cuentas", icon: Users },
  { id: "doctor", label: "Diagnóstico", icon: Stethoscope },
];

export function Sidebar({ current, onGo }: { current: ScreenId; onGo: (id: ScreenId) => void }) {
  return (
    <nav className="sidebar" aria-label="Secciones">
      <div className="brand">copysse</div>
      <ul>
        {NAV_ITEMS.map(({ id, label, icon: Icon }) => (
          <li key={id}>
            <button type="button" className="nav-item" aria-current={current === id ? "page" : undefined} onClick={() => onGo(id)}>
              <Icon size={18} aria-hidden="true" />
              {label}
            </button>
          </li>
        ))}
      </ul>
    </nav>
  );
}
