import { useState } from "react";
import type { ExtItem, ExtMatrix } from "../../../bridge/extTypes";
import { CopyExts } from "../../../components/ext/CopyExts";
import { ExtViewer } from "../../../components/ext/ExtViewer";
import { bySource, clashing, extId, isFileKind } from "../../../components/ext/extView";
import { presenceOf, presenceText } from "../../../components/ext/extPresence";
import { usePlaces } from "../../../components/ext/usePlaces";
import { OpDialog } from "../../../components/op/OpDialog";
import { Card } from "../../../components/ui/card";
import { useAllAccounts } from "../../../hooks/queries";
import { useOperation } from "../../../hooks/useOperation";
import { useSelection } from "../../../hooks/useSelection";
import type { Navigate } from "../../types";
import { SkillRow } from "./SkillRow";
import { SkillsBulk } from "./SkillsBulk";

interface Props {
  /** Todas (para saber cuáles se pisan) y las que se ven. */
  items: ExtItem[];
  shown: ExtItem[];
  matrix: ExtMatrix | undefined;
  onNavigate: Navigate;
}

/** Llevar con ellas elegidas; si alguna no puede ir al servidor (MCP, plugin), a un archivo. */
function sendTo(onNavigate: Navigate, list: ExtItem[]) {
  const first = bySource(list)[0]!;
  onNavigate({ screen: "send", what: "skills", tool: first.tool, account: first.account, exts: list.map(extId),
    ...(list.every((x) => isFileKind(x.kind)) ? {} : { via: "file" as const }) });
}

/** La lista con sus acciones: ver, copiar, enviar, favorita y borrar (a la papelera), una a una o varias. */
export function SkillsList({ items, shown, matrix, onNavigate }: Props) {
  const { place } = usePlaces();
  const op = useOperation();
  const selection = useSelection("skills");
  const [viewing, setViewing] = useState<ExtItem | null>(null);
  const [copying, setCopying] = useState<ExtItem[] | null>(null);
  const clashes = clashing(items, useAllAccounts().data ?? []);
  const chosen = items.filter((x) => selection.has(extId(x)));
  const send = (list: ExtItem[]) => sendTo(onNavigate, list);
  const remove = (list: ExtItem[]) => void op.run((b) => b.StartExtRemove(list));
  return (
    <>
      <Card>
        <ul aria-label="Skills" className="divide-y divide-border">
          {shown.map((x) => {
            const presence = presenceOf(x, matrix);
            return (
              <SkillRow key={extId(x)} x={x} place={place(x)} presence={presence ? presenceText(presence, place) : ""} clashes={clashes} checked={selection.has(extId(x))}
                busy={op.state.phase !== "idle"} onToggle={() => selection.toggle(extId(x))} onView={() => setViewing(x)} onCopy={() => setCopying([x])}
                onSend={() => send([x])} onRemove={() => remove([x])} />
            );
          })}
        </ul>
      </Card>
      {chosen.length > 0 && <SkillsBulk chosen={chosen} clashes={clashes} onClear={() => selection.set([])} onCopy={setCopying} onSend={send} onRemove={remove} />}
      {viewing && <ExtViewer item={viewing} place={place(viewing)} onClose={() => setViewing(null)} />}
      {copying && <CopyExts items={copying} onClose={() => setCopying(null)} />}
      <OpDialog title="Borrar" op={op} />
    </>
  );
}
