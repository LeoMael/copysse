// Package claude es el adaptador de Claude Code: catálogo de sesiones
// (projects/<carpeta codificada>/<id>.jsonl y su carpeta hermana),
// planificación de exportaciones e importaciones sobre internal/fsplan e
// infra/pathmap, autenticación (token, credenciales y Llavero de macOS) y
// layout de cuentas (CLAUDE_CONFIG_DIR).
//
// Los planificadores no escriben nada: PlanExport devuelve qué empaquetar y
// PlanImport un fsplan.Plan declarativo. La única escritura directa es la de
// AuthProvider.Import (token, .credentials.json o Llavero), siempre atómica
// y con respaldo de lo que reemplaza.
//
// Regla de oro de los secretos: solo viajan por variables de entorno, stdin
// o archivos 0600; nunca por argv ni en mensajes de error.
package claude
