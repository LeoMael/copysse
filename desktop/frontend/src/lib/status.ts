// Un estado en pocas palabras con su tono (punto de color): cuentas, diagnóstico, preparación…

export type StatusTone = "ok" | "warn" | "danger" | "muted";

export interface Status<T extends StatusTone = StatusTone> {
  label: string;
  tone: T;
}
