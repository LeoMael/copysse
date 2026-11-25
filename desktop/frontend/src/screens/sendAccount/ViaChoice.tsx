import { FileLock2, Server } from "lucide-react";
import { Segment, Segmented } from "../../components/ui/segmented";
import type { Via } from "./sendForm";

/** Archivo cifrado o tu servidor (solo si hay uno): un clic, sin perder lo escrito. */
export function ViaChoice({ via, serverName, onChange }: { via: Via; serverName: string; onChange: (v: Via) => void }) {
  return (
    <Segmented label="Cómo llega al otro equipo">
      <Segment active={via === "file"} onClick={() => onChange("file")}><FileLock2 aria-hidden="true" /> Archivo cifrado</Segment>
      <Segment active={via === "server"} onClick={() => onChange("server")}><Server aria-hidden="true" /> Por mi servidor ({serverName})</Segment>
    </Segmented>
  );
}
