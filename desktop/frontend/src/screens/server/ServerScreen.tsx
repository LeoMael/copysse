import { HandoffScreen } from "../handoff/HandoffScreen";
import { TeamFlow } from "../team/TeamFlow";
import type { ScreenProps } from "../types";
import { ConnectScreen } from "./connect/ConnectScreen";
import { ServerHome } from "./ServerHome";
import { ServerSetup } from "./setup/ServerSetup";

/** Servidor: sus pestañas o, mientras duran, sus asistentes (pasar o traer un trabajo, conectar o preparar un servidor, un grupo). */
export function ServerScreen(props: ScreenProps) {
  if (props.handoff) return <HandoffScreen {...props} />;
  if (props.flow === "connect") return <ConnectScreen onNavigate={props.onNavigate} />;
  if (props.flow === "setup") return <ServerSetup onNavigate={props.onNavigate} />;
  if (props.flow) return <TeamFlow create={props.flow === "createTeam"} team={props.team} onNavigate={props.onNavigate} />;
  return <ServerHome {...props} />;
}
