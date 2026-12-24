// Métodos simulados de la gestión (v0.4.0): conversaciones, skills, sesiones y estado del servidor, y el nombre del equipo.
import { extImportSteps, extInspect } from "./extBundleOps";
import type { ExtKind } from "../extTypes";
import type { ChatMethods, ExtMethods, ManageMethods, SessionMethods } from "../manageApi";
import { chatInfo, chatShow, chatsList, chatsPruneSteps, chatsRemoveSteps, chatTrash, trashEmptySteps, trashRestoreSteps } from "./chatOps";
import { extCopySteps, extEmptySteps, extExportSteps, extList, extMatrix, extRemoveSteps, extRestoreSteps, extShow, extTrash, setFavorite } from "./extOps";
import { extPullSteps, extPushSteps, extRemoteRemoveSteps, remoteList, remoteShow } from "./extRemoteOps";
import { installCopysseSteps } from "./handoffOps";
import {
  deliveryRemoveSteps, deviceRenameSteps, serverChatShow, serverSessions, serverStatus, sessionAttach, sessionRemoveSteps, sessionStopSteps,
} from "./remoteSessionOps";
import type { Step } from "./runner";
import type { MockState } from "./state";

type StartOp = (steps: () => Step[]) => Promise<string>;
type Later = <T>(fn: () => T) => Promise<T>;

function chatMethods(st: MockState, op: StartOp, later: Later): ChatMethods {
  return {
    ChatsList: (req) => later(() => chatsList(st, req)),
    ChatInfo: (ref) => later(() => chatInfo(st, ref)),
    ChatShow: (ref, from, limit) => later(() => chatShow(st, ref, from, limit)),
    StartChatsRemove: (refs) => op(() => chatsRemoveSteps(st, refs)),
    StartChatsPrune: (req) => op(() => chatsPruneSteps(st, req)),
    ChatsTrash: () => later(() => chatTrash(st)),
    StartTrashRestore: (ids) => op(() => trashRestoreSteps(st, ids)),
    StartTrashRecover: (ids) => op(() => trashRestoreSteps(st, ids)),
    StartTrashEmpty: (days) => op(() => trashEmptySteps(st, days)),
  };
}

function extMethods(st: MockState, op: StartOp, later: Later): ExtMethods {
  return {
    ExtList: () => later(() => extList(st)),
    ExtMatrix: (tool) => later(() => extMatrix(st, tool)),
    ExtShow: (ref, file) => later(() => extShow(st, ref, file)),
    ExtInspect: (path, index, file) => later(() => extInspect(path, index, file)),
    StartExtCopy: (req) => op(() => extCopySteps(st, req)),
    DefaultExtExportPath: (tool) => later(() => `/home/mael/extensiones-${tool}-20261130-1000.copysse`),
    StartExtExport: (req, pass) => op(() => extExportSteps(st, req, pass)),
    StartExtImport: (req) => op(() => extImportSteps(st, req)),
    StartExtRemove: (refs) => op(() => extRemoveSteps(st, refs)),
    ExtTrash: () => later(() => extTrash(st)),
    StartExtTrashRestore: (ids) => op(() => extRestoreSteps(st, ids)),
    StartExtTrashRecover: (ids) => op(() => extRestoreSteps(st, ids)),
    StartExtTrashEmpty: (days) => op(() => extEmptySteps(st, days)),
    ExtFavorites: () => later(() => st.manage.favorites),
    ExtFavoriteSet: (kind, name, on) => later(() => setFavorite(st, kind as ExtKind, name, on)),
    StartExtPush: (req) => op(() => extPushSteps(st, req)),
    StartExtPull: (req) => op(() => extPullSteps(st, req)),
    ExtRemoteList: (server, space) => later(() => remoteList(st, server, space)),
    ExtRemoteShow: (server, space, ref, file) => later(() => remoteShow(st, server, space, ref, file)),
    StartExtRemoteRemove: (req) => op(() => extRemoteRemoveSteps(st, req)),
  };
}

function sessionMethods(st: MockState, op: StartOp, later: Later): SessionMethods {
  return {
    ServerSessions: (server, all) => later(() => serverSessions(st, server, all)),
    ServerSessionAttach: (server, id) => later(() => sessionAttach(st, server, id)),
    StartServerSessionStop: (server, id) => op(() => sessionStopSteps(st, server, id)),
    StartServerSessionRemove: (server, id) => op(() => sessionRemoveSteps(st, server, id)),
    ServerStatus: (server) => later(() => serverStatus(st, server)),
    StartCopysseUpdate: (server) => op(() => installCopysseSteps(st, server)),
    StartDeliveryRemove: (server, id) => op(() => deliveryRemoveSteps(st, server, id)),
    ServerChatShow: (req) => later(() => serverChatShow(st, req)),
    DeviceShow: () => later(() => st.manage.device),
    StartDeviceRename: (name) => op(() => deviceRenameSteps(st, name.trim())),
  };
}

export function manageOpsFor(st: MockState, op: StartOp, later: Later): ManageMethods {
  return { ...chatMethods(st, op, later), ...extMethods(st, op, later), ...sessionMethods(st, op, later) };
}
