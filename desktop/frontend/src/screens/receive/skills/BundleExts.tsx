import { Eye } from "lucide-react";
import { useState } from "react";
import type { ExtBundle, ExtBundleItem } from "../../../bridge/extBundleTypes";
import { Callout } from "../../../components/Callout";
import { ExtBadges } from "../../../components/ext/ExtBadges";
import { BundleExtViewer } from "../../../components/ext/ExtViewer";
import { LineList } from "../../../components/LineList";
import { Button } from "../../../components/ui/button";
import { countText, formatSize } from "../../../lib/format";

function Item({ x, onView }: { x: ExtBundleItem; onView: () => void }) {
  return (
    <li className="flex items-start gap-3 px-4 py-2.5">
      <span className="flex min-w-0 flex-1 flex-col gap-1">
        <span className="flex flex-wrap items-center gap-1.5">
          <span className="text-sm font-medium break-all">{x.name}</span>
          <ExtBadges kind={x.kind} runsCode={x.runsCode} plugin={x.plugin} secrets={x.secretNames.length > 0} />
        </span>
        {x.description && <span className="line-clamp-2 text-xs text-muted-foreground">{x.description}</span>}
        <span className="text-xs text-muted-foreground">{countText(x.files, "archivo", "archivos")} · {formatSize(x.size)}</span>
        {x.code.length > 0 && (
          <ul aria-label={`Qué ejecuta ${x.name}`} className="flex max-h-40 flex-col gap-0.5 overflow-y-auto pl-4">
            {x.code.map((c, i) => <li key={i} className="list-disc"><code className="text-[0.78125rem] break-all">{c}</code></li>)}
          </ul>
        )}
      </span>
      <Button size="sm" onClick={onView} aria-label={`Ver «${x.name}»`}><Eye aria-hidden="true" /> Ver</Button>
    </li>
  );
}

/** Lo que trae un archivo de skills y qué ejecuta cada una, antes de instalar nada. */
export function BundleExts({ bundle }: { bundle: ExtBundle }) {
  const [viewing, setViewing] = useState<ExtBundleItem | null>(null);
  const plugins = bundle.items.filter((x) => x.plugin);
  return (
    <>
      <LineList lines={bundle.warnings} label="Avisos del archivo" />
      {plugins.length > 0 && (
        <Callout tone="danger" role="group" aria-label="Plugins" title={`${plugins.map((x) => x.name).join(", ")}: no es solo una skill, es también un plugin`}>
          <p>Puede ejecutar código al abrir una sesión, sin usarla. No se instala si no lo pides abajo.</p>
        </Callout>
      )}
      <div className="overflow-hidden rounded-lg border border-border bg-surface">
        <ul aria-label="Skills del archivo" className="divide-y divide-border">
          {bundle.items.map((x) => <Item key={x.index} x={x} onView={() => setViewing(x)} />)}
        </ul>
      </div>
      {viewing && <BundleExtViewer path={bundle.path} item={viewing} onClose={() => setViewing(null)} />}
    </>
  );
}
