import { Fragment, type ReactNode } from "react";
import type { Server } from "../../bridge/serverTypes";
import { useDestinations } from "../../hooks/useDestinations";
import { destMissing, type Destination } from "../../lib/destinations";
import { WorkspacePicker } from "./WorkspacePicker";

interface Props {
  server: Server;
  /** Con qué workspace se llegó. */
  space?: string;
  children: (current: Destination) => ReactNode;
}

/** Una pestaña que enseña lo de un workspace: arriba, cuál; debajo, lo suyo (si aquí se puede leer). */
export function InSpace({ server, space, children }: Props) {
  const dest = useDestinations(server, { space, teams: false });
  const { current } = dest;
  return (
    <div className="flex flex-col gap-4 fill:min-h-0 fill:flex-1">
      <WorkspacePicker dest={dest} label="Workspace" />
      {current && !destMissing(current) && <Fragment key={current.key}>{children(current)}</Fragment>}
    </div>
  );
}
