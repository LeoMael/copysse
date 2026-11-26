// Métodos simulados del servidor propio (Mi servidor, Conversaciones en tu servidor y entregas de cuenta).
import type { BridgeMethods } from "../api";
import { accountPullSteps, accountPushSteps, hubList, pullSteps, pushSteps } from "./hubOps";
import type { Step } from "./runner";
import { serverAddSteps, serverCheckSteps, serverRemoveSteps, serverSetupSteps } from "./serverOps";
import { teamSetupSteps } from "./teamSetupOps";
import type { MockState } from "./state";

type StartOp = (steps: () => Step[]) => Promise<string>;
type Later = <T>(fn: () => T) => Promise<T>;
type ServerMethods = Pick<
  BridgeMethods,
  "Servers" | "ServerChecks" | "HubList" | "Deliveries" | "StartServerSetup" | "StartServerAdd" | "StartServerRemove"
  | "StartServerCheck" | "StartPush" | "StartPull" | "StartAccountPush" | "StartAccountPull"
>;

export function serverOpsFor(st: MockState, op: StartOp, later: Later): ServerMethods {
  return {
    Servers: () => later(() => st.servers),
    ServerChecks: (name) => later(() => st.serverChecks[st.server(name).name] ?? []),
    HubList: (req) => later(() => hubList(st, req)),
    Deliveries: (server) => later(() => { st.server(server); return st.deliveries; }),
    StartServerSetup: (req, pass) => op(() => (req.team ? teamSetupSteps(st, req) : serverSetupSteps(st, req, pass))),
    StartServerAdd: (name, target, pass) => op(() => serverAddSteps(st, name, target, pass)),
    StartServerRemove: (name, purge) => op(() => serverRemoveSteps(st, name, purge)),
    StartServerCheck: (name) => op(() => serverCheckSteps(st, name)),
    StartPush: (req) => op(() => pushSteps(st, req)),
    StartPull: (req) => op(() => pullSteps(st, req)),
    StartAccountPush: (req, pass) => op(() => accountPushSteps(st, req, pass)),
    StartAccountPull: (req, pass) => op(() => accountPullSteps(st, req, pass)),
  };
}
