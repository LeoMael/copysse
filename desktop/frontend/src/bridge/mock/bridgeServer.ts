// Métodos simulados del servidor propio (Mi servidor, Conversaciones en tu servidor y entregas de cuenta).
import type { BridgeMethods } from "../api";
import { chatRemoveSteps, chatVersions, serverContent } from "./contentOps";
import { accountPullSteps, accountPushSteps, hubList, pullSteps, pushSteps } from "./hubOps";
import type { Step } from "./runner";
import { serverUseSteps, serverCheckSteps, serverRemoveSteps, serverSetupSteps } from "./serverOps";
import { teamSetupSteps } from "./teamSetupOps";
import type { MockState } from "./state";

type StartOp = (steps: () => Step[]) => Promise<string>;
type Later = <T>(fn: () => T) => Promise<T>;
type ServerMethods = Pick<
  BridgeMethods,
  "Servers" | "ServerChecks" | "HubList" | "Deliveries" | "StartServerSetup" | "StartServerUse" | "StartServerRemove"
  | "StartServerCheck" | "StartPush" | "StartPull" | "StartAccountPush" | "StartAccountPull"
  | "ServerShow" | "ServerChatVersions" | "StartChatRemove"
>;

export function serverOpsFor(st: MockState, op: StartOp, later: Later): ServerMethods {
  return {
    Servers: () => later(() => st.servers),
    ServerChecks: (name) => later(() => st.serverChecks[st.server(name).name] ?? []),
    HubList: (req) => later(() => hubList(st, req)),
    Deliveries: (server) => later(() => { st.server(server); return st.deliveries; }),
    StartServerSetup: (req, pass) => op(() => (req.team ? teamSetupSteps(st, req) : serverSetupSteps(st, req, pass))),
    StartServerUse: (req, pass) => op(() => serverUseSteps(st, req, pass)),
    StartServerRemove: (name, purge) => op(() => serverRemoveSteps(st, name, purge)),
    StartServerCheck: (name) => op(() => serverCheckSteps(st, name)),
    StartPush: (req) => op(() => pushSteps(st, req)),
    StartPull: (req) => op(() => pullSteps(st, req)),
    StartAccountPush: (req, pass) => op(() => accountPushSteps(st, req, pass)),
    StartAccountPull: (req, pass) => op(() => accountPullSteps(st, req, pass)),
    ServerShow: (server) => later(() => serverContent(st, server)),
    ServerChatVersions: (ref) => later(() => chatVersions(st, ref)),
    StartChatRemove: (req) => op(() => chatRemoveSteps(st, req)),
  };
}
