import { Gauge, LoaderCircle, RefreshCw } from "lucide-react";
import type { AccountUsage } from "../../bridge/usageTypes";
import { useLiveUsage, useLiveUsageMode, type LiveUsage } from "../../hooks/useLiveUsage";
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

const ROW = "flex flex-wrap items-center gap-x-3 gap-y-1.5 text-xs";
const NOTE = "text-[0.71875rem] text-muted-foreground";
const STACK = "flex min-w-0 flex-col gap-1";

/**
 * Lo que le queda a una cuenta. Si su herramienta lo apunta en disco, las barras; si además se le puede preguntar (Claude,
 * Codex), «Consultar ahora» para saber lo real, porque lo apuntado puede ir atrasado. Si hay que preguntárselo
 * (Antigravity), «Consultar ahora» o, si en Ajustes se eligió «Automático», la respuesta sin pulsar nada.
 */
export function AccountUsageView({ usage, who, className }: Props) {
  if (usage && (usage.state === "live" || (usage.canProbe && usage.state !== "unsupported"))) {
    return <LiveUsageView usage={usage} who={who} className={className} />;
  }
  return <UsageMeters usage={usage} className={className} />;
}

function LiveUsageView({ usage, who, className }: Props & { usage: AccountUsage }) {
  const [mode] = useLiveUsageMode();
  const live = useLiveUsage(usage.tool, usage.name, mode);
  // Lo que apuntó en disco (Claude, Codex): se enseña hasta tener lo de ahora o si preguntar falla.
  const disk = usage.state !== "live" ? usage : undefined;
  if (!live.asked) return <NotAsked disk={disk} live={live} who={who} className={className} />;
  if (!live.data && !live.error) {
    return (
      <div className={cn(STACK, className)}>
        {disk && <UsageMeters usage={disk} className="opacity-60" />}
        <p role="status" className={cn(ROW, "text-muted-foreground")}>
          <LoaderCircle className="size-3.5 animate-spin" aria-hidden="true" /> Preguntando lo que queda…
        </p>
      </div>
    );
  }
  if (!live.data) {
    return (
      <div className={cn(STACK, className)}>
        {disk && <UsageMeters usage={disk} />}
        <div className={ROW}>
          <span className="text-danger">No se pudo preguntar: {live.error}{disk && " Lo de arriba es lo último apuntado."}</span>
          <AskAgain live={live} who={who} />
        </div>
      </div>
    );
  }
  return <Answered data={live.data} live={live} who={who} className={className} />;
}

/** Antes de preguntar: lo apuntado con un enlace para saber lo real, o (Antigravity) solo el botón. */
function NotAsked({ disk, live, who, className }: { disk: AccountUsage | undefined; live: LiveUsage; who: string; className?: string }) {
  const label = `Consultar lo que le queda a ${who}`;
  if (disk) {
    return (
      <div className={cn(STACK, className)}>
        <UsageMeters usage={disk} />
        <div className={cn(ROW, NOTE)}>
          <span>¿No cuadra? Pregúntale lo real, sin gastar cuota.</span>
          <Button size="sm" variant="link" className="px-0" onClick={live.ask} aria-label={label}>
            <Gauge aria-hidden="true" /> Consultar ahora
          </Button>
        </div>
      </div>
    );
  }
  return (
    <div className={cn(ROW, className)}>
      <span className="text-muted-foreground">No lo apunta: se le pregunta, sin gastar cuota ni dejar nada.</span>
      <Button size="sm" variant="secondary" onClick={live.ask} aria-label={label}>
        <Gauge aria-hidden="true" /> Consultar ahora
      </Button>
    </div>
  );
}

function Answered({ data, live, who, className }: { data: AccountUsage; live: LiveUsage; who: string; className?: string }) {
  const now = useNow();
  return (
    <div className={cn(STACK, className)}>
      <UsageMeters usage={data} hideReadAt />
      <div className={cn(ROW, NOTE)}>
        {data.readAt && <span title="Lo que dijo su servidor al preguntarle">Preguntado {formatRelative(data.readAt, now)}</span>}
        <AskAgain live={live} who={who} />
      </div>
    </div>
  );
}

function AskAgain({ live, who }: { live: LiveUsage; who: string }) {
  return (
    <Button size="sm" variant="link" className="px-0" onClick={live.ask} disabled={live.fetching}
      aria-label={`Volver a consultar lo que le queda a ${who}`}>
      <RefreshCw aria-hidden="true" className={cn(live.fetching && "animate-spin")} /> {live.fetching ? "Preguntando…" : "Volver a consultar"}
    </Button>
  );
}
