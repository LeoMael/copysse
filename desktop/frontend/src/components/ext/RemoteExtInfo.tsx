import type { RemoteExt } from "../../bridge/extTypes";
import { formatDate, formatRelative, formatSize } from "../../lib/format";
import { statusTone } from "../../lib/hubChats";
import { memberText, versionsText } from "../../lib/stored";
import { ToolIcon } from "../tool/ToolIcon";
import { Badge } from "../ui/badge";
import { ExtBadges } from "./ExtBadges";
import { remoteStatusText } from "./extView";
import { usePlaces } from "./usePlaces";

/** Una skill guardada en el servidor: qué es, cuánto ocupa, quién la subió y su estado frente a este equipo. */
export function RemoteExtInfo({ ext: x }: { ext: RemoteExt }) {
  const { tool, place } = usePlaces();
  const here = x.account || x.scope === "machine" ? `aquí en ${place(x)}` : "";
  return (
    <>
      <ToolIcon tool={x.tool} size="sm" />
      <span className="flex min-w-48 flex-1 flex-col gap-0.5 @min-[76rem]/list:grid @min-[76rem]/list:grid-cols-[minmax(0,1.3fr)_minmax(0,1fr)] @min-[76rem]/list:gap-x-6">
        <span className="flex min-w-0 flex-col gap-0.5">
          <span className="flex flex-wrap items-center gap-1.5">
            <span className="text-sm font-medium break-all">{x.name}</span>
            <ExtBadges kind={x.kind} runsCode={x.runsCode} plugin={x.plugin} secrets={x.withSecrets} />
          </span>
          {x.description && <span className="line-clamp-2 max-w-[90ch] text-[0.8125rem] text-muted-foreground">{x.description}</span>}
        </span>
        <span className="flex min-w-0 flex-col gap-0.5">
          <span className="text-xs text-muted-foreground">
            {[tool(x.tool), formatSize(x.bytes), versionsText(x), `${formatSize(x.storedSize)} allí`, here].filter(Boolean).join(" · ")}
          </span>
          <span className="text-xs text-muted-foreground">
            Subida {formatRelative(x.pushedAt)} (<time dateTime={x.pushedAt}>{formatDate(x.pushedAt)}</time>) por {memberText(x.by)}
          </span>
          {x.note && <span className="text-xs text-muted-foreground">No se pudo comparar: {x.note}</span>}
        </span>
      </span>
      <span className="flex min-w-0 @min-[76rem]/list:w-40"><Badge tone={statusTone(x.status)}>{remoteStatusText(x)}</Badge></span>
    </>
  );
}
