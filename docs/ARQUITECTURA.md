# Arquitectura de copysse

Documento normativo. Todo código nuevo o refactorizado lo cumple, y una revisión que lo incumpla se rechaza.
Fecha: 2026-11-13.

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

Estado real a 2026-11-14:

```
cmd/copysse/              CLI fina: flags → caso de uso → present. Un signal.NotifyContext por comando.
desktop/                  App de escritorio (Wails v2): main.go (tags desktop/dev/bindings), frontend/ (React)
internal/compose/         ÚNICA raíz de composición (registro, infra, servicios app); la usan cmd, ui y desktop
internal/desktop/         Puente Go↔JS según docs/DESKTOP_BRIDGE.md (DTOs, ops con eventos, Confirmer); no importa Wails
internal/ui/              TUI (Bubble Tea v2): solo app + present
internal/present/         Render único (present.Lines tipadas): planes, avisos, tablas, ResumeLine, Doctor
internal/app/             Casos de uso y puertos
  ports*.go               puertos de adaptador y de infraestructura
  sessions*.go, import_dest.go   listar, exportar, inspeccionar e importar (destino resuelto y confirmado aquí)
  accounts*.go            AccountResolver, Accounts, ShellSetup, Credentials, AccountOverview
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
  secret/ secretwrite/    tokens, age, entrada oculta, ACL; escritor único de secretos
  shell/                  funciones zsh/bash/pwsh e instalación en rc/perfil (sin conocimiento de herramientas)
  accountsrepo/           registro de cuentas (JSON) y carpetas de cuenta
  transport/              ssh con payload por stdin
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
