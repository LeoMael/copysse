import { useBridge } from "../../bridge/context";
import { FlowSection } from "../../components/flow/FlowSection";
import { PathField } from "../../components/PathField";
import { baseName } from "../../lib/format";
import { IncludeOptions } from "./IncludeOptions";
import { ShareOption } from "./ShareOption";
import type { SendChatsState } from "./useSendChats";

/** Con archivo: para quién es, qué más incluir y dónde se guarda (ya puesto). */
export function FileSections({ from, s }: { from: number; s: SendChatsState }) {
  const bridge = useBridge();
  const status = s.chosen.length > 0 ? "done" : "pending";
  return (
    <>
      <FlowSection n={from} title="Para quién es y qué incluir" status={status} description="Por omisión, para tus equipos y solo las conversaciones.">
        <ShareOption form={s.form} patch={s.patch} />
        <IncludeOptions form={s.form} patch={s.patch} />
      </FlowSection>
      <FlowSection n={from + 1} title="Dónde se guarda" status={status}>
        <PathField label="Archivo de conversaciones" value={s.out} onChange={(out) => s.patch({ out })}
          onPick={() => bridge.SaveFile("Guardar conversaciones", baseName(s.out) || "conversaciones.copysse")} />
      </FlowSection>
    </>
  );
}
