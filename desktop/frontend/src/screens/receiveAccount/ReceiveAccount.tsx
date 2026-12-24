import type { ReceiveFlowProps } from "../receive/types";
import { FromPlace } from "../receive/FromPlace";
import { NoOwnServer } from "../server/NoOwnServer";
import { ServerReceive } from "./ServerReceive";

/** Traer → De mi servidor → Cuenta: la entrega que dejaste desde otro equipo, en un workspace o suelta. Solo en un servidor tuyo. */
export function ReceiveAccount({ server, ...props }: ReceiveFlowProps) {
  if (!server) return <NoOwnServer onNavigate={props.onNavigate}>Una cuenta nunca pasa por un grupo.</NoOwnServer>;
  return (
    <FromPlace n={2} title="La entrega" server={server} kind="account" space={props.space}>
      {(space, picker) => <ServerReceive {...props} server={server} space={space} picker={picker} />}
    </FromPlace>
  );
}
