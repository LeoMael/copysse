export interface ImportForm {
  path: string;
  /** "" = la misma carpeta que en el otro equipo (la que dice el paquete). */
  destCwd: string;
  otherFolder: boolean;
  tool: string;
  account: string;
  withMemory: boolean;
  withCheckpoints: boolean;
  force: boolean;
  noRewrite: boolean;
  dryRun: boolean;
}

export const EMPTY_IMPORT: ImportForm = {
  path: "", destCwd: "", otherFolder: false, tool: "", account: "",
  withMemory: false, withCheckpoints: false, force: false, noRewrite: false, dryRun: false,
};
