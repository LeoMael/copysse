import { Gauge, LoaderCircle, RefreshCw } from "lucide-react";
import type { AccountUsage } from "../../bridge/usageTypes";
import { useLiveUsage, useLiveUsageMode } from "../../hooks/useLiveUsage";
import { useNow } from "../../hooks/useNow";
import { cn } from "../../lib/cn";
import { formatRelative } from "../../lib/format";
import { Button } from "../ui/button";
import { UsageMeters } from "./UsageMeters";

interface Props {
  usage: AccountUsage | undefined;
  /** La cuenta, para los botones (lector de pantalla): «agy2 · ana@x.es». */
  who: string;
  className?: string;
}

/**
 * Lo que le queda a una cuenta. Si su herramienta lo apunta en disco, las barras; si hay que preguntárselo (Antigravity),
 * «Consultar ahora» o, si en Ajustes se eligió «Automático», la respuesta sin pulsar nada.
 */
export function AccountUsageView({ usage, who, className }: Props) {
  if (usage?.state === "live") return <LiveUsageView usage={usage} who={who} className={className} />;
  return <UsageMeters usage={usage} className={className} />;
}

function LiveUsageView({ usage, who, className }: Props & { usage: AccountUsage }) {
  const [mode] = useLiveUsageMode();
  const live = useLiveUsage(usage.tool, usage.name, mode);
  const now = useNow();
  const row = "flex flex-wrap items-center gap-x-3 gap-y-1.5 text-xs";
  if (!live.asked) {
    return (
      <div className={cn(row, className)}>
        <span className="text-muted-foreground">No lo apunta: se le pregunta, sin gastar cuota ni dejar nada.</span>
        <Button size="sm" variant="secondary" onClick={live.ask} aria-label={`Consultar lo que le queda a ${who}`}>
          <Gauge aria-hidden="true" /> Consultar ahora
        </Button>
      </div>
    );
  }
  if (!live.data && !live.error) {
    return (
      <p role="status" className={cn(row, "text-muted-foreground", className)}>
        <LoaderCircle className="size-3.5 animate-spin" aria-hidden="true" /> Preguntando lo que queda…
      </p>
    );
  }
  const again = (
    <Button size="sm" variant="link" onClick={live.ask} disabled={live.fetching} aria-label={`Volver a consultar lo que le queda a ${who}`}>
      <RefreshCw aria-hidden="true" className={cn(live.fetching && "animate-spin")} /> {live.fetching ? "Preguntando…" : "Volver a consultar"}
    </Button>
  );
  if (!live.data) {
    return (
      <div className={cn(row, className)}>
        <span className="text-danger">No se pudo preguntar: {live.error}</span>
        {again}
      </div>
    );
  }
  return (
    <div className={cn("flex min-w-0 flex-col gap-1", className)}>
      <UsageMeters usage={live.data} hideReadAt />
      <div className={cn(row, "text-[0.71875rem] text-muted-foreground")}>
        {live.data.readAt && <span>Preguntado {formatRelative(live.data.readAt, now)}</span>}
        {again}
      </div>
    </div>
  );
}
