// Package sys reúne lo que depende del sistema operativo y no es de ninguna
// herramienta: carpetas de copysse (configuración, estado y respaldos), la
// carpeta Documentos, información de git, procesos vivos y la confirmación
// sí/no por la terminal.
//
// Lo propio de cada herramienta se queda en su adaptador y Sanitize vive en
// infra/text. FilePerms implementa app.FilePerms para Doctor y
// TerminalConfirmer, app.Confirmer.
package sys
