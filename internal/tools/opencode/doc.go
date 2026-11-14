// Package opencode es el adaptador de OpenCode para internal/app: un
// envoltorio fino sobre sus comandos nativos. copysse no lee ni escribe la
// base SQLite de opencode (~/.local/share/opencode/opencode.db): todo pasa
// por el ejecutable, con argv (nunca por una shell) y con stdin vacío para
// que no abra selectores interactivos.
//
// # Puertos
//
//	t := opencode.New(&opencode.Client{...})   // nil = valores por defecto
//	app.Tool               ID, Detect (opencode --version), Layout() = nil
//	app.SessionCatalog     opencode session list --format json, en q.Cwd
//	app.SessionExporter    PlanExport: opencode session export ID → ExportEntry.Data
//	app.NativeImporter     PlanNativeImport (valida el paquete, no escribe) y
//	                       RunNativeImport (opencode session import [--directory D] FILE)
//	app.AuthProvider       Status (auth list), Export (auth export → Data, con
//	                       avisos sensitive y creds_shared), Import (auth import < Data)
//	app.CredentialSwitcher Credentials, SwitchCredential, LogoutCredential
//	                       (opencode auth list/switch/logout)
//	app.LoginGuider        LoginGuide
//	app.Resumer            ResumeArgs: opencode -s ID (present añade el cd)
//	app.AuthModesDescriber AuthModes (solo creds)
//
// No implementa app.SessionImporter: su contrato exige un fsplan.Plan y la
// importación de opencode solo existe como comando nativo. Las "cuentas" de
// opencode son credenciales nativas por proveedor, no carpetas: Layout es nil.
//
// # PlanExport
//
// opencode no deja leer una sesión sin su CLI, así que PlanExport ejecuta
// `opencode session export ID` y guarda la salida en memoria
// (app.ExportEntry.Data → opencode/sessions/<id>.json en el paquete, como
// mucho 256 MiB por sesión). No escribe nada en disco.
//
// # Comportamiento observado en opencode 2.2.5 (carpetas aisladas)
//
//   - `session list` solo muestra las sesiones del proyecto del directorio
//     actual (no hay --all). JSON: [{id, title?, updated, created (ms Unix),
//     projectId, directory}]; title falta si la sesión no tiene título.
//     Por eso ListSessions con All y FindSession ven solo el proyecto de la
//     carpeta actual del proceso.
//   - `session export ID` escribe {info, messages} en stdout y funciona
//     desde cualquier carpeta. Con un ID que no existe sale con código 1
//     ("Session not found").
//   - `session import` no pisa nada: si la sesión ya existe imprime
//     "Session already exists" y sale con código 0.
//   - `auth list --format json`: [{id, name, connections: [{type, id, label,
//     method}]}]. No indica la credencial activa; `auth export` sí ("active").
//   - `auth export` escribe JSON con los secretos en claro; "[]" si no hay.
//   - `auth import` (de un archivo o de stdin) no pisa credenciales
//     existentes ("Imported 0 credentials, skipped 2 already present").
//   - Los mensajes de `auth import` y `session import` salen por stderr; los
//     de `auth switch/logout`, por stdout. Client lee los dos.
//   - `auth switch/logout` sin credencial y sin terminal fallan (código 1)
//     en vez de abrir el selector.
//   - Los subcomandos auth y session hablan con el servicio de fondo de
//     opencode, que corre con el entorno del usuario. Con XDG_DATA_HOME u
//     OPENCODE_DB distintos hay que pasar --standalone (servidor privado);
//     Client lo hace solo si Env no está vacío (o con Standalone).
//     `--version` y `debug paths` no aceptan --standalone.
//
// # Seguridad
//
// Los secretos de `auth export` van del stdout de opencode directamente a
// SecretPayload.Data (con un límite de tamaño); nunca pasan por argv,
// archivos, logs ni mensajes de error. Al importar van por stdin. Los
// mensajes de error se toman de stderr, limitados y saneados. Los argumentos
// posicionales que empiezan por "-" y los IDs que no son "ses_…" se
// rechazan.
//
// Archivos: client.go, exec.go (ejecución), args.go (validación y limpieza),
// sessions_cli.go y auth_cli.go (comandos), tool.go, catalog.go,
// exporter.go, exportinfo.go, auth.go, switch.go, native_import.go, guide.go.
package opencode
