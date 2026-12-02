import { cn } from "../../lib/cn";
import { Logo } from "../brand/Logo";
import type { ScreenId } from "../../screens/types";
import { NAV_ITEMS, SETTINGS_ITEM, type NavItem } from "./nav";

function Brand() {
  return (
    <div className="flex items-center gap-2.5 px-2 pb-5 pt-1 max-lg:justify-center max-lg:px-0 max-sm:hidden xl:gap-3 xl:px-3 xl:pb-6">
      <Logo variant="badge" className="size-7 shrink-0 xl:size-8" />
      <span className="text-[0.9375rem] font-semibold tracking-[-0.01em] max-lg:sr-only xl:text-base">copysse</span>
    </div>
  );
}

// Más alto y con letra e icono algo mayores en una ventana grande (xl: ≥ 1280 px); en una mediana, solo el icono; en una
// estrecha, icono y nombre en pequeño, en la barra de abajo.
const ITEM = [
  "flex h-9 w-full items-center gap-2.5 rounded-md px-2.5 text-[0.875rem] font-medium transition-colors focus-visible:-outline-offset-2 [&_svg]:size-4",
  "xl:h-10 xl:gap-3 xl:px-3 xl:text-[0.9375rem] xl:[&_svg]:size-[1.125rem]",
  "max-lg:h-10 max-lg:justify-center max-lg:px-0 max-lg:[&_svg]:size-5",
  "max-sm:h-auto max-sm:flex-col max-sm:[&_svg]:size-4.5 max-sm:gap-1 max-sm:px-0.5 max-sm:py-1.5 max-sm:text-[0.65625rem] max-sm:leading-3",
].join(" ");

function NavButton({ item: { id, label, icon: Icon }, active, onGo }: { item: NavItem; active: boolean; onGo: (id: ScreenId) => void }) {
  return (
    <button type="button" title={label} aria-current={active ? "page" : undefined} onClick={() => onGo(id)}
      className={cn(ITEM, active ? "bg-primary-soft text-primary-soft-foreground" : "text-muted-foreground hover:bg-surface-muted hover:text-foreground")}>
      <Icon className={cn("shrink-0", active && "text-primary-text")} aria-hidden="true" />
      <span className="max-w-full truncate max-lg:sr-only max-sm:not-sr-only max-sm:truncate">{label}</span>
    </button>
  );
}

/**
 * El menú: a la izquierda (más ancho en una ventana grande; solo iconos en una mediana) y, en una estrecha, una barra
 * abajo. Las seis tareas y, aparte y al final, Ajustes. La pantalla actual, resaltada (aria-current).
 */
export function Sidebar({ current, onGo }: { current: ScreenId; onGo: (id: ScreenId) => void }) {
  return (
    <nav aria-label="Secciones"
      className="flex w-[clamp(14rem,8rem+6.5vw,20rem)] shrink-0 flex-col border-r border-border bg-sidebar px-3 py-4 max-lg:w-16 max-sm:w-full max-sm:flex-row max-sm:border-r-0 max-sm:border-t max-sm:px-1.5 max-sm:py-1 xl:px-4 xl:py-5">
      <Brand />
      <ul className="flex flex-col gap-0.5 max-sm:grid max-sm:min-w-0 max-sm:flex-[6] max-sm:grid-cols-6 xl:gap-1">
        {NAV_ITEMS.map((item) => <li key={item.id}><NavButton item={item} active={current === item.id} onGo={onGo} /></li>)}
      </ul>
      <div className="mt-auto border-t border-border pt-3 max-sm:mt-0 max-sm:min-w-0 max-sm:flex-1 max-sm:border-t-0 max-sm:pt-0">
        <NavButton item={SETTINGS_ITEM} active={current === SETTINGS_ITEM.id} onGo={onGo} />
      </div>
    </nav>
  );
}
