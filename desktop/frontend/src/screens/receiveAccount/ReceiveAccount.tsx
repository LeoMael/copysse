import type { ReceiveFlowProps } from "../receive/types";
import { NoOwnServer } from "../server/NoOwnServer";
import { ServerReceive } from "./ServerReceive";

/** Traer → De mi servidor → Cuenta: la entrega que dejaste desde otro equipo. Solo en un servidor tuyo. */
export function ReceiveAccount({ server, ...props }: ReceiveFlowProps) {
  if (server) return <ServerReceive server={server} {...props} />;
  return <NoOwnServer onNavigate={props.onNavigate}>Una cuenta nunca pasa por un grupo.</NoOwnServer>;
}
