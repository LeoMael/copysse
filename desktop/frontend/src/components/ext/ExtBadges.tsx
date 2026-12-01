import { KeyRound, Plug, Terminal } from "lucide-react";
import type { ExtKind, ExtOrigin } from "../../bridge/extTypes";
import { Badge } from "../ui/badge";
import { KIND_NAME, ORIGIN_NAME } from "./extView";

interface Props {
  kind: ExtKind;
  origin?: ExtOrigin;
  runsCode: boolean;
  plugin?: boolean;
  secrets: boolean;
}

/** Qué es y lo que hay que saber antes de instalarla: si ejecuta código y si lleva secretos. */
export function ExtBadges({ kind, origin = "user", runsCode, plugin = false, secrets }: Props) {
  return (
    <>
      <Badge>{KIND_NAME[kind]}</Badge>
      {origin !== "user" && <Badge>{ORIGIN_NAME[origin]}</Badge>}
      {plugin && <Badge tone="danger"><Plug aria-hidden="true" /> Es un plugin</Badge>}
      {runsCode && <Badge tone="warn"><Terminal aria-hidden="true" /> Ejecuta código</Badge>}
      {secrets && <Badge tone="danger"><KeyRound aria-hidden="true" /> Lleva secretos</Badge>}
    </>
  );
}
