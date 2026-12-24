// Implementación real: Wails v2. Los métodos de la estructura Go `desktop.API`
// se publican en window.go.desktop.API.<Método> y devuelven promesas; los eventos
// llegan por window.runtime.EventsOn (que devuelve la función para desuscribirse).
import type { Bridge, BridgeMethods } from "./api";
import { toBridgeError } from "./errors";
import { OP_EVENT_NAMES, type OpEvent } from "./types";
import { isHttpsUrl } from "../lib/url";

type AnyFn = (...args: unknown[]) => Promise<unknown>;

// Lista exhaustiva: si el contrato añade un método, tsc obliga a ponerlo aquí.
const METHODS = {
  Tools: true, Accounts: true, AccountsUsage: true, AccountUsageProbe: true, Sessions: true, DefaultExportPath: true, DefaultAuthExportPath: true,
  InspectBundle: true, DetectFile: true, Doctor: true, DoctorChecks: true, TokenSetupInfo: true,
  AuthStatus: true, ProvisionItems: true, PickFile: true, PickDir: true, SaveFile: true,
  SetupPlan: true, FirstRun: true,
  StartExport: true, StartImport: true, StartAddAccount: true, StartRemoveAccount: true,
  StartUseAccount: true, StartTokenInstall: true, StartAuthExport: true, StartAuthImport: true,
  StartAuthSend: true, StartFix: true, StartTokenSetup: true,
  StartAccountLogin: true, StartAddAccounts: true, StartLiveCheck: true, StartSetup: true,
  Servers: true, ServerChecks: true, HubList: true, Deliveries: true, StartServerSetup: true,
  StartServerRemove: true, StartServerCheck: true, StartPush: true, StartPull: true, StartAccountPush: true,
  StartAccountPull: true, ServerShow: true, ServerChatVersions: true, StartChatRemove: true, TeamList: true, HubPushPreview: true, StartTeamInit: true, StartTeamJoin: true,
  SSHKey: true, StartSSHKeyCreate: true, StartTeamLeave: true, StartTeamMembers: true,
  HandoffPreview: true, StartHandoff: true, StartServerRun: true, HandoffStatus: true, StartHandoffBack: true, StartInstallCopysse: true,
  ChatsList: true, ChatInfo: true, ChatShow: true, StartChatsRemove: true, StartChatsPrune: true, ChatsTrash: true,
  StartTrashRestore: true, StartTrashRecover: true, StartTrashEmpty: true,
  ExtList: true, ExtMatrix: true, ExtShow: true, ExtInspect: true, StartExtCopy: true, DefaultExtExportPath: true, StartExtExport: true,
  StartExtImport: true, StartExtRemove: true, ExtTrash: true, StartExtTrashRestore: true, StartExtTrashRecover: true, StartExtTrashEmpty: true,
  ExtFavorites: true, ExtFavoriteSet: true, StartExtPush: true, StartExtPull: true, ExtRemoteList: true, ExtRemoteShow: true,
  StartExtRemoteRemove: true,
  ServerSessions: true, ServerSessionAttach: true, StartServerSessionStop: true, StartServerSessionRemove: true,
  ServerStatus: true, StartCopysseUpdate: true, StartDeliveryRemove: true, ServerChatShow: true,
  DeviceShow: true, StartDeviceRename: true,
  LocalSSHKeys: true, SSHHosts: true, PickSSHKey: true, SelectServer: true, ServerDisconnect: true, StartServerConnect: true,
  StartServerInstallKey: true, StartServerForget: true, ServerSummary: true, Workspaces: true, StartWorkspaceNew: true,
  StartWorkspaceOpen: true, StartWorkspaceNewRecovery: true, StartWorkspacePair: true, StartWorkspaceOpenCode: true, StartWorkspaceRemove: true, LooseList: true, StartLoosePush: true, StartLoosePull: true, StartLooseRemove: true,
  Answer: true, Choose: true, Cancel: true, Input: true,
} satisfies Record<keyof BridgeMethods, true>;

function goApi(): Record<string, AnyFn> {
  const api = window.go?.desktop?.API;
  if (!api) throw { message: "El puente con la aplicación no está disponible." };
  return api;
}

function runtime(): WailsRuntime {
  if (!window.runtime) throw { message: "El runtime de Wails no está disponible." };
  return window.runtime;
}

function bind(name: string): AnyFn {
  return async (...args: unknown[]) => {
    const fn = goApi()[name];
    if (!fn) throw { message: `Método no disponible: ${name}` };
    try {
      return await fn(...args);
    } catch (e) {
      throw toBridgeError(e);
    }
  };
}

function onOpEvent(handler: (ev: OpEvent) => void): () => void {
  const offs = OP_EVENT_NAMES.map((type) =>
    runtime().EventsOn(type, (payload: unknown) => handler({ type, payload } as OpEvent)),
  );
  return () => offs.forEach((off) => off());
}

function onFileDrop(handler: (paths: string[]) => void): () => void {
  runtime().OnFileDrop((_x, _y, paths) => handler(paths), true);
  return () => runtime().OnFileDropOff();
}

/** Solo https:// (el backend ya la validó; aquí se vuelve a comprobar). Sin runtime, no hace nada. */
function openURL(url: string): void {
  if (!isHttpsUrl(url)) return;
  window.runtime?.BrowserOpenURL?.(url);
}

export function createWailsBridge(): Bridge {
  const methods = Object.fromEntries(Object.keys(METHODS).map((n) => [n, bind(n)]));
  return { ...(methods as unknown as BridgeMethods), onOpEvent, onFileDrop, openURL };
}
