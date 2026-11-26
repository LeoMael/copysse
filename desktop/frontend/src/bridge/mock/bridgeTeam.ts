// Métodos simulados de los grupos (pantalla Grupo y la vista previa de subir a un grupo).
import type { BridgeMethods } from "../api";
import type { Step } from "./runner";
import type { MockState } from "./state";
import { sshKeyCreateSteps, teamLeaveSteps } from "./memberOps";
import { pushPreview } from "./teamHubOps";
import { teamInitSteps, teamJoinSteps } from "./teamOps";
import { teamMembersSteps } from "./teamSetupOps";

type StartOp = (steps: () => Step[]) => Promise<string>;
type Later = <T>(fn: () => T) => Promise<T>;
type TeamMethods = Pick<BridgeMethods, "TeamList" | "HubPushPreview" | "StartTeamInit" | "StartTeamJoin" | "SSHKey" | "StartSSHKeyCreate"
  | "StartTeamLeave" | "StartTeamMembers">;

export function teamOpsFor(st: MockState, op: StartOp, later: Later): TeamMethods {
  return {
    TeamList: () => later(() => st.teams),
    HubPushPreview: (req) => later(() => pushPreview(st, req)),
    StartTeamInit: (req, pass) => op(() => teamInitSteps(st, req, pass)),
    StartTeamJoin: (req, pass) => op(() => teamJoinSteps(st, req, pass)),
    SSHKey: () => later(() => st.sshKey),
    StartSSHKeyCreate: () => op(() => sshKeyCreateSteps(st)),
    StartTeamLeave: (server) => op(() => teamLeaveSteps(st, server)),
    StartTeamMembers: (req) => op(() => teamMembersSteps(st, req)),
  };
}
