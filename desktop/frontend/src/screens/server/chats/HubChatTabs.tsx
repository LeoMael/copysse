import { Monitor, Server } from "lucide-react";
import { Segment, Segmented } from "../../../components/ui/segmented";

/** stored: de verdad guardadas en el servidor; local: solo en este equipo (no se subieron). */
export type HubTab = "stored" | "local";

interface Props {
  tab: HubTab;
  /** undefined: aún no se sabe. */
  counts: Record<HubTab, number | undefined>;
  onChange: (t: HubTab) => void;
}

/** «Guardadas allí (4) · Solo aquí (1)»: lo subido y lo que no, nunca mezclado. */
export function HubChatTabs({ tab, counts, onChange }: Props) {
  const n = (t: HubTab) => (counts[t] === undefined ? "" : ` (${counts[t]})`);
  return (
    <Segmented label="Qué conversaciones">
      <Segment active={tab === "stored"} onClick={() => onChange("stored")}><Server aria-hidden="true" /> Guardadas allí{n("stored")}</Segment>
      <Segment active={tab === "local"} onClick={() => onChange("local")}><Monitor aria-hidden="true" /> Solo aquí{n("local")}</Segment>
    </Segmented>
  );
}
