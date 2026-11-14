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

/** Métodos expuestos por internal/desktop (mismos nombres que en Go). */
export interface BridgeMethods {
  Tools(): Promise<Tool[]>;
  Accounts(tool: string): Promise<Account[]>;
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
