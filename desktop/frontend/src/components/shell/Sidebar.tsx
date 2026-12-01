import { cn } from "../../lib/cn";
import { Logo } from "../brand/Logo";
import type { ScreenId } from "../../screens/types";
import { NAV_ITEMS, type NavItem } from "./nav";

function Brand() {
  return (
    <div className="flex items-center gap-2.5 px-2 pb-5 pt-1 max-sm:hidden">
      <Logo variant="badge" className="size-7 shrink-0" />
      <span className="text-[15px] font-semibold tracking-[-0.01em]">copysse</span>
    </div>
  );
}

function NavButton({ item: { id, label, icon: Icon }, active, onGo }: { item: NavItem; active: boolean; onGo: (id: ScreenId) => void }) {
  return (
    <button type="button" aria-current={active ? "page" : undefined} onClick={() => onGo(id)}
      className={cn(
        "flex h-9 w-full items-center gap-2.5 rounded-md px-2.5 text-[13.5px] font-medium transition-colors focus-visible:-outline-offset-2",
        "max-sm:h-auto max-sm:flex-col max-sm:gap-1 max-sm:px-0.5 max-sm:py-1.5 max-sm:text-[10.5px] max-sm:leading-3",
        active ? "bg-primary-soft text-primary-soft-foreground" : "text-muted-foreground hover:bg-surface-muted hover:text-foreground",
      )}>
      <Icon className={cn("size-4 shrink-0 max-sm:size-4.5", active && "text-primary-text")} aria-hidden="true" />
      <span className="max-w-full truncate">{label}</span>
    </button>
  );
}

/** El menú: a la izquierda y, en una ventana estrecha, una barra abajo. La pantalla actual, resaltada (aria-current). */
export function Sidebar({ current, onGo }: { current: ScreenId; onGo: (id: ScreenId) => void }) {
  return (
    <nav aria-label="Secciones"
      className="flex w-[208px] shrink-0 flex-col border-r border-border bg-sidebar px-3 py-4 max-sm:w-full max-sm:border-r-0 max-sm:border-t max-sm:px-1.5 max-sm:py-1">
      <Brand />
      <ul className="flex flex-col gap-0.5 max-sm:grid max-sm:grid-cols-6">
        {NAV_ITEMS.map((item) => <li key={item.id}><NavButton item={item} active={current === item.id} onGo={onGo} /></li>)}
      </ul>
    </nav>
  );
}
