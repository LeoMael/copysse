import { ArrowLeftRight, CircleCheck, TriangleAlert } from "lucide-react";
import { useChecks } from "../../hooks/queries";
import { isProblem, problemSummary } from "../../lib/checks";
import { cn } from "../../lib/cn";
import type { ScreenId } from "../../screens/types";
import { NAV_GROUPS } from "./nav";

function Brand() {
  return (
    <div className="flex items-center gap-2.5 px-2 pb-4 pt-1">
      <span className="flex size-7 items-center justify-center rounded-lg bg-primary text-primary-foreground shadow-sm">
        <ArrowLeftRight className="size-4" aria-hidden="true" />
      </span>
      <span className="text-[15px] font-semibold tracking-[-0.01em]">copysse</span>
    </div>
  );
}

/** Estado del diagnóstico al pie de la barra (de la caché: no pide nada nuevo al navegar). */
function HealthPill({ onGo }: { onGo: () => void }) {
  const checks = useChecks().data;
  if (!checks) return null;
  const bad = checks.some(isProblem);
  return (
    <button type="button" onClick={onGo} aria-label={`Diagnóstico: ${problemSummary(checks)}`}
      className="flex w-full items-center gap-2 rounded-md px-2.5 py-2 text-left text-[12.5px] text-muted-foreground hover:bg-surface-muted hover:text-foreground">
      {bad ? <TriangleAlert className="size-3.5 text-warning" aria-hidden="true" /> : <CircleCheck className="size-3.5 text-success" aria-hidden="true" />}
      {problemSummary(checks)}
    </button>
  );
}

export function Sidebar({ current, onGo }: { current: ScreenId; onGo: (id: ScreenId) => void }) {
  return (
    <nav className="flex w-[232px] shrink-0 flex-col border-r border-border bg-sidebar px-3 py-4" aria-label="Secciones">
      <Brand />
      <div className="flex flex-1 flex-col gap-5 overflow-y-auto">
        {NAV_GROUPS.map((g) => (
          <div key={g.label ?? "main"} className="flex flex-col gap-0.5">
            {g.label && <p className="px-2.5 pb-1 text-[11px] font-semibold uppercase tracking-[0.06em] text-muted-foreground/80">{g.label}</p>}
            <ul className="flex flex-col gap-0.5">
              {g.items.map(({ id, label, icon: Icon }) => {
                const active = current === id;
                return (
                  <li key={id}>
                    <button type="button" aria-current={active ? "page" : undefined} onClick={() => onGo(id)}
                      className={cn(
                        "flex h-8 w-full items-center gap-2.5 rounded-md px-2.5 text-[13px] font-medium transition-colors",
                        active ? "bg-surface text-foreground shadow-xs ring-1 ring-border" : "text-muted-foreground hover:bg-surface-muted hover:text-foreground",
                      )}>
                      <Icon className={cn("size-4", active && "text-primary")} aria-hidden="true" />
                      {label}
                    </button>
                  </li>
                );
              })}
            </ul>
          </div>
        ))}
      </div>
      <HealthPill onGo={() => onGo("doctor")} />
    </nav>
  );
}
