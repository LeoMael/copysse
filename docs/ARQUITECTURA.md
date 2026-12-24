# Arquitectura de copysse

Documento normativo. Todo código nuevo o refactorizado lo cumple, y una revisión que lo incumpla se rechaza.
Fecha: 2026-11-13.
De un vistazo: [diagrama interactivo de la arquitectura](diagrama-arquitectura.html), con un recorrido animado por escenario.

## 1. Principios

- **Arquitectura hexagonal** (puertos y adaptadores). Las dependencias apuntan hacia dentro: `cmd/ui → app → ports ← adaptadores (tools/*) → infra`. Ningún paquete interno importa `cmd` ni `ui`.
- **SOLID aplicado:**
  - **S:** un archivo = una responsabilidad. El comando no planifica, el planificador no escribe en disco y el instalador no decide.
  - **O:** añadir una herramienta = añadir un adaptador en `internal/tools/<x>` y registrarlo. Ni `app`, ni `cmd`, ni `ui` cambian.
  - **L:** cualquier adaptador cumple el contrato de su puerto. Se verifica con tests de contrato comunes en `internal/app/contracttest`.
  - **I:** puertos pequeños (catálogo, exportador, importador, autenticación, layout de cuentas). Una herramienta implementa solo los que soporta y la app los descubre con type assertion.
  - **D:** `app` depende de interfaces. Las implementaciones se inyectan en `internal/compose`, la única raíz de composición, que comparten la CLI, la TUI y la app de escritorio.
- **Lógica de transferencia única:** empaquetar, extraer, staging, respaldo, commit, rollback, mtime y reescritura de rutas existen **una sola vez** en `infra`. Los adaptadores solo describen *qué* archivos y *qué* transformación; nunca *cómo* escribir.
- **Presentación única:** la CLI y la TUI muestran los mismos planes con `internal/present`. Ninguna formatea avisos por su cuenta.

## 2. Paquetes

Estado real a 2026-12-24 (v0.5.0):

```
cmd/copysse/              CLI fina: flags → caso de uso → present. Un signal.NotifyContext por comando.
desktop/                  App de escritorio (Wails v2): main.go (tags desktop/dev/bindings), frontend/ (React)
internal/compose/         ÚNICA raíz de composición (registro, infra, servicios app); la usan cmd, ui y desktop
internal/desktop/         Puente Go↔JS según docs/DESKTOP_BRIDGE.md (DTOs, ops con eventos, Confirmer); no importa Wails
internal/ui/              TUI (Bubble Tea v2): solo app + present
internal/present/         Render único (present.Lines tipadas): planes, avisos, tablas, ResumeLine, Doctor
  jsonv1/                 tipos JSON estables de --json ("v":1) y códigos de salida (docs/SERVIDOR.md §7)
internal/app/             Casos de uso y puertos
  ports*.go               puertos de adaptador y de infraestructura
  sessions*.go, import_dest.go   listar, exportar, inspeccionar e importar (destino resuelto y confirmado aquí)
  accounts*.go            AccountResolver, Accounts, ShellSetup, Credentials, AccountOverview
  chats*.go, trash.go     Chats: listar, leer y mandar a la papelera las conversaciones de este equipo (§8)
  ext_*.go                Extensions (EXTENSIONES.md §4) y Skills: ver, borrar, favoritas y servidor
  servers*.go, hub*.go, team*.go, spaces.go   servidor propio, almacén y grupos (docs/SERVIDOR.md)
  workspaces*.go, loose*.go   workspaces, emparejar otro equipo y lo suelto (docs/API_v0.5.0.md)
  handoff*.go             pasar el trabajo, aquí y en el servidor; servers_sessions*.go, lo que hay abierto allí
  handoff_run.go, handoff_origin.go   usar en el servidor lo guardado allí y guardarlo al volver
  device.go               Devices: el nombre fijo de este equipo
  auth*.go, doctor*.go    inicio de sesión, revocación y diagnóstico
  contracttest/           contratos comunes a todos los adaptadores (+ mutantes que deben fallar)
  apptest/                fakes compartidos, solo para tests
internal/domain/          Tipos puros sin E/S
internal/fsplan/          Vocabulario declarativo de planes (Op, Put, PutTree, Plan, Policy, Result…); solo stdlib
internal/ids/             Validación de identificadores (UUID)
internal/tools/
  registry.go             registro ToolID → Tool (autoridad sobre las herramientas conocidas)
  claude/ codex/          adaptadores completos (sesiones, auth, cuentas, aprovisionamiento)
  opencode/               adaptador sobre la CLI nativa (NativeImporter, CredentialSwitcher)
  agy/                    adaptador experimental (catálogo y export/import de archivos)
internal/infra/
  fsx/                    ejecutor transaccional de planes fsplan (stage, respaldo EXDEV-safe, commit, rollback, mtime)
  pathmap/                mapeo de rutas Unix↔Windows y reescritura JSONL por rutas de clave
  bundle/                 formato .copysse (escribir, extraer, verificar, límites; ProbeManifest sin extraer)
  filekind/               app.FileProbe: qué es un archivo por su contenido (paquete, age o nada)
  installer/              app.Installer sobre fsx (rellena BackupRoot)
  scratch/                carpetas temporales privadas con candado y barrido de las de procesos muertos
  lockfile/               candado exclusivo entre procesos (flock / LockFileEx); el sistema lo suelta al morir el dueño
  trash/                  papelera de conversaciones (app.TrashStore); owned/ dice qué archivos son de una conversación
  jsonlog/                lee registros JSONL sin fiarse: líneas con tope y muestras del principio y del final
  extkit/ extfs/          utilidades de las extensiones; extstore/, su papelera y las favoritas
  secretname/ secretscan/ nombres de archivo que suelen llevar secretos (única lista) y buscador de secretos
  device/                 identidad fija del equipo (<config>/device.json)
  gitsnap/ handoff/       foto del proyecto y su vuelta; lo que viaja al pasar el trabajo
  secret/ secretwrite/    tokens, age, entrada oculta, ACL; escritor único de secretos
  shell/                  funciones zsh/bash/pwsh e instalación en rc/perfil (sin conocimiento de herramientas); directiva de PowerShell
  launcher/               lanzadores de las cuentas extra en ~/.local/bin (claude2, claude2.exe) y su ejecución (multi-call)
  accountsrepo/           registro de cuentas (JSON) y carpetas de cuenta
  setupmark/              marca de "equipo preparado" (app.SetupMarker)
  transport/              ssh con payload por stdin (sobre infra/remote)
  remote/                 el único que lanza ssh: Quote, "--" ante el destino, BatchMode, multiplexado, llaves locales, alias
  askpass/                contesta a ssh la contraseña o la huella por un socket privado (nunca en argv ni en el entorno)
  hub/                    almacén del servidor propio (hub.sh y setup.sh embebidos) y objetos cifrados locales
  hubstate/ serverrepo/   llaves y estado de cada espacio; servidores registrados (docs/SERVIDOR.md)
  sys/                    rutas por SO, git endurecido, Runner único de procesos, procesos vivos, permisos, prompts
  text/                   Sanitize, Trunc, HumanSize, Quote*, Plural
internal/devtools/archcheck/  verificador de las reglas de §4 (make lint / lint-strict)
```

## 3. Puertos (contrato)

```go
package app

type Tool interface {
    ID() domain.ToolID
    Detect(ctx context.Context) (version string, ok bool)
    Layout() AccountLayout
}

// Cada adaptador implementa solo los que soporta (ISP).
type SessionCatalog interface {
    ListSessions(ctx context.Context, acc domain.Account, q SessionQuery) ([]domain.Session, error)
    FindSession(ctx context.Context, acc domain.Account, id string) ([]domain.Session, error)
}
type SessionExporter interface {
    // Describe qué empaquetar; no escribe nada.
    PlanExport(ctx context.Context, acc domain.Account, req ExportRequest) (*ExportPlan, error)
}
type SessionImporter interface {
    // Recibe el paquete ya extraído y verificado; devuelve un fsplan.Plan; no escribe nada.
    PlanImport(ctx context.Context, acc domain.Account, src BundleView, req ImportRequest) (*ImportPlan, error)
}
type AuthProvider interface {
    Status(ctx context.Context, acc domain.Account) (domain.AuthStatus, error)
    Export(ctx context.Context, acc domain.Account, mode domain.AuthMode) (domain.SecretPayload, error)
    Import(ctx context.Context, acc domain.Account, p domain.SecretPayload) (*AuthImportResult, error)
    LoginGuide(acc domain.Account) string
}
type AccountLayout interface {
    Home(name string) (string, error)  // "default" → carpeta principal en runtime
    EnvVar() string                    // CLAUDE_CONFIG_DIR, CODEX_HOME, "" si no aplica
    ResumeCommand(launcher, cwd, id string, shell domain.Shell) string
}

type ExportPlan struct {
    Sessions []domain.Session
    Entries  []bundle.Entry   // ruta en disco → ruta en paquete (+ CutPartialLine)
    Project  domain.Project
    Warnings []domain.Warning
}
type ImportPlan struct {
    Install  fsplan.Plan          // operaciones declarativas: Put/Append/Merge/Backup
    Summary  domain.ImportSummary
    Warnings []domain.Warning
    Confirmations []domain.Confirmation // p. ej. destino tomado del paquete, memoria
}
```

El flujo de importación es siempre el mismo y vive en `app.ImportSessions`:
1. `bundle.Extract` en un temporal, con límites y verificación.
2. Elegir el adaptador por `manifest.tool` y llamar a `PlanImport`.
3. Llamar a `present.ImportPlan` y pedir las confirmaciones.
4. Ejecutar `fsx.Apply`: staging, respaldo de todo, commit, rollback si algo falla, y mtime al momento actual.
5. Mostrar el resultado con `present.ImportResult`.

## 4. Reglas medibles (las comprueba `make lint`, informe, y `make lint-strict`, falla; herramienta: `internal/devtools/archcheck`)

| Regla | Límite |
|---|---|
| Líneas por función (sin tests) | ≤ 50 |
| Líneas por archivo (sin tests) | ≤ 350 |
| Complejidad ciclomática por función | ≤ 12 |
| Archivos en `cmd/copysse` | sin `os.WriteFile`, `os.Rename` ni `exec.Command`; solo flags, llamadas a `app` y `present` |
| Imports prohibidos | `internal/*` → `cmd`, `ui`; `app` → `tools/*` concretos; `domain` → cualquier cosa con E/S |
| Ejecutor de planes | `app`, `present` y `tools/**` no importan `infra/fsx`: usan `fsplan` y ejecutan con `app.Installer`. `fsplan` solo importa stdlib |
| Duplicación | ninguna rutina de staging, respaldo o reescritura fuera de `infra/fsx` y `infra/pathmap` |
| Errores | se envuelven con contexto (`fmt.Errorf("…: %w", err)`); los mensajes al usuario van en español y saneados |
| Tests | cada adaptador pasa `contracttest`; la cobertura de `app` e `infra` es ≥ 80 % |
| Ganchos de prueba (`test-hook`, severidad alta) | una función `…ForTests` solo se usa desde un `_test.go` (`archcheck/testhooks.go`) |
| Choques de mayúsculas (`case-clash`, severidad alta) | en todo el repositorio (no solo Go): ni dos rutas iguales sin distinguir mayúsculas, ni dos archivos de TS/JS cuyo import sin extensión se confunda (`foo.ts` y `Foo.tsx`), que no compilan en Windows ni macOS (`archcheck/caseclash.go`) |

**Pruebas rápidas y completas** (pedido del usuario, 2026-11-25):
- `make test` es para iterar: sin `-race` y con `-p 3`. Eran unos 10 s; con la v0.4.0, `internal/app` sola tarda cerca de un minuto (casi todo, procesos `sh` de las pruebas del almacén, no CPU de Go).
- `make test-full` lleva `-race` y después `make test-ssh`. Se ejecuta una vez antes del commit y es lo que usa CI. Sin cgo: `make test-full RACE=`.
- scrypt sale barato **solo en las pruebas**: `secret.CheapScryptForTests()`, llamado desde `TestMain`, baja los factores a 2^10/2^11. Entra en pánico fuera de un binario de `go test` (`testing.Testing()`), y la regla `test-hook` impide usarlo fuera de un `_test.go`. No hay flag ni variable de entorno. `secret/cost_test.go` comprueba que producción sigue en 2^18 para las cargas y en 2^20 para `key.age`.
- La espera del candado en sshit (1 s en lugar de 15 s) se fija al compilar con `-ldflags -X …/compose.lockWait`.

## 5. Plan de migración

Va por etapas, y los tests verdes son la red de seguridad en cada una:
1. **Esqueleto:** `domain`, `app/ports`, `infra/fsx`, `infra/pathmap`, `infra/text`, `present`, `tools/registry` y `archcheck`, en modo informe (hecho: línea base de 99 incumplimientos el 2026-11-13).
2. **Adaptadores en paralelo:** Claude, Codex, OpenCode y agy pasan a `tools/*` sobre `fsx`/`pathmap`, con tests de contrato. Desaparece la lógica duplicada.
3. **Capa de entrada:** `cmd` y `ui` quedan finos sobre `app` y `present`, y `--tool` sale gratis del registro.
4. **`make lint-strict` en verde**, revisión de arquitectura independiente y actualización de `DISENO.md`.

## 6. Decisiones tomadas en la etapa 1 (2026-11-13)

- `ExportPlan.Entries` es `[]app.ExportEntry` y el manifiesto es `app.Manifest`. Así `app` no depende del formato del paquete, e `infra/bundle` traduce entre ese tipo y el formato en disco.
- Para no crear un ciclo, `app` no llama a `present`. Si el `Confirmer` también implementa `Reviewer`, `app` le entrega cada plan antes de la primera pregunta. La CLI y la TUI implementan `Review` con `present.Preview`.
- `Sessions` recibe un `AccountResolver`, porque la cuenta se resuelve después de extraer, cuando el manifiesto ya dice qué herramienta es.
- El aviso de versión distinta o de herramienta ausente lo construye `present` (`VersionWarning`). `app` solo informa de lo que devuelve `Tool.Detect`.
- La implementación de `Installer` en infra rellena `BackupRoot` (con `platform.NewBackupDir`). `app` solo pasa `Now` y `DryRun`.
- `SecretVault` cifra y descifra los payloads. `TokenStore` guarda los tokens y se inyecta en los adaptadores.
- `fsx`:
  - `SkipIfSame` con contenido distinto aborta todo el plan.
  - `KeepExisting` registra el conflicto y sigue.
  - `PutTree` con `Replace` cambia el directorio entero como una sola unidad.

### 6.1 Cambios de contrato aprobados en la etapa 2 (2026-11-13)

Prevalecen sobre el bloque de puertos de §3 donde lo contradigan.

- **Contenido en línea.** `app.ExportEntry` tiene `Data []byte` además de `Src`, y `fsplan.Put` y `fsplan.AppendMissingLines` también tienen `Data`. Hay que indicar exactamente uno de los dos: `Data` vacío pero no nil es un archivo vacío. `ExportEntry.Validate` y la fase de validación de `fsx.Apply` lo comprueban. `contracttest` acepta entradas con `Src` existente o con `Data`, y operaciones de importación que leen del paquete o en línea.
- **`fsplan.MoveToBackup{Path}`.** Mueve un archivo o una carpeta existentes al respaldo durante la fase de respaldo, nunca los borra.
  - Si la ruta no existe, no hace nada y la ruta queda en `Result.Skipped`.
  - Lo movido aparece en `MovedToBackup`, no en `Written`, y vuelve a su sitio con el rollback.
  - `DryRun` lo informa.
  - La ruta tiene que ser absoluta, y ningún otro destino del plan puede coincidir con ella, estar dentro de ella ni contenerla.
- **`AuthProvider.Export`** devuelve `(domain.SecretPayload, []domain.Warning, error)`. Los avisos llegan a `AuthPreview.Warnings`, y `present.AuthPreview` los muestra antes de confirmar.
- **`LoginGuide`** sale de `AuthProvider` y pasa al puerto opcional `LoginGuider`, que es el que usa `Auth.LoginGuide`.
- **`ResumeHinter`** es un puerto opcional en el `Tool`. Si el `Tool` no lo implementa, se usa `Layout().ResumeCommand`. Si no tiene ninguno de los dos, no hay pista.
- **`NativeImporter`** es un puerto opcional con dos métodos: `PlanNativeImport`, que devuelve un `*NativeImportPlan` (`Summary`, `Warnings`, `Confirmations` y `State`, opaco), y `RunNativeImport`, que devuelve un `*NativeImportResult`.
  - `ImportSessions` prefiere `SessionImporter`. Si el adaptador no lo implementa, usa `NativeImporter` con el mismo flujo de revisión y confirmaciones, y si no implementa ninguno de los dos, devuelve `ErrUnsupported`.
  - `ImportPreview.Native` e `ImportResult.Native` llevan el plan y el resultado nativos.
  - `--dry-run` no ejecuta nada.
  - Las capacidades son `Import` y `NativeImport`.
- **`ExportPlan.Cleanup func() error`** es opcional. `ExportSessions` lo llama siempre (con éxito, error o cancelación, también si la validación del plan falla) y une su error al resultado.
- **`CredentialSwitcher`** es un puerto opcional con `Credentials`, `SwitchCredential` y `LogoutCredential`, y usa el tipo `domain.Credential{Provider, ID, Label, Method, Active}`, que no lleva secretos.
  - Los casos de uso son `Accounts.Credentials`, `Accounts.SwitchCredential` y `Accounts.LogoutCredential`. Este último pide `domain.ConfirmLogoutCred`.
  - `present.CredentialsTable` dibuja la lista.
- **Constantes y capacidades nuevas.**
  - Constantes: `domain.ConfirmExperimental` y `domain.ConfirmLogoutCred`.
  - `domain.Capabilities` gana los campos `NativeImport`, `Credentials` y `LoginGuide`.
  - El registro gana `WithNativeImport`, `WithCredentials` y `WithLoginGuide`.

### 6.2 Conocimiento de cada herramienta fuera de infra (2026-11-14)

Prevalecen sobre §3 donde lo contradigan. Con esto, añadir una herramienta es solo añadir su adaptador y registrarlo en `wire.go`.

- **El registro manda.** `domain` ya no tiene lista cerrada de herramientas: `ToolID.Valid` solo valida la forma del identificador, `tools.Registry` decide cuáles existen, y la ayuda de la CLI y los mensajes de `-t` salen de él. `domain.DefaultTool` es la herramienta sin `-t`. `present.CLIFlags(tool, account)` es la única forma de escribir `-t`/`--account` en un texto (CLI, TUI y present).
- **Puertos opcionales nuevos del `Tool`** (con `app.As`): `TokenEnvVarer` (variable del token de copysse), `SecretFiler` (archivos de credenciales que deben ser 600), `EnvOverrider` (avisos por variables que pisan la sesión) y `TokenGenerator` (lo implementa el adaptador, no `wire.go`). `AccountLayout` gana `MainHome()`, la carpeta principal sin mirar la variable de entorno.
- **`AccountProvisioner`** gana `ProvisionItems() (all, defaults)`: valida las claves en `PlanProvision`, y `AddAccountRequest.CopyDefaults` pide las de por defecto. La copia de configuración de Claude vive en `tools/claude`.
- **`AccountRepo.SetActive`** guarda la cuenta activa de cada herramienta (`accounts.json`, clave `active`). `domain.Account.Active` la marca; la integración de shell genera para ella la función con el nombre de la herramienta a secas, y la de la principal desaparece mientras tanto.
- **`app.Doctor`** sustituye a `infra/doctor`: compone `ToolSource`, `AccountResolver`, `AccountRepo` (`RegistryWarner` opcional), `TokenStore` (`TokenPather`), `ShellIntegration` (`ShellLister`, `ShellStatus`, `ShellRC`) y `FilePerms` (`infra/sys`), y devuelve un `DoctorReport` tipado que dibuja `present.Doctor`.

### 6.3 Contratos de la capa de entrada (2026-11-14)

Prevalecen sobre §3, §6.1 y §6.2 donde lo contradigan.

- **Confirmer por llamada.** Ningún servicio guarda un `Confirmer`: cada caso de uso que pregunta lo recibe como último argumento (`ExportSessions(ctx, tg, req, c)`, `Accounts.Add(ctx, req, c)`, `Auth.Forget(ctx, tg, c)`…). El `Reviewer` se sigue descubriendo en ese `Confirmer`.
- **Dependencias explícitas.** Los servicios se construyen con `app.NewSessions`, `NewAccountResolver`, `NewAccounts`, `NewShellSetup`, `NewCredentials`, `NewAccountOverview`, `NewAuth` y `NewDoctor`, que devuelven `ErrMisconfig` si falta algo. `OutputChecker`, `LocalHost`, `ShellLister`, `ShellRC`, `ShellStatus`, `RegistryWarner` y `TokenPather` (declarado una sola vez, en `app`) son campos tipados, no se descubren con type assertion.
- **Cuentas.** `Accounts` se divide en `AccountResolver` (Resolve, ListAccounts, MainHome; implementa la interfaz `AccountLookup`, antes `AccountResolver`), `Accounts` (Add, Remove, Use, RecordAuthMode), `ShellSetup` (ShellInit, InstallRC), `Credentials` (List, Switch, Logout) y `AccountOverview` (Overview → `[]OverviewRow`). `domain.Account.IsMain()` es el único predicado de cuenta principal.
- **Reanudar.** `AccountLayout.ResumeCommand` y `ResumeHinter` desaparecen. El puerto opcional `Resumer.ResumeArgs(acc, id) (argv, env)` da la orden sin citar; `app.ResumeHint` lleva `Cwd`, `Argv` y `Env`, y `present.ResumeLine(cwd, argv, env, shell)` es la única rutina que la cita (sh y PowerShell, comillas tipográficas incluidas). `ImportRequest.Shell` desaparece: el shell lo pasa la capa de entrada a `present.ImportResult`.
- **Avisos como datos.** `SessionCatalog.ListSessions` devuelve también `[]domain.Warning` (`SessionList.Warnings`); `BundleInfo.Warnings` lista lo que el escritor omitió; el registro de cuentas no imprime: `RegistryWarner` da los avisos y `present.RegistryWarnings` los dibuja una vez.
- **Señales.** La CLI crea un `signal.NotifyContext` por comando y lo pasa a la app; nunca sale desde el manejador de la señal. La app protege la fase que escribe (instalar una importación, crear o quitar una cuenta, escribir el rc) con `context.WithoutCancel`; `bundle.Extract` comprueba el contexto en cada entrada. `main` devuelve 130 después de ejecutar los `defer`.
- **Texto de cada herramienta.** `TokenGenerator.TokenSetupIntro(acc)` y el puerto opcional `AuthModesDescriber.AuthModes()` dan los textos propios de la herramienta; `present`, `cmd` y `ui` no nombran ninguna. `present.AuthLabel` (y `present.OverviewAuth`, que añade "sin carpeta" en el resumen de cuentas), `present.Dash`, `SessionExportCLI` y `SessionImportCLI` son los únicos formateadores de estado de sesión, celdas vacías y órdenes equivalentes de la TUI.

### 6.4 Elecciones, numeración de cuentas y archivos por contenido (2026-11-14)

Prevalecen sobre §3 y §6.1–§6.3 donde lo contradigan.

- **Elecciones.** `domain.Choice{ID, Text, Options []ChoiceOption{ID, Label, Detail, Recommended}}` es una pregunta de varias opciones. El puerto opcional `app.Chooser{Choose(ctx, Choice) (optionID, error)}` se descubre en el `Confirmer`, como `Reviewer`. Sin `Chooser`, la app pregunta con `Confirm` si se acepta la recomendada ("no" = `ErrCanceled`); sin `Confirmer`, toma la recomendada. La CLI dibuja un menú numerado (`present.ChoiceMenu`, `sys.TerminalChooser`, Intro = recomendada, Ctrl+D y Ctrl+C cancelan); con `-y` elige la recomendada y, sin terminal ni `-y`, cancela con la pista de `-y`. La app de escritorio emite `op:choose` y espera a `Choose(opId, chooseId, optionId)`; sin respuesta, solo `Cancel` la termina.
- **Importar un inicio de sesión en una cuenta que ya tiene uno.** "Ya tiene" significa que la herramienta dice que hay sesión, que copysse guarda un token para ella o que existe alguno de sus `SecretFiler` (`AuthDeps.Exists`). Si además hay `AuthDeps.Creator` (`app.AccountCreator`: `PlanAdd` y `Add`, lo implementa `Accounts`) y la herramienta admite cuentas, `Auth.Import` e `ImportOrMain` muestran el plan (`AuthPreview.Existing`) y, en lugar del sí/no, preguntan `domain.ChoiceAuthTarget`: `new` (crea la siguiente cuenta numerada, con la configuración por defecto de la principal o, si no se puede copiar, sin ella), `replace` (lo de siempre, con respaldo) o `cancel`. Lo recomendado es `replace` si el usuario nombró la cuenta de destino (`--account` en la CLI, `account` no vacía en `StartAuthImport`, es decir, "Elegir la cuenta"; `installOpts.explicit`, como en `Receive`) o si los dos emails se conocen y coinciden; si no (la cuenta sale del archivo o es la principal por defecto), `new`. El email de la carga lo da el puerto opcional `PayloadEmailer` (Codex lee el `id_token` de la propia carga; Claude no lo implementa, porque verificar la carga podría renovar el token por la red). Tras decidir, crear la cuenta (`Accounts.Add` con un `Confirmer` ya aprobado), instalar, guardar el modo y regenerar las funciones corren con `context.WithoutCancel`. `AuthInstallResult` lleva `Choice` y `NewAccount`, y `present.AuthInstallResult` dice qué comando usar. `Receive` no pregunta: toma la recomendada (con `--account`, que Send siempre pasa, reemplazar).
- **Numeración.** `Accounts.NextAccount(ctx, tool) (name, command, err)` da el primer N ≥ 2 con nombre libre en el registro, comando `<herramienta>N` libre y no reservado (`checkCommand`) y carpeta inexistente (`layout.Home`). `Accounts.PlanAdd` (y `Add`) con `Name` vacío usan ese número, y `Command` vacío pasa a ser `<herramienta>N`. `copysse account add` acepta el nombre como opcional.
- **Nombres de archivo** (`internal/app/filenames.go`, para la CLI y la app de escritorio): `DefaultBundleName(cwd, now)` = `conversaciones-<proyecto>-<AAAAMMDD-HHMM>.copysse` y `DefaultAuthFileName(acc, now)` = `cuenta-<herramienta>-<cuenta>-<AAAAMMDD-HHMM>.copysse-auth`. `SafeFileBase(s, fallback)` sanea cada parte: deja letras, dígitos y `-_.` (el resto pasa a `_`), quita esos signos de los extremos y recorta a 40 caracteres.
- **Detectar archivos.** `app.FileDetector` (`NewFileDetector(tools, probe)`, `DetectFile(ctx, path) (*FileDetection, error)`) usa el puerto `app.FileProbe`, que implementa `infra/filekind`. Gzip+tar con un `manifest.json` de copysse (`bundle.ProbeManifest`, que recorre el tar sin escribir en disco y con los límites de la extracción) es `conversations`; la cabecera de age, con armadura o binaria (`secret.LooksSealed`), es `account`; cualquier otra cosa es `unknown`, con el motivo. No se extrae ni se descifra nada, y el manifiesto que devuelve no está verificado (eso lo hace `Inspect`). `present.FileDetection` lo explica.

### 6.5 Llave automática y elección entre varias cuentas (2026-11-14)

Prevalecen sobre §3 y §6.1–§6.4 donde lo contradigan.

- **Llave automática (EXPERIMENTAL).** Puerto opcional `app.TokenAutoGenerator{GenerateTokenAuto(ctx, acc, ui TokenFlowUI) (string, error)}` y `app.TokenFlowUI{OpenURL(ctx, url) error; Input(ctx, prompt, secret) (string, error); Progress(ctx, text)}` (`ports_token.go`). `Auth.AutoToken(ctx, tg, ui) (*AuthInstallResult, error)` instala el token por el mismo camino que `InstallToken` (respaldo de otro distinto, modo token, verificación), con `context.WithoutCancel` una vez generado, y **nunca lo devuelve**. Los fallos tras los que conviene el método manual envuelven `app.ErrFallback` (la app de escritorio lo traduce a `op:error.fallback`).
- **PTY.** `sys.Runner.RunPTY(ctx, Cmd, PTYHandler)` (`infra/sys/pty.go`, dependencia `github.com/aymanbagabas/go-pty v0.2.3`: pty en Unix, ConPTY en Windows) ejecuta en una terminal de `PTYCols`×`PTYRows`, pasa la salida limpia por `text.TermCleaner` (sin secuencias de escape; OSC 8 → su URL), deja escribir al handler y limita tiempo (`Cmd.Timeout`) y tamaño (`Cmd.MaxOutput`, 64 MiB por defecto). Al cancelar, vencer, pasarse o fallar el handler detiene el árbol de procesos: descendientes por padre (`/proc` en Linux, `ps` en macOS/BSD; no el grupo, para no cerrar un navegador ya re-parentado) y job object en Windows (sin `KILL_ON_JOB_CLOSE`). `ErrPTYDone` termina sin error (gracia de 5 s). copysse no abre el navegador (lo abre `claude setup-token`; abrirlo también daría dos pestañas): `sys.IsSafeHTTPS` valida la URL antes de mostrarla.
- **Claude.** `tools/claude/token_auto*.go`: `claude setup-token` en la PTY con `TERM=xterm-256color`, `COLUMNS`/`LINES` y sin color; funciones puras (`findToken` con `sk-ant-oat\d{2}-[A-Za-z0-9_-]{20,}`, `bestURL` que prefiere claude.ai/anthropic.com/claude.com y OAuth, `isCodePrompt`, `redactSecrets`, `tokenFlow`) probadas con salidas sintéticas; el código se pide con `Input(secret=true)` en otra goroutine (se retira si Claude sigue solo) y se escribe con `\r`. Límite: 10 minutos. Nada de la salida llega a `Progress`, a los errores ni a los logs.
- **Entradas.** Escritorio: `StartTokenSetup(tool, account)`, `op:open_url {opId,url}` (solo https; el frontend la muestra con "Abrir enlace" y solo la abre al pulsarlo), `op:input {opId,inputId,prompt: Line,secret}`, `Input(opId, inputId, value)` y `op:error.fallback`; `Progress` no emite nada. CLI: `copysse auth token setup --auto` (no abre el navegador: muestra la URL con "Si no se abrió el navegador solo…"; pide el código con `secret.Prompt.ReadHiddenCtx`); sin `--auto`, como antes.
- **Elección al importar una cuenta.** `domain.ChoiceAuthTarget` ofrece ahora "Reemplazar `<comando>` (<email>)" por **cada** cuenta de la herramienta (la principal primero; email de `Status` si la herramienta lo dice), "Agregar como cuenta nueva (`<herramienta>N`)" y "Cancelar". IDs: `domain.ReplaceOption(cuenta)` = `replace:<cuenta>` (`domain.ReplacedAccount` lo lee), `new` y `cancel`. Recomendada: la cuenta nombrada explícitamente; si no, una cuyo email conocido coincide con el de la carga; si no, `new`. Reemplazar otra cuenta instala en esa (`AuthInstallResult.Choice` = su ID y `Preview.Account` = esa cuenta).

### 6.6 Email de cada cuenta con llave de acceso (2026-11-14)

Prevalece sobre §3 y §6.1–§6.5 donde lo contradigan.

- **Por qué.** Con `CLAUDE_CODE_OAUTH_TOKEN`, `claude auth status --json` dice `authMethod: "oauth_token"` y `email` vacío (el token solo sirve para inferencia).
- **Dominio.** `domain.Account.Email` es el último email conocido (registro; nunca un secreto). `domain.AuthStatus` gana `EmailSource` (`status`, `stored`, `remembered` o "") y `ViaToken` (la sesión comprobada es la del token de copysse). `domain.PlausibleEmail` valida y sanea (Codex también la usa).
- **Registro.** `accounts.json` gana `email` (opcional, validado al leer: uno no válido se ignora con aviso). `AccountRepo.SetEmail(ctx, tool, name, email)` lo guarda (la principal se registra si hacía falta) y, con "", lo borra; `Save` sin email conserva el anterior.
- **App.** `emailMemory` (`accounts_email.go`) es la única que escribe el email: tras cada `Status` con sesión y email nuevo (`account list`/`Overview`, que escribe después de las consultas en paralelo y de una en una; `auth status`; verificación tras importar o instalar un token, también el automático; elección de destino) llama a `SetEmail` (best effort). Si el estado no da email, la cuenta tiene sesión por token (`ViaToken`) y hay uno recordado, lo usa con `EmailSource = remembered`. Al instalar o reemplazar un secreto (token o credenciales; `Auth.apply`), la verificación no usa el recordado y, si no da un email, el recordado se borra (el secreto nuevo puede ser de otra cuenta). `AuthDeps.Emails` (opcional, `EmailRecorder`) y el `AccountRepo` de `AccountOverview` lo conectan; los adaptadores nunca escriben el registro.
- **Claude.** Si con el token no hay email, `Status` repite siempre `claude auth status --json` en la misma carpeta sin el token (y sin `ANTHROPIC_*`; token redactado), sin depender de `storedClaudeAiLogin` (la salida real con token no lo trae): si allí hay sesión con `authMethod` `claude.ai`, su email va con `EmailSource = stored`. No hay más red que la del propio `auth status`.
- **Presentación.** `present.EmailLabel` añade "(vía llave de acceso)" con `stored` y `remembered`. La app de escritorio expone `Account.emailSource` y el frontend muestra la pista "vía llave de acceso" (`emailViaToken`).

### 6.7 Comandos de cuenta en cualquier terminal y reemplazo honesto (2026-11-14)

Prevalece sobre §3 y §6.1–§6.6 donde lo contradiga.

- **Por qué.** Un usuario de Windows con datos traídos de Linux no tenía `claude2` en la terminal y "reemplazar" un inicio de sesión no cambiaba nada: la app de escritorio nunca instalaba la línea del perfil; la directiva de ejecución (Restricted por defecto en Windows PowerShell 5.1) impide los perfiles; la línea iba a una sola edición de PowerShell; CMD, Git Bash y los IDE no ven funciones; la llave de la principal solo la pasa la función de PowerShell (el `claude.exe` a secas seguía con el inicio de sesión anterior mientras la verificación, que inyecta la llave, decía que todo iba bien), y unas credenciales importadas en una cuenta con llave guardada perdían frente a esa llave.
- **Lanzadores (`infra/launcher`, puerto `app.LauncherInstaller`: `SyncLaunchers`, `LauncherStatus` → `LauncherReport{BinDir, Commands, Missing, Written, Removed, Warnings}`).** `regenerate` (Accounts, ShellSetup) pone al día, además de las funciones, un lanzador por cuenta extra en la carpeta de comandos del usuario (`sys.UserBinDir`: `~/.local/bin`; en Windows `%USERPROFILE%\.local\bin`). Windows: `<comando>.exe` = enlace duro al `copysse.exe` instalado (copia si el enlace falla, p. ej. otra unidad; su sha256 queda en el manifiesto para reconocerlo). Unix: script sh 0755 con la marca `# copysse launcher` que ejecuta `copysse launch <comando> -- "$@"`. **Nunca** se crea un lanzador con el nombre de la herramienta (`claude`, `codex`): la llave de la principal y `copysse account use` siguen en las funciones de shell. Solo se quitan los lanzadores del manifiesto anterior que siguen siendo nuestros (mismo archivo, mismo sha256 o la marca); un archivo ajeno con ese nombre queda como aviso. Un fallo de los lanzadores nunca deshace la operación: es un aviso del informe. El copysse al que apuntan lo elige `compose` (el de la carpeta de comandos si existe; si no, esta CLI o la que va junto a la app de escritorio).
- **Manifiesto.** `launchers.json` en `sys.ConfigDir()` (0600, sin secretos): `command`, `tool`, `account`, `home`, `envVar`, `tokenVar`, `tokenFile`, `path`, `sha256`, `removed`.
- **Multi-call.** `cmd/copysse` llama primero a `launcher.Main(os.Args)`: si `filepath.Base(os.Args[0])` sin `.exe` no es copysse (`copysse`, `copysse-*`, `copysse.*`), es un lanzador; `copysse launch CMD -- ARGS` (oculto) es lo mismo. Al lanzar: fija la variable de la carpeta, lee el archivo del token **en ese momento** (sin archivo o vacío, quita el heredado), busca la herramienta en el PATH en orden saltándose el propio ejecutable (`os.SameFile`) y cualquier lanzador de copysse — **no** toda la carpeta de comandos, porque el instalador nativo de Claude Code pone ahí `claude` —, y en Windows solo `.exe`, `.cmd`, `.bat` y `.com`. Unix: `syscall.Exec`. Windows: proceso hijo con la consola heredada, Ctrl+C ignorado en el padre y su código de salida.
- **PATH (`app.UserPath`, `infra/sys/userpath_*.go`).** Windows: `HKCU\Environment\Path` leído y escrito tal cual (conserva REG_EXPAND_SZ/REG_SZ, no expande `%VARIABLES%`; compara sin mayúsculas ni barra final, expandiendo solo para comparar, también contra el PATH del sistema), añade al final, respalda el valor anterior en la carpeta de respaldos y avisa con `WM_SETTINGCHANGE` (`SendMessageTimeoutW`); nunca `setx`. Solo tras confirmar. Unix: solo se comprueba el PATH del proceso y se da la pista. `ShellSetup.ShellInit` prepara `PathPlan`/`PathHint` y `InstallPath` lo aplica (`copysse shell-init --install` lo pregunta).
- **PowerShell.** En Windows la línea va al perfil CurrentUserAllHosts (`profile.ps1`) de **las dos** ediciones (`Documentos\PowerShell` y `Documentos\WindowsPowerShell`, con la carpeta Documentos real: OneDrive) en un solo `RCPlan` (`Files`, `RCResult.Backups`); `Installed` es true solo si la carga cada edición presente (vale también el `Microsoft.PowerShell_profile.ps1` antiguo) y la directiva lo permite. `app.ExecPolicy` (`shell.ExecPolicy`, con el Runner: `powershell.exe -NoProfile -NonInteractive -Command Get-ExecutionPolicy`, 20 s) solo se conecta en Windows. `shell.ps1` filtra `Get-Command` por extensión en Windows y `setsHomePS` ya no depende del entorno del proceso que genera (la principal nunca fija su carpeta, como en zsh/bash). `ShadowWarning` no cuenta los lanzadores propios (`Integration.OwnLauncher`).
- **Diagnóstico.** `launcher.files` (arreglo `FixInstallLaunchers`, botón `LaunchersFixLabel`: "Activar comandos claude2…"), `launcher.path` (`FixUserPath`, "Añadir al PATH"; en Unix, la pista en `Detail`), `shell.policy` (Windows; `FixExecPolicy`: `Set-ExecutionPolicy -Scope CurrentUser RemoteSigned`, comprobando después que una directiva de grupo no lo impida) y `shell.rc`, que ya no está OK solo por el texto del perfil (con la directiva bloqueando es un aviso) y ofrece `FixInstallRC`. Todos se confirman con `Doctor.Fix`. `DoctorFix.Label` da el texto del botón (el escritorio usa `fixLabelOf`).
- **Resultados.** `AddAccountResult` y `AuthInstallResult` llevan `Access *CommandAccess{Command, BinDir, Launcher, PathKnown, OnPath, CanAddPath, PathHint}`; `present` dice si el comando ya funciona en cualquier terminal o qué botón de Diagnóstico pulsar.
- **Reemplazo honesto (`app/auth_honest.go`).** (a) Credenciales en una cuenta con llave guardada: `domain.ChoiceStoredToken` (`forget`, recomendada, o `keep`); olvidarla usa el puerto opcional `TokenForgetter` del TokenStore (respaldo 0600 y borrado; `AuthInstallResult.TokenBackup`). (b) Llave en la **principal** en Windows, o donde las funciones de shell no están cargadas (`AuthDeps.Shell.Installed`): aviso `WarnLaunchPath` "el `claude` normal no usará esta llave; usa `claude` desde PowerShell con copysse activado, o importa en modo credenciales", y el adaptador ordena los modos por sistema (`AuthModesOrderer`: en Windows la principal recomienda creds; `AuthModes()` igual; el escritorio marca como recomendado el primero de `Tool.authModes`). (c) Si otra cuenta es la activa, la opción de la principal es "Reemplazar la cuenta principal" (no "Reemplazar `claude`") y se avisa. (d) Sesiones abiertas en la carpeta de destino (`SessionsRunning`; Claude reutiliza su detección de `sessions/<pid>.json`). (e) Tras instalar se comprueba el camino **efectivo**: con la llave en la principal sin funciones, `BareStatuser` da el estado sin la llave (`AuthInstallResult.Bare`, y "Verificado con la llave (solo desde una terminal con copysse activado)"); en una cuenta extra, `Access`. Los avisos (a)–(d) salen antes de confirmar (`AuthPreview.Warnings`) y en el resultado.
- **Pruebas.** `launcher` (scripts, enlace duro simulado con `goos`, manifiesto, quitar solo lo nuestro, ejecución de punta a punta con `syscall.Exec` y un `claude` falso, token leído al lanzar, token heredado quitado, el propio ejecutable y los lanzadores excluidos), lógica pura del PATH, perfiles de las dos ediciones simulando Windows, directiva con un `powershell.exe` falso, y en `app` los avisos y arreglos de Diagnóstico y del reemplazo. El código de Windows (registro, `SendMessageTimeoutW`, ejecución hija) se compila y pasa `go vet` con `GOOS=windows`; no se ejecuta aquí.

### 6.8 Llave válida, comprobación real, sesión sin llave, varias cuentas y preparación del equipo (2026-11-14)

Prevalece sobre §3 y §6.1–§6.7 donde lo contradiga.

- **Por qué.** Un usuario pegó como llave de la principal un texto que no lo era (347 caracteres, dos líneas). copysse lo guardó con un aviso, lo exportó, lo instaló en `claude2` en Windows y dijo "Verificado: la sesión funciona", porque `claude auth status` da `loggedIn`/`oauth_token` con **cualquier** `CLAUDE_CODE_OAUTH_TOKEN` (no habla con el servidor). Además, en Windows la app abría una consola por subproceso y "copiar la sesión" desconectó el equipo de origen.
- **Forma de la llave (`app.TokenValidator{ExtractToken, ValidToken}`, opcional en el Tool; `tools/claude/token_shape.go`).** Claude: `^sk-ant-oat\d{2}-[A-Za-z0-9_-]{80,}$`. Las reales tienen ~95 caracteres tras el prefijo; la lectura de `setup-token` aceptaba 20, que dejaba pasar una llave cortada, y ahora usa la misma forma (`tokenRe`). `ExtractToken` saca exactamente una llave del texto pegado (repetida cuenta como una); ninguna, varias distintas o partida en dos líneas → error en castellano llano sin la llave. `app.Auth` la usa en `InstallToken` (extrae), `AutoToken` (si no tiene forma → `ErrFallback`), `install` (importar/recibir) y `payload` (exportar/enviar): **nunca** se instala, exporta ni envía una llave mal formada; el adaptador lo comprueba otra vez (`exportToken`, `importToken`). El aviso "se guarda igual" desaparece.
- **Lo que se dice al verificar.** `domain.AuthStatus.FormatOnly` (Claude: sesión por llave con `authMethod oauth_token`): `present` dice "<Herramienta> acepta el formato; no se comprobó contra el servidor" (`AuthInstallResult.ToolName`) y la pista `--live`; nunca "Verificado" para una llave. `auth status` añade la nota; la app de escritorio expone `Account.formatOnly`.
- **Comprobación real (`app.LiveProber{ProbeLive(ctx, acc) (LiveProbe, error)}`, `Auth.ProbeLive(ctx, tg) (*LiveCheck, error)`).** Claude: `claude -p ok --max-turns 1 --no-session-persistence --output-format json` con el entorno del comando de la cuenta, en la carpeta temporal, 60 s; la respuesta se descarta y solo se clasifica (`LiveOK`, `LiveRejected` por pistas de autenticación, `LiveUnknown`). Solo con petición explícita: `copysse auth status --live`, `StartLiveCheck`. Se avisa de que gasta cuota.
- **Sesión sin llave (`app.AccountLoginer{LoginAuto(ctx, acc, ui TokenFlowUI) (email, error)}`, `Accounts.Login(ctx, tg, ui) (*LoginResult, error)`).** Claude: `claude auth login` en la PTY con `CLAUDE_CONFIG_DIR` de la cuenta (la principal sin ella salvo que esté definida), sin llaves heredadas, reutilizando la detección de URL y código de la llave automática (`autoSession` con `login: true`; copysse no abre el navegador). Éxito = después `auth status` en esa carpeta dice `claude.ai` con sesión; si no, `ErrFallback`. La app guarda el modo creds (regenera funciones y lanzadores), recuerda el email y avisa si una llave guardada tiene prioridad. CLI `copysse account login [NOMBRE] [-t T]`; escritorio `StartAccountLogin`. Las pruebas solo usan `claude` falsos.
- **Marca de bienvenida (EXPERIMENTAL; `app.AccountSeeder{SeedAccount(acc) (ops, notes)}`).** Sin `.claude.json`, Claude muestra la bienvenida y, con la llave por entorno, vuelve a pedir el inicio de sesión. Al crear una cuenta (`PlanAdd`) se añade `<carpeta>/.claude.json` = `{"hasCompletedOnboarding":true}` con `fsplan.KeepExisting` (nunca pisa) y se muestra en el plan (`ProvisionPlan.Seeded`). En Windows también la principal (`~/.claude.json`, o la carpeta de `CLAUDE_CONFIG_DIR`) tras instalarle una llave (`Auth.seedMain`, `AuthDeps.FS`). El campo no está documentado: si deja de usarse, solo vuelve la bienvenida.
- **Varias cuentas (`Accounts.AddMany(ctx, tool, n, c) (*AddManyResult, error)`, `PlanAddMany`, `MaxAddMany = 20`).** Las n siguientes de la numeración, con la configuración por defecto de la principal (o sin ella, con aviso), un `AddManyPreview` y una sola confirmación; crea cada una (`Accounts.create`, compartido con `Add`), sigue si una falla y regenera una vez. CLI `copysse account add --count N`; escritorio `StartAddAccounts`.
- **Diagnóstico.** `token.shape` por cuenta (`DoctorDeps.Tokens`/`Modes`): una llave guardada sin forma válida es un fallo con el arreglo `FixForgetToken` "Olvidar llave no válida" (`TokenForgetter`: copia 600 y borrado; modo login si estaba en modo token). `token.userenv` (abajo). Los arreglos de cuenta llevan `DoctorFix.Tool`/`Account`.
- **Llave en todo Windows (`app.UserEnv`, `infra/sys/userenv_windows.go`).** La llave de la principal solo llegaba a `claude` por la función de PowerShell. Con confirmación de peligro honesta ("cualquier programa de tu usuario podrá leerla"), `Auth.TokenUserEnv(ctx, tg, c)` la escribe como `CLAUDE_CODE_OAUTH_TOKEN` en `HKCU\Environment` (REG_SZ, copia del valor anterior, `WM_SETTINGCHANGE`). Se ofrece tras instalar una llave en la principal (`AuthInstallResult.UserEnvOffer`; al importar se pregunta en el mismo flujo; la CLI y el escritorio preguntan tras `InstallToken`/`AutoToken`) y como `token.userenv` en Diagnóstico y en la preparación (ausente/desactualizada → escribirla; sin llave guardada → quitarla; comparación por sha256). `auth forget`, olvidar la llave al instalar credenciales y "Olvidar llave no válida" la quitan (con copia). Las cuentas extra nunca la heredan: sus lanzadores y funciones quitan o reemplazan la variable (prueba de punta a punta `cmd/copysse/token_e2e_test.go`). Fuera de Windows no se ofrece.
- **Preparación del equipo (`app.Setup`: `NewSetup(doctor, marker)`, `Plan(ctx) ([]SetupItem, error)`, `Apply(ctx, ids, c) (*SetupResult, error)`, `FirstRun(ctx) (bool, error)`: true solo si nunca se completó **y** algo hace falta; si no falta nada, guarda la marca sin decir nada).** Reúne en una lista lo que copysse necesita (`install-cli`, `exec-policy`, `install-rc`, `install-launchers`, `user-path`, `token-userenv`) **con las mismas comprobaciones y arreglos de Doctor** (`DoctorRequest.Setup` revisa también el PATH, la directiva y el perfil antes de que haya cuentas extra); nada se duplica. `Apply` hace un solo `Review` (`SetupPreview`) y una sola confirmación, y después aplica sin preguntar y con `context.WithoutCancel`; si todo va bien, guarda la marca (`infra/setupmark`, `setup-done` en la carpeta de configuración). Nada pide administrador: una directiva de grupo (`MachinePolicy`/`UserPolicy`, `app.PolicyLocker`; la de `LocalMachine` no bloquea porque `CurrentUser` la anula) sale como `Blocked` y nunca se intenta. CLI `copysse setup [-y]`; escritorio `FirstRun`, `SetupPlan`, `StartSetup`.
- **Modos para llevar una cuenta.** Recomendado y por defecto: `creds`, **Copiar mi sesión**, sin navegador ni email en ningún equipo; los dos equipos comparten la sesión y, cuando uno la renueve, el otro puede quedarse fuera (incidente real Linux→Windows): Mis cuentas / `account list` lo muestran ("sesión cerrada") y se vuelve a copiar. Avanzadas, con navegador: la llave (`token`; se autoriza una vez en el navegador del origen, un año, no se renueva, no desconecta a nadie) o iniciar sesión allí (`account login`). `PreferredAuthModes` = creds, token en todos los sistemas; el aviso `WarnCredsShared` dice "comparten la sesión" y `present` lo pinta como aviso (no como peligro).
- **Sin consolas y menos subprocesos.** En Windows `sys.Runner.Run` (y `icacls`) usan `sys.HideConsole` (`HideWindow` + `CREATE_NO_WINDOW`); `RunInteractive`, los lanzadores (`claude2.exe`) y la PTY (ConPTY ya no tiene ventana) no. El adaptador de Claude guarda `auth status` y `--version` durante `Options.StatusTTL` (compose: 30 s; clave carpeta + sha256 de la llave), los olvida al instalar, iniciar o cerrar sesión, y la app de escritorio llama a `app.InvalidateStatus` (puerto `StatusInvalidator`) tras cada operación. `shell.CachedExecPolicy` consulta la directiva una vez por arranque.

### 6.9 Siguientes pasos según dónde se muestren y llave partida por la terminal (2026-11-14)

Prevalece sobre §3 y §6.1–§6.8 donde lo contradiga.

- **Pasos como datos (`app/hint.go`).** Un error que propone qué hacer después es un `app.HintError{Err, Base, Steps []NextStep}` (`app.WithSteps(err, base, steps...)`): `Error()` es el texto de siempre para la terminal, con sus comandos; `Base` es lo que pasó sin la pista. Pasos: `StepForgetBadToken`, `StepLogin`, `StepNewToken`, `StepAutoToken`, `StepRecopyToken`. Los usan la exportación de la llave (sin llave / llave guardada no válida), el inicio de sesión a mano (`loginError`) y la llave pegada que no se encuentra (`errNoToken`).
- **Estilo lo elige quien muestra (`present.HintStyle`: `HintCLI` por defecto, `HintDesktop`).** `PlanOptions.Hints`; `present.ErrorText(err, style)` cambia, en un `HintError` envuelto, la pista por `DesktopSteps` ("Ve a Diagnóstico → Olvidar llave no válida, y luego Mis cuentas → Iniciar sesión o Llevar mi cuenta → Llave de acceso.") y conserva el contexto de fuera y `errors.Is`. Variantes `…With(r, PlanOptions)`: `AuthInstallResult` (comprobar de verdad), `LiveCheck`, `FixResult` (llave olvidada), `AddManyResult`, `AuthExportResult`, `AuthStatusTable`. La CLI y la TUI no cambian; el puente de escritorio pasa `desktopOpts` (`NoCLIHints` + `HintDesktop`) y `userMessage` usa `ErrorText(err, HintDesktop)`. Nada adivina quién llama.
- **Llave partida (`tools/claude/token_extract.go`).** `ExtractToken` quita U+200B–U+200D y U+FEFF y cambia el espacio duro por espacio; desde cada `sk-ant-oat\d{2}-` junta los caracteres de llave saltando el blanco entre trozos y acepta lo unido solo con la forma estricta. Un trozo de continuación solo se une si el blanco de antes no tiene más de un salto de línea, no empieza otra llave y, hasta el final de su línea, no hay más letras ni números (así no se pega "Store this token…" ni el prompt). Varias llaves distintas siguen siendo un error.

### 6.10 Copiar mi sesión por defecto y sesión cerrada (2026-11-14)

Prevalece sobre §6.1–§6.9 donde lo contradiga.

- **Nombre único.** El modo `creds` se llama "Copiar mi sesión" en la app, en `present`, en los adaptadores (`claude.authModesText`, `codex.SharedWarning`, que sustituye a `MoveWarning`, y la guía de revocar de Codex; `opencode.AuthModes`) y en la ayuda de la CLI. Aviso común (`WarnCredsShared`): los dos equipos comparten la sesión; si uno se queda fuera, copysse lo dice en Mis cuentas (o `account list`) y se vuelve a copiar. `present.DescribeMode(creds)` = "tu sesión (Copiar mi sesión)".
- **CLI.** `auth export` y `auth send`: `--mode` por defecto `creds` (lo admiten todas las herramientas con `AuthProvider`); `token` solo si se pide.
- **Sesión cerrada (`domain.SessionClosed(acc, st)` = `acc.AuthMode == creds && st.Verified && !st.LoggedIn`).** `app.OverviewRow.SessionClosed()` (además sin error de estado y con carpeta o principal). `present.OverviewAuth` devuelve `SessionClosedLabel` ("sesión cerrada"), y `AccountsOverview` añade una nota con cómo volver a copiarla. El puente lo expone como `Account.sessionClosed`. El modo creds lo guardan tanto la importación de credenciales como `Accounts.Login`, así que una cuenta con sesión iniciada aquí que la pierde también sale como cerrada.
- **Diagnóstico.** `account.session` (`KindSessionClosed`): por cada cuenta en modo creds de una herramienta instalada con `AuthProvider`, `Status`; si `SessionClosed`, aviso con `SessionClosedHint` (nombres de la app) y sin `Fix`. No se revisa con `DoctorRequest.Setup` (pregunta a la herramienta).
- **Capacidades del puente.** `Caps.login` (`app.AccountLoginer`) y `Caps.liveCheck` (`app.LiveProber`): Mis cuentas solo ofrece "Iniciar sesión" y "Comprobar de verdad" si la herramienta los tiene; si no, la acción de una cuenta sin sesión es "Traer mi cuenta".

## 7. App de escritorio (decidida el 2026-11-14)

**Objetivo:** una ventana propia, con botones y ratón, para Linux, Windows y macOS. Es otra entrada, como `cmd` y `ui`, sobre el **mismo** `app` y `present`. No tiene lógica de negocio propia.

**Tecnología:**
- **Wails v2**, versión estable, en el mismo proceso que el núcleo Go. En Linux usa WebKitGTK 4.1, con la etiqueta de compilación `webkit2_41`.
- **Frontend:** React 19, TypeScript, Vite y lucide-react, el mismo stack que SSHorus.
- **Por qué no Tauri:** obligaría a ejecutar el núcleo como un proceso aparte con un protocolo propio. Wails enlaza los servicios de `app` directamente.

**Estructura:**
```
internal/compose/       Raíz de composición compartida. Sale de cmd/copysse/wire.go y la usan cmd, ui y la app de escritorio.
cmd/copysse/            CLI. Usa compose.
desktop/                main de Wails (desktop/main.go, sobre frontend/dist por //go:embed): arranca la ventana e inyecta el puente.
internal/desktop/       Puente fino Go↔JS (sin lógica):
  bindings_*.go         Métodos expuestos. Entran DTOs, se llama al caso de uso de app y salen DTOs con present.Lines tipadas.
  confirm.go            app.Confirmer y Reviewer: emiten un evento "confirm" con present.Preview y esperan la respuesta del frontend, con ctx.
  dto.go                Tipos serializables. Nunca llevan secretos.
desktop/frontend/       React. Pantallas: Sesiones, Importar (también arrastrando un .copysse), Exportar, Cuentas, Inicio de sesión, Estado.
```

**Reglas:**
- **Seguridad:**
  - Toda confirmación pasa por un diálogo modal que el frontend no puede saltarse. El "sí" a una confirmación de peligro (destino tomado del paquete, reemplazar una sesión abierta, agy experimental) exige una acción explícita.
  - Ningún secreto cruza el puente: los tokens y las frases de paso se piden en un campo de tipo contraseña, pasan directo al caso de uso y no se guardan en el estado de React ni en los logs.
- **Calidad:**
  - El texto que llega del paquete ya viene saneado desde `present`. El frontend lo pinta como texto, nunca como HTML.
  - Se aplican las mismas reglas medibles: `archcheck` cubre `internal/desktop` y `internal/compose`. El frontend tiene su propio lint (`eslint` + `tsc --noEmit`) y componentes de 200 líneas como máximo.
- **Tests:**
  - Go: tests del puente con fakes de `app`.
  - Frontend: Vitest con React Testing Library, sobre un puente simulado.
- **Plataformas:**
  - Linux se compila aquí.
  - Windows se puede compilar en cruzado desde Linux; Wails usa WebView2, que viene en Windows 10/11.
  - **macOS se compila en un Mac.** Wails necesita cgo y el SDK de Apple, así que no se puede hacer en cruzado.

## 8. Papeleras, temporales y cierre (v0.4.0)

Todo lo que mueve o borra cosas de la persona, o deja algo descifrado un momento en el disco, sigue estas reglas.

- **Dos papeleras con las mismas reglas:** la de conversaciones (`infra/trash`, `<config>/trash`, candado `<config>/trash.lock`) y la de extensiones (`infra/extstore`, `<config>/ext-trash`, candado `<config>/ext-trash.lock`).
  - Todo lo que escribe coge el candado (`infra/lockfile`): flock en Unix y LockFileEx en Windows, sobre un archivo que se queda vacío en el disco y nunca se borra. Lo suelta el sistema al morir el dueño: no hay candados muertos. Espera 5 s y, si sigue ocupado, `busy` (código 7). Nunca se coge uno dentro de otro.
  - Una entrada se prepara en `.new-<id>`, invisible, y toma su nombre al terminar; se borra pasando por `.del-`. Si copysse muere a mitad, lo arregla el siguiente que coge el candado.
  - Mover es todo o nada. Entre discos se copia a un nombre temporal (`.copysse-part-…`), con fsync de archivos y carpetas, y se renombra al completar; solo entonces se borra el original.
  - **Restaurar nunca pisa** ni borra la entrada si queda algo en ella. Lo incompleto o en conflicto se dice y no caduca.
  - **Mirar nunca borra.** La caducidad (30 días) usa la fecha más tardía de tres (manifiesto, su mtime y el id); sin fecha no caduca; y solo se borra lo que ya se vio caducado hace 24 h (`domain.TrashGrace`), para que un reloj adelantado un momento no vacíe nada. Barren `rm`, `prune` y la app al abrirse (`desktop.SweepTrash`); ninguna otra orden. Lo que no se puede leer sale aparte (`broken`) y lo borra `empty`, con su confirmación.
- **Si algo no se puede saber, no se mueve.** Una conversación abierta, traspasada, la de un agente cuyos archivos no se pueden mirar o un traspaso con el estado ilegible bloquean el borrado.
- **Temporales con datos en claro** (`infra/scratch`): carpeta 0700 con una marca (que la creó copysse, con su nombre) y un candado dentro, cogido mientras se usa. Se borra en todos los caminos, también al cancelar y con las señales que se pueden capturar. Las de un proceso muerto (SIGKILL, corte de luz) las barre el siguiente copysse que arranca, sin esperar; en un disco sin candados, si nada cambió en 24 h. **Nunca se borra lo que no consta que creó copysse:** exige el prefijo seguido solo de las cifras de `os.MkdirTemp`, que sea de este usuario, la marca y que dentro no haya nada más. Sin marca (de una versión anterior) solo se barren las `copysse-hub-*`, como hacía la v0.3.1, y las `handoffs/in-*`: 0700, sin enlaces dentro y una hora sin cambios.
- **Cerrar:** `compose.Graph.Close` espera (10 s como mucho) a los programas y temporales de lo que se canceló, y pide a los maestros ssh compartidos de la app que se cierren (`ssh -O stop`). Al cancelar, `sys.Runner` mata el árbol del programa, salvo ssh (su maestro puede ser de otros). Una operación de la app sin respuesta termina a los 30 minutos (DESKTOP_BRIDGE.md).
- **Memoria:** los registros se leen línea a línea reutilizando el buffer, con 4 lectores a la vez como mucho y topes (32 MiB por línea). No hay GOGC ni límite de memoria fijados: no ayudaban, porque casi todo lo que ocupa la app son GTK y WebKit.
