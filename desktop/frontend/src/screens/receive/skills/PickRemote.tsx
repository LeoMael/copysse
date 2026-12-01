import { useState } from "react";
import type { RemoteExt } from "../../../bridge/extTypes";
import { Callout } from "../../../components/Callout";
import { ExtBadges } from "../../../components/ext/ExtBadges";
import { ExtCheckList } from "../../../components/ext/ExtCheckList";
import { RemoteExtViewer } from "../../../components/ext/ExtViewer";
import { codeText, remoteStatusText } from "../../../components/ext/extView";
import { Badge } from "../../../components/ui/badge";
import { Button } from "../../../components/ui/button";
import { formatSize } from "../../../lib/format";
import { canPull, statusTone } from "../../../lib/hubChats";
import { toolName } from "../../../lib/tools";

interface Props {
  server: string;
  exts: RemoteExt[];
  refs: string[];
  onRefs: (refs: string[]) => void;
}

/** Las del servidor para marcar (primero las que aquí faltan), con «Ver» y lo que ejecuta código a la vista. */
export function PickRemote({ server, exts, refs, onRefs }: Props) {
  const [viewing, setViewing] = useState<RemoteExt | null>(null);
  const sorted = [...exts].sort((a, b) => Number(canPull(b)) - Number(canPull(a)) || a.name.localeCompare(b.name));
  const code = codeText(exts.filter((x) => refs.includes(x.ref)));
  return (
    <>
      <ExtCheckList label="Skills del servidor" selected={refs} onChange={onRefs} rows={sorted.map((x) => ({
        id: x.ref, name: x.name, size: formatSize(x.bytes), description: [toolName(x.tool), x.description].filter(Boolean).join(" · "),
        disabled: x.status === "unknown" ? x.note || "No se pudo comparar con este equipo." : undefined,
        badges: <><ExtBadges kind={x.kind} runsCode={x.runsCode} plugin={x.plugin} secrets={x.withSecrets} /><Badge tone={statusTone(x.status)}>{remoteStatusText(x)}</Badge></>,
        action: <Button size="sm" variant="ghost" aria-label={`Ver «${x.name}»`} onClick={() => setViewing(x)}>Ver</Button>,
      }))} />
      {code && <Callout tone="warn" role="group" aria-label="Ejecutan código" title={code}><p>En este equipo, con tus permisos. Antes de instalar verás qué y lo confirmarás.</p></Callout>}
      {viewing && <RemoteExtViewer server={server} ext={viewing} onClose={() => setViewing(null)} />}
    </>
  );
}
