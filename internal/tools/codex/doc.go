// Package codex es el adaptador de copysse para OpenAI Codex CLI. Implementa
// app.Tool, app.SessionCatalog, app.SessionExporter, app.SessionImporter,
// app.AuthProvider, app.AccountProvisioner y app.AccountLayout (CODEX_HOME).
//
// # Formato en disco (visto en Codex CLI 0.104 y 0.167)
//
//	$CODEX_HOME/
//	  auth.json                 credenciales en modo "file" (0600)
//	  config.toml               cli_auth_credentials_store = file|keyring|auto|ephemeral
//	  session_index.jsonl       {"id","thread_name","updated_at"}; solo crece, gana la última línea
//	  sessions/YYYY/MM/DD/rollout-YYYY-MM-DDThh-mm-ss-<uuid>.jsonl
//	  archived_sessions/rollout-….jsonl
//	  state_*.sqlite, logs_*.sqlite …  índices que Codex reconstruye desde los
//	                            rollouts: copysse NUNCA los copia
//
// La primera línea de un rollout es {"type":"session_meta","payload":{"id",
// "timestamp","cwd","cli_version","originator","source",…}}. Los subagentes
// llevan además payload.parent_thread_id y viajan siempre con su sesión. Las
// carpetas de trabajo aparecen en las rutas de clave de CwdKeyPaths, que se
// traducen con infra/pathmap al importar en otra carpeta.
//
// Paquete .copysse (Manifest.Tool = "codex"): codex/sessions/<YYYY/MM/DD/…>
// por rollout y codex/session_index.jsonl con la última línea de índice
// (saneada) de cada sesión exportada. Al importar, esas líneas (o, si el
// paquete no las trae, el título del manifiesto) se añaden al índice de
// destino con fsplan.AppendMissingLines; con Force, las copias previas del mismo
// ID se reemplazan o se apartan al respaldo (fsplan.MoveToBackup).
//
// El adaptador solo planifica: las escrituras de sesiones son operaciones de
// fsplan. La única excepción es AuthProvider.Import, que escribe auth.json
// con el secretwrite.Writer inyectado (escritura atómica, con respaldo).
// Copiar auth.json es «Copiar mi sesión»: los dos equipos comparten la
// sesión y, como Codex rota el refresh token, uno puede quedarse fuera
// (Gestión → Cuentas lo dice y se vuelve a copiar).
package codex
