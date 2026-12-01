import { useChecks } from "../../hooks/queries";
import { checksStatus } from "../../lib/checks";
import { cn } from "../../lib/cn";
import { LevelIcon } from "../lines/LevelIcon";

/** Estado del diagnóstico ("Todo bien" / "3 avisos") como botón que lleva a Este equipo (de la caché). */
export function HealthButton({ onGo }: { onGo: () => void }) {
  const checks = useChecks().data;
  if (!checks) return null;
  const { label: summary, tone } = checksStatus(checks);
  const bad = tone === "warn";
  return (
    <button type="button" onClick={onGo} aria-label={`Diagnóstico: ${summary}`}
      className={cn("inline-flex h-8 items-center gap-2 rounded-full border px-3 text-[0.78125rem] font-medium transition-colors",
        "focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring",
        bad ? "border-warning/30 bg-warning-soft text-warning-foreground hover:border-warning/60"
          : "border-border bg-surface text-muted-foreground hover:bg-surface-muted hover:text-foreground")}>
      <LevelIcon kind={bad ? "warn" : "ok"} decorative className="size-3.5" />
      {summary}
    </button>
  );
}
