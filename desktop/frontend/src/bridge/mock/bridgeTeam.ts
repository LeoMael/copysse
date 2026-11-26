// Métodos simulados de los grupos (pantalla Grupo y la vista previa de subir a un grupo).
import type { BridgeMethods } from "../api";
import type { Step } from "./runner";
import type { MockState } from "./state";
import { pushPreview } from "./teamHubOps";
import { teamInitSteps, teamJoinSteps } from "./teamOps";

type StartOp = (steps: () => Step[]) => Promise<string>;
type Later = <T>(fn: () => T) => Promise<T>;
type TeamMethods = Pick<BridgeMethods, "TeamList" | "HubPushPreview" | "StartTeamInit" | "StartTeamJoin">;

export function teamOpsFor(st: MockState, op: StartOp, later: Later): TeamMethods {
  return {
    TeamList: () => later(() => st.teams),
    HubPushPreview: (req) => later(() => pushPreview(st, req)),
    StartTeamInit: (req, pass) => op(() => teamInitSteps(st, req, pass)),
    StartTeamJoin: (req, pass) => op(() => teamJoinSteps(st, req, pass)),
  };
}
