// Package agy es el adaptador EXPERIMENTAL de Antigravity CLI (agy) para
// internal/app.
//
// Lo que hay y lo que no:
//
//   - Cuentas: cada cuenta adicional usa ~/.gemini-copysse-<nombre>, con
//     --gemini_dir y AGY_CLI_FORCE_FILE_TOKEN_STORAGE=1 (agy >= 1.5.16).
//     LoginAuto ejecuta el OAuth oficial mediante agy acp --login. La
//     principal conserva su llavero nativo. No se implementa AuthProvider:
//     aún no se copian las credenciales entre equipos.
//   - Conversaciones (app.SessionCatalog): se leen sin abrir SQLite:
//     conversations/<uuid>.db (+ -wal, -shm), brain/<uuid>/ y
//     annotations/<uuid>*. El espacio de trabajo y el título salen de
//     cache/last_conversations.json (documentado como "espacio de trabajo →
//     última conversación", manda) y cache/conversation_metadata.json (sin
//     documentar). Al reanudar, agy consulta al servidor que la conversación
//     existe [DOC], así que puede fallar en otro equipo o con otra cuenta.
//
// # Paquete (app.SessionExporter)
//
// Rutas internas: agy/conversations/<id>.db, agy/conversations/<id>.db-wal
// (si existe; el -shm no, SQLite lo reconstruye), agy/brain/<id>/… (archivo a
// archivo, sin enlaces) y agy/annotations/<id>…. PlanExport no escribe nada.
//
// # Importar (app.SessionImporter)
//
// PlanImport rechaza cualquier otra ruta, un ID que no sea UUID o una
// conversación sin su base, y devuelve un fsplan.Plan (ver importer.go):
// conversaciones nuevas con KeepExisting; existentes, sin Force, se conservan
// (aviso WarnPartial; si no queda nada que instalar, ErrExists); con Force,
// Replace con respaldo, y lo que el paquete no trae (-wal, -shm, brain,
// anotaciones) se aparta al respaldo con fsplan.MoveToBackup. Siempre añade el
// aviso ExperimentalWarning (WarnExperimental) y la confirmación
// domain.ConfirmExperimental; con reemplazos, ConfirmReplace. No toca
// last_conversations.json: para reanudar, Tool.ResumeArgs (app.Resumer) da
// `agy --conversation <id>` (present añade el cd al espacio de trabajo).
//
// # Extensiones (fase 1: skills, reglas y agentes)
//
// Las extensiones de usuario de agy NO viven en la carpeta de datos sino en
// la raíz config de su perfil (hermana de antigravity-cli; Tool.ConfigDir
// la inyecta en pruebas). Las cuentas adicionales usan ScopeAccount; la
// principal comparte ScopeMachine con las otras superficies de agy. Ver
// ext_paths.go para qué se lee y ext_plan*.go para qué se escribe. El
// adaptador nunca escribe: devuelve un fsplan.Plan con contenido en línea.
//
// Archivos: tool.go, store.go (carpeta e IDs), catalog.go y cache.go
// (lectura), sessions.go (catálogo), exporter.go, bundlecheck.go (validación
// del paquete), importer.go (plan fsplan), guide.go (textos).
package agy
