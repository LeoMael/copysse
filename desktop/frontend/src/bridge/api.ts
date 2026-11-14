import type {
  Account,
  AddAccountReq,
  AuthExportMode,
  ExportReq,
  ImportReq,
  Line,
  OpEvent,
  BundleSummary,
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

  Answer(opId: string, confirmId: string, yes: boolean): Promise<void>;
  Cancel(opId: string): Promise<void>;
}

/** Puente completo: métodos + suscripción a eventos del runtime. */
export interface Bridge extends BridgeMethods {
  /** Se suscribe a op:review/op:confirm/op:done/op:error. Devuelve la función para desuscribirse. */
  onOpEvent(handler: (ev: OpEvent) => void): () => void;
  /**
   * Archivos soltados sobre la ventana (rutas absolutas). No es un método del contrato:
   * en Wails sale del runtime (OnFileDrop); en el simulado, del drop de HTML5.
   */
  onFileDrop(handler: (paths: string[]) => void): () => void;
}
