// Métodos de la gestión (v0.4.0): conversaciones, skills, sesiones y estado del servidor, y el nombre de este equipo. Los de
// internal/desktop con el mismo nombre; BridgeMethods los incluye.
import type { ChatInfo, ChatList, ChatListReq, ChatRef, ChatTranscript, ChatTrash } from "./chatTypes";
import type { ExtBundle, ExtImportReq } from "./extBundleTypes";
import type {
  ExtCopyReq, ExtDetail, ExtExportReq, ExtFavorite, ExtInventory, ExtMatrix, ExtPullReq, ExtPushReq, ExtRef,
  ExtRemoteRemoveReq, ExtTrash, RemoteExtList,
} from "./extTypes";
import type { AttachCommand, DeviceInfo, ServerChatReq, ServerChatTranscript, ServerSessions, ServerStatus } from "./sessionTypes";

export interface ChatMethods {
  /** Las conversaciones de este equipo (no se conecta). */
  ChatsList(req: ChatListReq): Promise<ChatList>;
  /** Los datos exactos: lee su registro entero. */
  ChatInfo(ref: ChatRef): Promise<ChatInfo>;
  /** Una página del chat: `limit` mensajes (0 = 200, máx. 1000) desde `from` (1 = el primero; negativo: los últimos -from). */
  ChatShow(ref: ChatRef, from: number, limit: number): Promise<ChatTranscript>;
  /** A la papelera (30 días), todas o ninguna: op:confirm normal session_rm. Se rechaza si alguna está abierta o traspasada. */
  StartChatsRemove(refs: ChatRef[]): Promise<string>;
  /** A la papelera las de `req` sin usar desde hace req.olderThanDays (obligatorio): las que no se pueden mover se quedan. */
  StartChatsPrune(req: ChatListReq): Promise<string>;
  ChatsTrash(): Promise<ChatTrash>;
  /** Devuelve a su sitio las de esos ids de papelera, sin pisar nada y sin preguntar. */
  StartTrashRestore(ids: string[]): Promise<string>;
  /** Como StartTrashRestore, para las que tienen `problem`: devuelve lo que falta y lo que choca queda al lado, con otro nombre. */
  StartTrashRecover(ids: string[]): Promise<string>;
  /** Borra para siempre lo que lleva en la papelera al menos esos días (0 = todo): op:confirm de peligro trash_empty con `trash`. */
  StartTrashEmpty(olderThanDays: number): Promise<string>;
}

export interface ExtMethods {
  /** Todas las extensiones de todas las herramientas y cuentas ("" = sin las de ningún proyecto). */
  ExtList(project: string): Promise<ExtInventory>;
  /** En qué cuentas está cada una y si es igual ("" en tool = todas las herramientas). */
  ExtMatrix(tool: string): Promise<ExtMatrix>;
  /** file "" = el principal (SKILL.md o el único). */
  ExtShow(ref: ExtRef, file: string): Promise<ExtDetail>;
  /** Copia a otra cuenta o herramienta: op:confirm apply; runs_code (con `code`) y with_secrets (con `secrets`) de peligro. */
  StartExtCopy(req: ExtCopyReq): Promise<string>;
  /** Qué trae un archivo y qué ejecuta, sin instalar nada; index: la que se ve entera (0 = ninguna, salvo que traiga una sola). */
  ExtInspect(path: string, index: number, file: string): Promise<ExtBundle>;
  DefaultExtExportPath(tool: string): Promise<string>;
  /** A un archivo .copysse; `passphrase` solo con req.withSecrets (no se guarda). */
  StartExtExport(req: ExtExportReq, passphrase: string): Promise<string>;
  /** De un archivo .copysse de extensiones; `passphrase` solo con req.withSecrets. */
  StartExtImport(req: ExtImportReq, passphrase: string): Promise<string>;
  /** A la papelera (30 días): op:confirm normal ext_rm, una por cuenta. Solo lo tuyo. */
  StartExtRemove(refs: ExtRef[]): Promise<string>;
  ExtTrash(): Promise<ExtTrash>;
  StartExtTrashRestore(ids: string[]): Promise<string>;
  /** Como StartExtTrashRestore, para las que tienen `problem`: vuelven tal como estén. */
  StartExtTrashRecover(ids: string[]): Promise<string>;
  /** op:confirm de peligro trash_empty con `trash`. */
  StartExtTrashEmpty(olderThanDays: number): Promise<string>;
  ExtFavorites(): Promise<ExtFavorite[]>;
  /** Marca o desmarca (por tipo y nombre) y devuelve las que hay. */
  ExtFavoriteSet(kind: string, name: string, on: boolean): Promise<ExtFavorite[]>;
  /** A un workspace: op:confirm ext_push; with_secrets de peligro. */
  StartExtPush(req: ExtPushReq): Promise<string>;
  /** De un workspace: op:confirm ext_pull (normal) y runs_code y ext_plugin (de peligro, con `code`). */
  StartExtPull(req: ExtPullReq): Promise<string>;
  ExtRemoteList(server: string, space: string): Promise<RemoteExtList>;
  /** ref: RemoteExt.ref. Se baja y se descifra en una carpeta temporal que se borra. */
  ExtRemoteShow(server: string, space: string, ref: string, file: string): Promise<ExtDetail>;
  /** Del servidor, con todas sus versiones: op:confirm de peligro server_ext_rm con `remove`. */
  StartExtRemoteRemove(req: ExtRemoteRemoveReq): Promise<string>;
}

export interface SessionMethods {
  /** Lo que hay abierto en el servidor ("" = el de por defecto); con all, también las conversaciones cerradas. */
  ServerSessions(server: string, all: boolean): Promise<ServerSessions>;
  /** La orden para entrar en un traspaso (está en tmux), para copiar. */
  ServerSessionAttach(server: string, id: string): Promise<AttachCommand>;
  /** id: RemoteHandoff.id, RemoteChat.ref o RemoteProc.ref. op:confirm handoff_stop (normal) o server_stop (peligro), con `stop`. */
  StartServerSessionStop(server: string, id: string): Promise<string>;
  /** id: RemoteChat.ref. A la papelera de allí: op:confirm normal server_session_rm. */
  StartServerSessionRemove(server: string, id: string): Promise<string>;
  ServerStatus(server: string): Promise<ServerStatus>;
  /** Sube al servidor el copysse de aquí si allí falta, es más antiguo o no se sabe (op:confirm normal install_copysse). Uno que dice ser igual o más
   *  nuevo y no se comporta como tal se cambia con op:confirm de peligro reinstall_copysse. */
  StartCopysseUpdate(server: string): Promise<string>;
  /** Borra del servidor una entrega de cuenta: op:confirm normal server_account_rm. */
  StartDeliveryRemove(server: string, id: string): Promise<string>;
  ServerChatShow(req: ServerChatReq): Promise<ServerChatTranscript>;
  DeviceShow(): Promise<DeviceInfo>;
  /** Lo ya subido conserva el nombre de antes, que queda como alias. No pregunta nada. */
  StartDeviceRename(name: string): Promise<string>;
}

export type ManageMethods = ChatMethods & ExtMethods & SessionMethods;
