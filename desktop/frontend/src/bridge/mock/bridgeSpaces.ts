// Métodos simulados de conectar servidores, los workspaces y lo suelto.
import type { ConnectMethods } from "../connectTypes";
import type { WorkspaceMethods } from "../workspaceTypes";
import { connectSteps, forgetSteps, installKeySteps } from "./connectOps";
import { PICKS } from "./data";
import { looseList, loosePullSteps, loosePushSteps, looseRemoveSteps } from "./looseOps";
import type { Step } from "./runner";
import type { MockState } from "./state";
import { workspaceOpenCodeSteps, workspacePairSteps, workspaceRecoverySteps } from "./workspaceCodeOps";
import { serverSummary, workspaceNewSteps, workspaceOpenSteps, workspaceRemoveSteps, workspaces } from "./workspaceOps";

type StartOp = (steps: () => Step[]) => Promise<string>;
type Later = <T>(fn: () => T) => Promise<T>;

export function spaceOpsFor(st: MockState, op: StartOp, later: Later): ConnectMethods & WorkspaceMethods {
  return {
    LocalSSHKeys: () => later(() => st.ws.keys),
    SSHHosts: () => later(() => st.ws.hosts),
    PickSSHKey: () => later(() => PICKS.sshKey),
    SelectServer: (name) => later(() => st.selectServer(st.server(name).name)),
    ServerDisconnect: (name) => later(() => { st.server(name).connection = "closed"; }),
    StartServerConnect: (req, password) => op(() => connectSteps(st, req, password)),
    StartServerInstallKey: (server, password) => op(() => installKeySteps(st, server, password)),
    StartServerForget: (name) => op(() => forgetSteps(st, name)),
    ServerSummary: (server) => later(() => serverSummary(st, server)),
    Workspaces: (server, items) => later(() => workspaces(st, server, items)),
    StartWorkspaceNew: (server, name, encrypted, phrase) => op(() => workspaceNewSteps(st, server, name, encrypted, phrase)),
    StartWorkspaceOpen: (server, name, phrase) => op(() => workspaceOpenSteps(st, server, name, phrase)),
    StartWorkspaceNewRecovery: (server, name, path) => op(() => workspaceRecoverySteps(st, server, name, path)),
    StartWorkspacePair: (server, name) => op(() => workspacePairSteps(st, server, name)),
    StartWorkspaceOpenCode: (server, name, code) => op(() => workspaceOpenCodeSteps(st, server, name, code)),
    StartWorkspaceRemove: (server, name) => op(() => workspaceRemoveSteps(st, server, name)),
    LooseList: (server) => later(() => looseList(st, server)),
    StartLoosePush: (req, phrase) => op(() => loosePushSteps(st, req, phrase)),
    StartLoosePull: (req, phrase) => op(() => loosePullSteps(st, req, phrase)),
    StartLooseRemove: (server, ids) => op(() => looseRemoveSteps(st, server, ids)),
  };
}
