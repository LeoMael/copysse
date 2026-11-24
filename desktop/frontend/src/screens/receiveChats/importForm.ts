export interface ImportForm {
  /** Dónde está el proyecto aquí: en la misma ruta que en el otro equipo o en otra carpeta (destCwd). */
  where: "same" | "other";
  /** La carpeta elegida con «En otra carpeta» ("" = aún ninguna). */
  destCwd: string;
  /** Traerlas a la cuenta elegida aquí; si no (por omisión), a la que diga el paquete o a la principal. */
  override: boolean;
  /** null = lo que traiga el paquete (si lo trae, se aplica). */
  withMemory: boolean | null;
  withCheckpoints: boolean | null;
  force: boolean;
  noRewrite: boolean;
  dryRun: boolean;
}

export const EMPTY_IMPORT: ImportForm = {
  where: "same", destCwd: "", override: false, withMemory: null, withCheckpoints: null, force: false, noRewrite: false, dryRun: false,
};

/** La carpeta que se manda al backend: "" = la misma que en el otro equipo. */
export function destOf(form: ImportForm): string {
  return form.where === "other" ? form.destCwd : "";
}

/** Falta elegir la carpeta: se marcó «En otra carpeta» y aún no hay ninguna. */
export function missingFolder(form: ImportForm): boolean {
  return form.where === "other" && !form.destCwd;
}
