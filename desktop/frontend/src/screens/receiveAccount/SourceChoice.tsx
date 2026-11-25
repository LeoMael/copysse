import { FileLock2, Server } from "lucide-react";
import { Segment, Segmented } from "../../components/ui/segmented";

export type ReceiveSource = "file" | "server";

/** De dónde traer la cuenta: un archivo cifrado o tu servidor (solo si hay uno). */
export function SourceChoice({ value, serverName, onChange }: { value: ReceiveSource; serverName: string; onChange: (v: ReceiveSource) => void }) {
  return (
    <Segmented label="De dónde la traes" className="mb-3">
      <Segment active={value === "file"} onClick={() => onChange("file")}><FileLock2 aria-hidden="true" /> De un archivo</Segment>
      <Segment active={value === "server"} onClick={() => onChange("server")}><Server aria-hidden="true" /> Desde mi servidor ({serverName})</Segment>
    </Segmented>
  );
}
