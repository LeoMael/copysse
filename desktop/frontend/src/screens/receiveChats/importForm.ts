export interface ImportForm {
  /** "" = la misma carpeta que en el otro equipo (la que dice el paquete). */
  destCwd: string;
  /** "" = la que diga el paquete / la principal. */
  tool: string;
  account: string;
  /** null = lo que traiga el paquete (si lo trae, se aplica). */
  withMemory: boolean | null;
  withCheckpoints: boolean | null;
  force: boolean;
  noRewrite: boolean;
  dryRun: boolean;
}

export const EMPTY_IMPORT: ImportForm = {
  destCwd: "", tool: "", account: "", withMemory: null, withCheckpoints: null, force: false, noRewrite: false, dryRun: false,
};
