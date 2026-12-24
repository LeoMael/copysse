import { Fragment, type ReactNode } from "react";
import type { Server } from "../../bridge/serverTypes";
import type { LooseKind } from "../../bridge/workspaceTypes";
import { FlowSection } from "../../components/flow/FlowSection";
import { LooseItems } from "../../components/workspace/LooseItems";
import { WorkspacePicker } from "../../components/workspace/WorkspacePicker";
import { useDestinations } from "../../hooks/useDestinations";
import { destMissing } from "../../lib/destinations";

interface Props {
  n: number;
  title: string;
  server: Server;
  kind: LooseKind;
  /** Con qué workspace se llegó. */
  space?: string;
  /** Lo del workspace elegido; `picker` va en su primer apartado. */
  children: (space: string, picker: ReactNode) => ReactNode;
}

/** «De dónde» al traer skills o la cuenta: uno de tus workspaces (ya abierto aquí) o lo suelto. */
export function FromPlace({ n, title, server, kind, space, children }: Props) {
  const dest = useDestinations(server, { space, teams: false, loose: true });
  const { current } = dest;
  const picker = <WorkspacePicker dest={dest} label="De dónde" />;
  if (current?.kind === "space" && !destMissing(current)) return <Fragment key={current.key}>{children(current.space, picker)}</Fragment>;
  return (
    <FlowSection n={n} wide title={title} status="active">
      {picker}
      {current?.kind === "loose" && <LooseItems server={server.name} kind={kind} />}
    </FlowSection>
  );
}
