import { ArrowLeftRight } from "lucide-react";
import { cn } from "../../lib/cn";
import type { ScreenId } from "../../screens/types";
import { NAV_GROUPS, type NavItem } from "./nav";

function Brand() {
  return (
    <div className="flex items-center gap-2.5 px-2 pb-5 pt-1">
      <span className="flex size-7 items-center justify-center rounded-lg bg-primary text-primary-foreground shadow-sm">
        <ArrowLeftRight className="size-4" aria-hidden="true" />
      </span>
      <span className="text-[15px] font-semibold tracking-[-0.01em]">copysse</span>
    </div>
  );
}

function NavButton({ item: { id, label, icon: Icon }, active, onGo }: { item: NavItem; active: boolean; onGo: (id: ScreenId) => void }) {
  return (
    <button type="button" aria-current={active ? "page" : undefined} onClick={() => onGo(id)}
      className={cn(
        "flex h-8 w-full items-center gap-2.5 rounded-md px-2.5 text-[13px] font-medium transition-colors focus-visible:-outline-offset-2",
        active ? "bg-primary-soft text-primary-soft-foreground" : "text-muted-foreground hover:bg-surface-muted hover:text-foreground",
      )}>
      <Icon className={cn("size-4 shrink-0", active && "text-primary-text")} aria-hidden="true" />
      <span className="truncate">{label}</span>
    </button>
  );
}

/** Navegación por tareas, en grupos con título; la pantalla actual, resaltada (aria-current). */
export function Sidebar({ current, onGo }: { current: ScreenId; onGo: (id: ScreenId) => void }) {
  return (
    <nav className="flex w-[224px] shrink-0 flex-col border-r border-border bg-sidebar px-3 py-4" aria-label="Secciones">
      <Brand />
      <div className="flex flex-1 flex-col overflow-y-auto">
        {NAV_GROUPS.map((g) => (
          <div key={g.label ?? "main"} className="flex flex-col gap-1 border-border not-first:mt-4 not-first:border-t not-first:pt-4">
            {g.label && <p className="px-2.5 pb-0.5 text-[11px] font-semibold uppercase tracking-[0.06em] text-muted-foreground/80">{g.label}</p>}
            <ul className="flex flex-col gap-0.5">
              {g.items.map((item) => <li key={item.id}><NavButton item={item} active={current === item.id} onGo={onGo} /></li>)}
            </ul>
          </div>
        ))}
      </div>
    </nav>
  );
}
