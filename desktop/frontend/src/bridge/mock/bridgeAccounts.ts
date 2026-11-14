// Métodos simulados de cuentas e inicio de sesión.
import type { BridgeMethods } from "../api";
import { addAccountSteps, removeAccountSteps, switchAccountSteps } from "./accountOps";
import { authExportSteps, authImportSteps, authSendSteps, authStatusLines, tokenInstallSteps, tokenSetup } from "./authOps";
import { fixSteps } from "./checks";
import type { Step } from "./runner";
import type { MockState } from "./state";

type StartOp = (steps: () => Step[]) => Promise<string>;
type AccountMethods = Pick<
  BridgeMethods,
  "StartAddAccount" | "StartRemoveAccount" | "StartUseAccount" | "StartTokenInstall" | "StartAuthExport" | "StartAuthImport" | "AuthStatus"
  | "StartAuthSend" | "TokenSetupInfo" | "StartFix" | "DoctorChecks"
>;

export function accountOpsFor(st: MockState, op: StartOp): AccountMethods {
  return {
    AuthStatus: (tool, account) => Promise.resolve(authStatusLines(st, tool, account)),
    StartAddAccount: (req) => op(() => addAccountSteps(st, req)),
    StartRemoveAccount: (tool, name, logout) => op(() => removeAccountSteps(st, tool, name, logout)),
    StartUseAccount: (tool, name) => op(() => switchAccountSteps(st, tool, name)),
    StartTokenInstall: (tool, account, token) => op(() => tokenInstallSteps(st, tool, account, token)),
    StartAuthExport: (tool, account, mode, out, passphrase) => op(() => authExportSteps(tool, account, mode, out, passphrase)),
    StartAuthImport: (path, tool, account, passphrase) => op(() => authImportSteps(st, tool, account, path, passphrase)),
    StartAuthSend: (tool, _account, host, remote, mode) => op(() => authSendSteps(tool, host, remote, mode)),
    TokenSetupInfo: (tool, account) => Promise.resolve(tokenSetup(st, tool, account)),
    StartFix: (fixId) => op(() => fixSteps(st, fixId)),
    DoctorChecks: () => Promise.resolve(structuredClone(st.checks)),
  };
}
