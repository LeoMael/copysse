// Tipos del contrato (DESKTOP_BRIDGE.md, ampliación aprobada por el arquitecto). Mismo nombre en Go y en TS.
// Preparar este equipo (SetupPlan / StartSetup / FirstRun): todo lo necesario se pide al principio.
export interface SetupItem {
  id: string;
  title: string;
  /** Qué hace y por qué. */
  detail: string;
  /** Hace falta en este equipo (se marca por defecto). */
  needed: boolean;
  /** Necesita permisos de administrador. */
  needsAdmin: boolean;
  /** "" = se puede hacer; si no, por qué no (p. ej., política de la empresa): se muestra deshabilitado. */
  blocked: string;
}
