import { cn } from "../../lib/cn";
import { Logo } from "../brand/Logo";
import type { ScreenId } from "../../screens/types";
import { NAV_ITEMS, type NavItem } from "./nav";

function Brand() {
  return (
    <div className="flex items-center gap-2.5 px-2 pb-5 pt-1 max-lg:justify-center max-lg:px-0 max-sm:hidden">
      <Logo variant="badge" className="size-7 shrink-0" />
      <span className="text-[0.9375rem] font-semibold tracking-[-0.01em] max-lg:sr-only">copysse</span>
    </div>
  );
}

function NavButton({ item: { id, label, icon: Icon }, active, onGo }: { item: NavItem; active: boolean; onGo: (id: ScreenId) => void }) {
  return (
    <button type="button" title={label} aria-current={active ? "page" : undefined} onClick={() => onGo(id)}
      className={cn(
        "flex h-9 w-full items-center gap-2.5 rounded-md px-2.5 text-[0.84375rem] font-medium transition-colors focus-visible:-outline-offset-2",
        "max-lg:h-10 max-lg:justify-center max-lg:px-0 max-lg:[&_svg]:size-5 max-sm:h-auto max-sm:flex-col max-sm:[&_svg]:size-4.5 max-sm:gap-1 max-sm:px-0.5 max-sm:py-1.5 max-sm:text-[0.65625rem] max-sm:leading-3",
        active ? "bg-primary-soft text-primary-soft-foreground" : "text-muted-foreground hover:bg-surface-muted hover:text-foreground",
      )}>
      <Icon className={cn("size-4 shrink-0", active && "text-primary-text")} aria-hidden="true" />
      <span className="max-w-full truncate max-lg:sr-only max-sm:not-sr-only max-sm:truncate">{label}</span>
    </button>
  );
}

/** El menú: a la izquierda (más ancho en una ventana grande; solo iconos en una mediana) y, en una estrecha, una barra abajo. La pantalla actual, resaltada (aria-current). */
export function Sidebar({ current, onGo }: { current: ScreenId; onGo: (id: ScreenId) => void }) {
  return (
    <nav aria-label="Secciones"
      className="flex w-[clamp(13rem,8rem+5vw,18rem)] shrink-0 flex-col border-r border-border bg-sidebar px-3 py-4 max-lg:w-16 max-sm:w-full max-sm:border-r-0 max-sm:border-t max-sm:px-1.5 max-sm:py-1">
      <Brand />
      <ul className="flex flex-col gap-0.5 max-sm:grid max-sm:grid-cols-6">
        {NAV_ITEMS.map((item) => <li key={item.id}><NavButton item={item} active={current === item.id} onGo={onGo} /></li>)}
      </ul>
    </nav>
  );
}
