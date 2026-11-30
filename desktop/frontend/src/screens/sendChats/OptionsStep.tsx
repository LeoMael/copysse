import { useBridge } from "../../bridge/context";
import { PathField } from "../../components/PathField";
import { Card, CardSection } from "../../components/ui/card";
import { baseName } from "../../lib/format";
import { ExportSummary } from "./ExportSummary";
import { IncludeOptions } from "./IncludeOptions";
import { ShareOption } from "./ShareOption";
import type { SendChatsState } from "./useSendChats";

interface Props {
  s: SendChatsState;
  /** Cuenta y herramienta de las conversaciones. */
  from: string;
  onBack: () => void;
}

/** Paso 2: el resumen de lo marcado, para quién es, qué más incluir y dónde se guarda el archivo (ya puesto). */
export function OptionsStep({ s, from, onBack }: Props) {
  const bridge = useBridge();
  return (
    <Card>
      <CardSection title="Lo que vas a llevar"><ExportSummary chosen={s.chosen} from={from} onEdit={onBack} /></CardSection>
      <CardSection title="Para quién es"><ShareOption form={s.form} patch={s.patch} /></CardSection>
      <CardSection title="Qué más incluir"><IncludeOptions form={s.form} patch={s.patch} /></CardSection>
      <CardSection title="Dónde se guarda">
        <PathField label="Archivo de conversaciones" value={s.out} onChange={(out) => s.patch({ out })}
          onPick={() => bridge.SaveFile("Guardar conversaciones", baseName(s.out) || "conversaciones.copysse")} />
      </CardSection>
    </Card>
  );
}
