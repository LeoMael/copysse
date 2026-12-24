import type {
  Account,
  AddAccountReq,
  AuthExportMode,
  ExportReq,
  ImportReq,
  Line,
  OpEvent,
  BundleSummary,
  FileKind,
  Check,
  ProvisionItems,
  TokenSetup,
  SessionList,
  Tool,
} from "./types";
import type { SetupItem } from "./setupTypes";
import type { AccountUsage } from "./usageTypes";
import type { AccountPullReq, AccountPushReq, Delivery, HubList, PullReq, PushReq, Server, ServerSetupReq } from "./serverTypes";
import type { PushPreview, SSHKeyInfo, TeamEntry, TeamInitReq, TeamJoinReq } from "./teamTypes";
import type { ChatRemoveReq, ChatVersions, ServerContent, StoredChatRef } from "./contentTypes";
import type { ManageMethods } from "./manageApi";
import type { ConnectMethods } from "./connectTypes";
import type { WorkspaceMethods } from "./workspaceTypes";
import type { HandoffBackReq, HandoffEntry, HandoffPlan, HandoffReq, ServerRunReq } from "./handoffTypes";

/** Métodos expuestos por internal/desktop (mismos nombres que en Go). */
export interface BridgeMethods extends ManageMethods, ConnectMethods, WorkspaceMethods {
  Tools(): Promise<Tool[]>;
  Accounts(tool: string): Promise<Account[]>;
  /** Límites de uso de las cuentas de tool ("" = de todas): solo lo que cada herramienta dejó en disco. */
  AccountsUsage(tool: string): Promise<AccountUsage[]>;
  /**
   * Pregunta en vivo lo que le queda a una cuenta que no lo apunta (state "live", Antigravity): usa su sesión, sin gastar
   * turnos ni dejar nada en su carpeta. Solo al pulsar «Consultar» o si en Ajustes se eligió «Automático».
   */
  AccountUsageProbe(tool: string, name: string): Promise<AccountUsage>;
  Sessions(tool: string, account: string, project: string, all: boolean): Promise<SessionList>;
  DefaultExportPath(tool: string, account: string, project: string): Promise<string>;
  DefaultAuthExportPath(tool: string, account: string, mode: AuthExportMode): Promise<string>;
  InspectBundle(path: string): Promise<BundleSummary>;
  /** Qué contiene el archivo, por su contenido (no por la extensión). */
  DetectFile(path: string): Promise<FileKind>;
  Doctor(): Promise<Line[]>;
  DoctorChecks(): Promise<Check[]>;
  TokenSetupInfo(tool: string, account: string): Promise<TokenSetup>;
  AuthStatus(tool: string, account: string): Promise<Line[]>;
  ProvisionItems(tool: string): Promise<ProvisionItems>;
  PickFile(title: string, pattern: string): Promise<string>;
  PickDir(title: string): Promise<string>;
  SaveFile(title: string, defaultName: string): Promise<string>;
  /** Todo lo que puede hacer falta preparar en este equipo (se muestra y se elige al principio). */
  SetupPlan(): Promise<SetupItem[]>;
  /** true la primera vez que se abre la app en este equipo (se muestra "Preparar este equipo"). */
  FirstRun(): Promise<boolean>;

  StartExport(req: ExportReq): Promise<string>;
  StartImport(req: ImportReq): Promise<string>;
  StartAddAccount(req: AddAccountReq): Promise<string>;
  StartRemoveAccount(tool: string, name: string, logout: boolean): Promise<string>;
  StartUseAccount(tool: string, name: string): Promise<string>;
  StartTokenInstall(tool: string, account: string, token: string): Promise<string>;
  StartAuthExport(tool: string, account: string, mode: AuthExportMode, out: string, passphrase: string): Promise<string>;
  StartAuthImport(path: string, tool: string, account: string, passphrase: string): Promise<string>;
  StartAuthSend(tool: string, account: string, host: string, remoteAccount: string, mode: AuthExportMode): Promise<string>;
  StartFix(fixId: string): Promise<string>;
  /** Crea la llave sin terminal (PTY en el backend) y la guarda. La llave nunca cruza el puente. */
  StartTokenSetup(tool: string, account: string): Promise<string>;
  /**
   * Inicia sesión en una cuenta sin terminal: op:open_url (el enlace se muestra, nunca se abre solo),
   * op:input si hace falta un código, op:done / op:error (con fallback = hacerlo en una terminal).
   */
  StartAccountLogin(tool: string, account: string): Promise<string>;
  /** Crea `count` cuentas numeradas seguidas (claude2, claude3…); las líneas del resultado dicen cuáles. */
  StartAddAccounts(tool: string, count: number): Promise<string>;
  /** Comprobación real con el servicio (gasta un poco de la cuota): no solo el estado local. */
  StartLiveCheck(tool: string, account: string): Promise<string>;
  /** Prepara los elementos elegidos de SetupPlan con una sola confirmación al principio. */
  StartSetup(ids: string[]): Promise<string>;

  // Servidor propio (DESKTOP_BRIDGE.md, «Ampliación: servidor propio»).
  /** Los servidores registrados en este equipo (no se conecta). */
  Servers(): Promise<Server[]>;
  /** Revisa el servidor con una conexión, sin cambiar nada ("" = el de por defecto). */
  ServerChecks(name: string): Promise<Check[]>;
  /** Lo que hay en un workspace o en un grupo frente a este equipo, sin bajar nada (pull --list). */
  HubList(req: PullReq): Promise<HubList>;
  /** Registro de entregas de cuenta de un workspace (sin secretos). */
  Deliveries(server: string, space: string): Promise<Delivery[]>;
  /** Usuario dedicado sin contraseña ni sudo (confirmación de peligro); la de sudo llega por op:input secreto. */
  StartServerSetup(req: ServerSetupReq): Promise<string>;
  /** Lo olvida en este equipo; con purge borra antes su almacén (confirmación de peligro). */
  StartServerRemove(name: string, purge: boolean): Promise<string>;
  /** Revisa y, si los permisos del almacén están abiertos, ofrece corregirlos. */
  StartServerCheck(name: string): Promise<string>;
  StartPush(req: PushReq): Promise<string>;
  /** op:done.resume trae el comando para continuar cada conversación. */
  StartPull(req: PullReq): Promise<string>;
  /** Doble cifrado; la frase de entrega viaja una vez y no se guarda. Confirmaciones de peligro. Con req.noPassphrase va "" y pide además no_delivery_passphrase (y keep_no_passphrase con keep). */
  StartAccountPush(req: AccountPushReq, deliveryPassphrase: string): Promise<string>;
  StartAccountPull(req: AccountPullReq, deliveryPassphrase: string): Promise<string>;

  // Lo que hay en tu servidor (DESKTOP_BRIDGE.md, «Ampliación: lo que hay en tu servidor»).
  /** Los traspasos y lo guardado en cada workspace y grupo ("" = el último usado), sin cambiar nada; cada bloque con su error. */
  ServerShow(server: string): Promise<ServerContent>;
  /** Las versiones guardadas de una conversación, la última primero. */
  ServerChatVersions(ref: StoredChatRef): Promise<ChatVersions>;
  /** Borra del servidor esas conversaciones (nunca las de aquí): op:review y op:confirm de peligro server_chat_rm con `remove`. */
  StartChatRemove(req: ChatRemoveReq): Promise<string>;

  // Grupos (DESKTOP_BRIDGE.md, «Ampliación: servidor propio, fase 2»).
  /** Los grupos de los servidores de grupo registrados aquí, con su consentimiento (una conexión por grupo). */
  TeamList(): Promise<TeamEntry[]>;
  /** Lo que subiría StartPush, sin subir ni preguntar nada: en un grupo, con los posibles secretos (tipo y recuento). */
  HubPushPreview(req: PushReq): Promise<PushPreview>;
  /** Crea el grupo (frase nueva) y te une; con admin, antes prepara su usuario en el servidor. Consentimiento de peligro. */
  StartTeamInit(req: TeamInitReq, groupPassphrase: string): Promise<string>;
  /** Te une con la frase del grupo; con la llave ya aquí, sin frase, solo da el consentimiento. Con host, antes lo registra. */
  StartTeamJoin(req: TeamJoinReq, groupPassphrase: string): Promise<string>;
  /** Tu llave pública ssh (la que usaría copysse), sin crear nada; found:false si no hay ninguna. */
  SSHKey(): Promise<SSHKeyInfo>;
  /** Crea la llave dedicada si no hay ninguna (op:confirm); si ya hay una, no crea nada. La privada nunca cruza el puente. */
  StartSSHKeyCreate(): Promise<string>;
  /** Sale del grupo en este equipo: quita el servidor del grupo (nunca borra su almacén). Solo vale para un servidor de grupo. */
  StartTeamLeave(server: string): Promise<string>;
  /** Las llaves de un grupo (con admin y team de req), sin cambiar nada ni confirmar; op:done.memberKeys trae sus nombres. */
  StartTeamMembers(req: ServerSetupReq): Promise<string>;

  // Pasar el trabajo al servidor (DESKTOP_BRIDGE.md, «Ampliación: servidor propio, fase 3»).
  /** handoff --dry-run: revisa el servidor y dice qué se haría, sin pasar ni preguntar nada. Un fallo de la revisión no rechaza. */
  HandoffPreview(req: HandoffReq): Promise<HandoffPlan>;
  /** Pasa el trabajo: op:review, op:confirm (handoff_token, with_file y replace de peligro) y op:done.handoff con la orden para ver el agente. */
  StartHandoff(req: HandoffReq): Promise<string>;
  /** Usa en el servidor una conversación guardada en él; como StartHandoff, con la confirmación server_run. secret: la frase de algo suelto ("" si no lleva). */
  StartServerRun(req: ServerRunReq, secret: string): Promise<string>;
  /** Los traspasos de este equipo con lo que dice cada servidor (una conexión por servidor). */
  HandoffStatus(): Promise<HandoffEntry[]>;
  /** Trae el trabajo de vuelta: op:review, op:confirm (keep_auth y memory de peligro; «No» a memory trae lo demás) y op:done.back (también con conflictos). */
  StartHandoffBack(req: HandoffBackReq): Promise<string>;
  /** Sube al servidor el copysse que va junto a la app si allí falta o es antiguo (confirmación normal). */
  StartInstallCopysse(server: string): Promise<string>;

  Answer(opId: string, confirmId: string, yes: boolean): Promise<void>;
  /** Responde a op:choose. Cancelar la elección es Cancel(opId). */
  Choose(opId: string, chooseId: string, optionId: string): Promise<void>;
  Cancel(opId: string): Promise<void>;
  /** Responde a op:input. Si era secreto, el valor viaja una sola vez y no se guarda. */
  Input(opId: string, inputId: string, value: string): Promise<void>;
}

/** Puente completo: métodos + suscripción a eventos del runtime. */
export interface Bridge extends BridgeMethods {
  /** Se suscribe a todos los OP_EVENT_NAMES. Devuelve la función para desuscribirse. */
  onOpEvent(handler: (ev: OpEvent) => void): () => void;
  /**
   * Archivos soltados sobre la ventana (rutas absolutas). No es un método del contrato:
   * en Wails sale del runtime (OnFileDrop); en el simulado, del drop de HTML5.
   */
  onFileDrop(handler: (paths: string[]) => void): () => void;
  /**
   * Abre una URL https:// en el navegador del sistema. No es un método del contrato: en Wails es
   * runtime.BrowserOpenURL (si está disponible); en el simulado no hace nada.
   */
  openURL(url: string): void;
}
