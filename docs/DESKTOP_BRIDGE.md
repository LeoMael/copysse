# Contrato del puente Go ↔ frontend (app de escritorio)

Normativo. Lo implementan `internal/desktop` (Go, métodos expuestos con Wails) y `desktop/frontend/src/bridge/` (TypeScript). Cualquier cambio a este contrato lo aprueba el arquitecto.

## Tipos (JSON; el mismo nombre en Go y en TS)

```ts
type LineKind = "info" | "ok" | "warn" | "danger" | "error";
interface Line { kind: LineKind; text: string }   // texto ya saneado: se pinta como texto, nunca como HTML

interface Caps { sessions: boolean; export: boolean; import: boolean; auth: boolean; accounts: boolean; credentials: boolean }
interface Tool { id: string; version: string; detected: boolean; caps: Caps }

interface Account { tool: string; name: string; command: string; email: string;
                    emailSource: "status" | "stored" | "remembered" | ""; // "stored"/"remembered": "vía llave de acceso"
                    home: string; auth: string; sessions: number; main: boolean; active: boolean }

interface Session { id: string; title: string; cwd: string; size: number; modTime: string /*RFC3339*/; running: boolean }
interface SessionList { items: Session[]; warnings: Line[] }

interface ExportReq { tool: string; account: string; ids: string[]; project: string;
                      withMemory: boolean; withCheckpoints: boolean; out: string;
                      share: boolean /* «Es para otra persona»: session export --share (v0.3.0) */ }
interface ImportReq { path: string; tool: string; account: string; destCwd: string;
                      withMemory: boolean; withCheckpoints: boolean; force: boolean; noRewrite: boolean; dryRun: boolean }
interface AddAccountReq { tool: string; name: string; command: string; copy: string[] }
```

## Métodos síncronos (devuelven `Promise` en TS)

| Método | Devuelve |
|---|---|
| `Tools()` | `Tool[]` |
| `Accounts(tool: string /* "" = todas */)` | `Account[]` |
| `AccountsUsage(tool: string /* "" = todas */)` | `AccountUsage[]` (límites de uso; ver «Ampliación: límites de uso de cada cuenta») |
| `AccountUsageProbe(tool, name)` | `AccountUsage` (pregunta en vivo a Claude Code, Codex o Antigravity; ver la misma ampliación) |
| `Sessions(tool, account, project: string, all: boolean)` | `SessionList` |
| `DefaultExportPath(tool, account, project)` | `string` |
| `Doctor()` | `Line[]` |
| `AuthStatus(tool, account)` | `Line[]` |
| `ProvisionItems(tool)` | `{ all: string[]; defaults: string[] }` |
| `PickFile(title, pattern)`, `PickDir(title)`, `SaveFile(title, defaultName)` | `string` (`""` si se cancela) |

Los errores se rechazan con `{ message: string }`, en español y saneado.

## Operaciones largas, con confirmaciones

Cada una se arranca con `Start*` y devuelve un `opId: string`. El backend emite eventos de Wails:

| Evento | Payload |
|---|---|
| `op:review` | `{ opId, lines: Line[] }`: el plan completo (present.Preview), antes de la primera pregunta |
| `op:confirm` | `{ opId, confirmId, kind, question: Line, danger: boolean, …detalles }`: `kind` es el id de la confirmación del motor; según cuál, lleva `memory` (fase 3), `remove`, `trash`, `code`, `secrets`, `stop` o `delivery` (ampliación de la v0.4.0) |
| `op:done` | `{ opId, lines: Line[], resume: string[] }` |
| `op:error` | `{ opId, lines: Line[] }`: también los fallos parciales, con la carpeta de respaldo |

El frontend responde con `Answer(opId, confirmId, yes: boolean)` y puede cancelar con `Cancel(opId)`. En la fase de instalación la cancelación se ignora. Una pregunta (`op:confirm`, `op:choose`, `op:input`) sin respuesta en 30 minutos termina la operación con `op:error`; si la ventana se vuelve a cargar, se cancelan todas las que haya en curso. El frontend cancela la operación de una pantalla que se va.

| Arranque | Notas |
|---|---|
| `StartExport(req: ExportReq)` | Con `share`, tapa lo que reconoce y enseña los posibles secretos antes de crear el archivo (ampliación de la v0.3.0) |
| `StartImport(req: ImportReq)` | Si el destino viene del paquete, `op:confirm` llega **antes** de `op:review` (danger) |
| `StartAddAccount(req: AddAccountReq)` | |
| `StartRemoveAccount(tool, name, logout: boolean)` | |
| `StartUseAccount(tool, name)` | |
| `StartTokenInstall(tool, account, token: string)` | El token viaja una sola vez; el frontend borra el campo enseguida |
| `StartAuthExport(tool, account, mode: "token" \| "creds", out, passphrase)` | La frase de paso se valida en el backend (12 caracteres como mínimo) |
| `StartAuthImport(path, tool, account, passphrase)` | |

## Reglas para el frontend

- Una confirmación con `danger: true` necesita un botón rojo explícito más una casilla "Entiendo el riesgo". Enter y Escape nunca confirman.
- Los tokens y las frases de paso van en un `<input type="password" autocomplete="off">`. No se guardan en el estado global ni en localStorage, y se borran al enviarlos.
- Los textos de `Line` se pintan como texto (en React, `{text}`). Nunca `dangerouslySetInnerHTML`.

## Decisiones del 2026-11-14 (huecos detectados al construir el frontend)

1. **Arrastrar archivos:** el backend activa `options.DragAndDrop{EnableFileDrop: true}`. El frontend usa `OnFileDrop` del runtime y `--wails-drop-target: drop`.
2. **Errores:** Wails rechaza las promesas con un **string**, en español y saneado. El frontend también acepta `{message}`.
3. **Orden de eventos:** un evento `op:*` puede llegar **antes** de que `Start*` resuelva el `opId`. El frontend guarda los eventos por `opId` hasta conocerlo.
4. **Evento final:** toda operación termina con **exactamente un** `op:done` o `op:error`, también al cancelar o al responder "No". `op:error` añade `canceled: boolean`.
5. **Cadenas vacías:**
   - `ImportReq.tool = ""`: la herramienta que diga el paquete.
   - `account = ""` en cualquier método: la cuenta principal.
   - `ExportReq.ids` vacío: error ("elige al menos una sesión").
   - `out = ""` en `StartAuthExport`: el backend usa la ruta por defecto.
6. **Inspeccionar antes de importar:** `InspectBundle(path) → BundleSummary { tool: string; sourceHost: string; sourceOS: string; createdAt: string; sessions: {id: string; title: string; size: number}[]; hasMemory: boolean; hasCheckpoints: boolean; lines: Line[] }`. Extrae y verifica el paquete en un temporal, lee el manifiesto y lo borra. No instala nada.
7. **Ruta por defecto del archivo de credenciales:** `DefaultAuthExportPath(tool, account, mode) → string`.
8. **Nombre y estado de cada herramienta:** `Tool` añade `name: string` (nombre para mostrar) y `experimental: boolean`. Los da el adaptador con el puerto opcional `app.Describer{DisplayName() string; Experimental() bool}`; si no lo implementa, se usa el id y `false`. Por ahora no hay eventos de progreso.
9. **Portapapeles:** es un asunto del frontend (`ClipboardSetText` del runtime, o `navigator.clipboard`). No forma parte del contrato.
10. **Ruta del binding:** paquete Go `desktop`, struct `API`, es decir, `window.go.desktop.API`.

## Ampliación para el rediseño de UX (2026-11-14, ver docs/UX_DESKTOP.md)

```ts
interface Check { id: string; tool: string; account: string; level: "ok" | "info" | "warn" | "error";
                  title: string; detail: string; fixId: string /* "" si no hay arreglo seguro */ }
interface TokenSetup { command: string; intro: Line[]; hasToken: boolean }
```

| Método | Devuelve / Notas |
|---|---|
| `DoctorChecks()` | `Check[]` estructurado. Sustituye a `Doctor()` en la UI; `Doctor()` se mantiene por compatibilidad |
| `StartFix(fixId)` | Operación con `op:confirm`. Arreglos seguros: permisos de las carpetas de cuenta (700) y de los archivos de secretos (600); "instalar comando de terminal" (copia el binario de la CLI a `~/.local/bin` si está junto a la app; si no, `fixId` vacío) |
| `TokenSetupInfo(tool, account)` | `TokenSetup`: el comando que hay que ejecutar en una terminal (por ejemplo, `claude setup-token`), el texto de introducción del adaptador y si ya hay un token guardado |
| `StartAuthSend(tool, account, host, remoteAccount, mode)` | Envío por SSH. Validación del host en app; payload por stdin |

El aviso "no está en el PATH" llega con `level: "info"` cuando lo pide la app de escritorio (`DoctorChecks` sabe que no es la CLI).

### Estado, modos, importación de credenciales y arreglos (2026-11-14)

```ts
interface Account { /* … */ loggedIn: boolean }          // de domain.AuthStatus: Verified && LoggedIn (sin error al consultarlo)
interface Tool    { /* … */ authModes: ("token" | "creds")[] }
interface Check   { /* … */ fixLabel: string }           // "" si fixId es ""
```

1. **`Account.loggedIn`:** sale de `domain.AuthStatus` (verificado por la herramienta y con sesión iniciada; una cuenta que no es la principal y no tiene carpeta, `false`). El frontend no deduce el estado del texto de `auth`, que queda solo como etiqueta para "Detalles".
2. **`Tool.authModes`:** los modos que admite el adaptador, con el recomendado primero: `"token"` si implementa `app.TokenGenerator`, `"creds"` si implementa `app.AuthProvider`; `[]` si no gestiona el inicio de sesión. Hoy: Claude Code `["token", "creds"]`, Codex y OpenCode `["creds"]`, agy `[]`. El asistente A solo ofrece esos modos y solo llama a `TokenSetupInfo` si está `"token"` (sin él, `TokenSetupInfo` falla). Ya no se deduce nada de `TokenSetup.command` vacío.
3. **`StartAuthImport(path, tool, account, passphrase)`:**
   - `tool = ""`: la herramienta del archivo; si se indica y no coincide, error.
   - `account = ""`: la cuenta del archivo si está registrada aquí y, si no, la principal (`app.Auth.ImportOrMain`; la CLI sigue fallando en ese caso). El resumen de `op:review` dice en qué cuenta se instala antes de confirmar. Un nombre de cuenta no válido en el archivo sigue siendo un error.
   - Tras instalar llega un segundo `op:confirm` normal (`danger: false`), "¿Borrar <archivo> ahora?". "No" no es un fallo: la operación acaba en `op:done` con el recordatorio de borrarlo; "Sí" lo borra (si falla el borrado, la importación sigue hecha y se avisa).
   - El asistente B envía `""` y `""` por defecto ("Según el archivo", recomendado) y, solo si el usuario elige "Elegir la cuenta", la herramienta y la cuenta seleccionadas. La pregunta de borrar la muestra el diálogo genérico de la operación.
4. **`Check.fixLabel`:** el texto del botón del arreglo, puesto en `internal/desktop` según la clase de arreglo: `FixChmod` → "Corregir permisos", `FixInstallCLI` → "Instalar comando de terminal" (otra clase: "Arreglar"). El botón muestra `fixLabel`.

## Ampliación: importar cualquier archivo, y elegir entre reemplazar o agregar (2026-11-14)

```ts
interface FileKind { kind: "conversations" | "account" | "unknown"; detail: Line[] }
interface ChoiceOption { id: string; label: string; detail: string; recommended: boolean }
```

| Método o evento | Notas |
|---|---|
| `DetectFile(path)` → `FileKind` | Por contenido: gzip+tar con manifiesto de copysse → `conversations`; armadura de age → `account`; cualquier otra cosa → `unknown`. No extrae ni descifra nada |
| evento `op:choose` | `{ opId, chooseId, question: Line, options: ChoiceOption[] }`: una elección entre varias opciones |
| `Choose(opId, chooseId, optionId)` | Responde a `op:choose`. Cancelar equivale a `Cancel(opId)` |

En `app`: un puerto opcional `Chooser{ Choose(ctx, domain.Choice) (optionID string, err error) }`, descubierto en el `Confirmer` igual que `Reviewer`. La CLI lo implementa con un menú numerado, y con `-y` elige la opción recomendada. `domain.Choice{ID, Text, Options[]}`.
`Auth.Import` lo usa cuando la cuenta de destino ya tiene un inicio de sesión (punto 3 de UX_DESKTOP.md); la opción "cuenta nueva" crea la cuenta con `Accounts.Add`.

## Ampliación: llave automática (2026-11-14)

| Método o evento | Notas |
|---|---|
| `StartTokenSetup(tool, account)` | Operación que ejecuta el generador de la herramienta en una PTY y guarda la llave. Termina con `op:done` ("Llave guardada") u `op:error` (con `fallback: true` si conviene pasar al método manual) |
| evento `op:open_url` | `{ opId, url }`: URL `https://` validada. El frontend no la abre sola (la herramienta ya abre el navegador): la muestra con el botón "Abrir enlace", que llama a `BrowserOpenURL` |
| evento `op:input` | `{ opId, inputId, prompt: Line, secret: boolean }`: la herramienta pide un dato (por ejemplo, el código del navegador) |
| `Input(opId, inputId, value)` | Responde a `op:input`. Si `secret`, el valor viaja una sola vez y no se guarda |

En `app`: puerto opcional `TokenAutoGenerator{ GenerateTokenAuto(ctx, acc, TokenFlowUI) (token string, err error) }`, implementado por el adaptador de Claude. `TokenFlowUI{OpenURL(url) error; Input(ctx, prompt, secret) (string, error)}`. El caso de uso `Auth.AutoToken` instala el token en el TokenStore y **nunca lo devuelve** a quien lo llama.

## Ampliación: sesión sin llave, comprobación real, varias cuentas y preparación del equipo (2026-11-14)

```ts
interface Account   { /* … */ formatOnly: boolean }  // sesión por llave que la herramienta solo comprobó por su forma (no contra el servidor)
interface SetupItem { id: string; title: string; detail: string; needed: boolean;
                      needsAdmin: boolean /* siempre false */; blocked: string /* "" = se puede hacer; si no, por qué no (no se intenta) */ }
```

| Método | Devuelve / Notas |
|---|---|
| `StartAccountLogin(tool, account)` | Inicia la sesión normal de la herramienta en la cuenta sin llave (`claude auth login` en una PTY con `CLAUDE_CONFIG_DIR` de la cuenta; la principal sin ella salvo que esté definida). Mismos eventos que `StartTokenSetup`: `op:open_url` (el frontend no abre el navegador solo), `op:input` (código, `secret: true`), `Input`. `op:done` con "Sesión iniciada…" o `op:error` con `fallback: true` (iniciar sesión a mano: `claude2` y `/login`). Rechaza la promesa si la herramienta no sabe hacerlo |
| `StartLiveCheck(tool, account)` | Comprobación **real** contra el servidor (Claude: `claude -p ok --max-turns 1 --no-session-persistence --output-format json`, 60 s, respuesta descartada). Gasta un poco de cuota: solo con un botón explícito ("Comprobar" en la cuenta o "Comprobar con el servicio" en su menú «…», tras un diálogo que avisa de la cuota). `op:done` si funciona; `op:error` si el servidor la rechaza o no se pudo confirmar (las líneas dicen cuál) |
| `StartAddAccounts(tool, count)` | Crea las `count` (1–20) cuentas siguientes de la numeración (`claude2`, `claude3`…) con la configuración por defecto de la principal (o sin ella si no se puede copiar), con **un** `op:review` y **un** `op:confirm`. Si alguna falla, sigue con las demás y termina en `op:error` con el detalle de cada una. El inicio de sesión de cada cuenta lo orquesta el frontend después (`StartAccountLogin` o `StartAuthImport`) |
| `FirstRun()` | `boolean`: la preparación del equipo nunca se completó (marca `setup-done` en la carpeta de configuración de copysse) **y** algo hace falta; si no falta nada, guarda la marca sin decir nada y devuelve `false` |
| `SetupPlan()` | `SetupItem[]`: todo lo que el equipo necesita, sin cambiar nada: `install-cli`, `exec-policy` (Windows), `install-rc`, `install-launchers`, `user-path`, `token-userenv` (Windows, llave de la principal). Lo que no aplica no aparece |
| `StartSetup(ids: string[])` | Hace los pasos `ids` (`[]` = todos los que faltan y se pueden hacer) con **un solo** `op:review` + `op:confirm` al principio y ninguna pregunta más; nada pide administrador (lo bloqueado no se intenta). Si todo va bien guarda la marca de `FirstRun` |

Notas:
- `StartTokenInstall` y `StartTokenSetup` sacan la llave del texto pegado (exactamente una; si no, `op:error` con un mensaje claro) y nunca guardan, exportan ni envían una llave con forma no válida. En la principal en Windows, tras instalar llega un `op:confirm` de peligro "¿Usar la llave de la cuenta principal en todo Windows?"; "No" no es un fallo.
- Tras instalar una llave, `op:done` dice "Claude Code acepta el formato; no se comprobó contra el servidor": nunca "Verificado". La comprobación real es `StartLiveCheck`.
- `Tool.authModes` es `["creds", "token"]` en todos los sistemas: "Copiar mi sesión" (creds: sin navegador ni email en ningún equipo; los dos comparten la sesión) primero y recomendado; "Llave de acceso" (requiere autorizar en el navegador de este equipo) después, en "Opciones avanzadas", junto a iniciar sesión allí (`StartAccountLogin`, con navegador en el otro equipo).
- Diagnóstico gana `token.shape` (llave guardada sin forma de llave; arreglo "Olvidar llave no válida", con copia 600) y `token.userenv` (Windows: "Usar la llave en todo Windows" o "Quitar la variable"); la comparación es por sha256, nunca se muestra la llave.
- El backend guarda 30 s lo que dicen `claude auth status` y `claude --version`, y lo olvida tras **cualquier** operación (`op:done`/`op:error`). La directiva de PowerShell se consulta una vez por arranque (y de nuevo tras cambiarla). En Windows ningún subproceso abre una ventana de consola.

## Ampliación: Copiar mi sesión y sesión cerrada (2026-11-14)

```ts
interface Caps    { /* … */ login: boolean; liveCheck: boolean }
interface Account { /* … */ sessionClosed: boolean }
```

- `Caps.login`: la herramienta sabe iniciar sesión sola (`app.AccountLoginer`; `StartAccountLogin` rechaza la promesa sin ella). `Caps.liveCheck`: sabe comprobar la sesión contra el servidor (`app.LiveProber`, `StartLiveCheck`). Hoy los dos solo en Claude Code. Mis cuentas no ofrece esos botones sin ellas; una cuenta sin sesión ofrece entonces "Traer mi cuenta".
- `Account.sessionClosed`: la cuenta usa una sesión copiada ("Copiar mi sesión", `authMode` creds) y la herramienta confirma que ya no hay sesión en este equipo (`authMode creds && !loggedIn`, solo con el estado verificado y sin error). `auth` vale entonces "sesión cerrada". La cuenta (fila o tarjeta de Mis cuentas) dice "Sesión cerrada en este equipo" y su acción visible "Volver a copiar mi sesión" llama a `PickFile(…, "*.copysse-auth")` y navega a "Traer mi cuenta" con la cuenta y el archivo.
- Diagnóstico: check `account.session` (`level: "warn"`, `fixId: ""`) por cada cuenta con la sesión cerrada, con la pista "en el otro equipo, Llevar mi cuenta → Copiar mi sesión; aquí, Traer mi cuenta".
- El modo creds se llama "Copiar mi sesión" en todas partes; `StartAuthExport`/`StartAuthSend` no cambian (el frontend ya elige creds de antemano), y la CLI usa `--mode creds` por defecto.

## Ampliación: servidor propio, fase 1 (2026-11-25, docs/SERVIDOR.md §8, §13–§15)

```ts
interface Server   { name: string; target: string /* usuario@equipo con el que entra copysse (el dedicado o uno que ya tenías) */; hubDir: string; default: boolean; spaces: string[] }
type SyncStatus    = "up_to_date" | "local_only" | "server_only" | "local_newer" | "server_newer" | "diverged" | "unknown" /* no se pudo comparar: solo en lo guardado */;
interface HubChat  { tool: string; id: string; title: string; project: string /* "" si solo está aquí */; status: SyncStatus;
                     statusLabel: string /* present.StatusLabel: «Más nueva en el servidor»… */; size: number; by: string /* nombre@equipo */ }
interface HubList  { server: string; space: string; chats: HubChat[] }
interface Delivery { id: string; tool: string; account: string; mode: "token" | "creds"; from: string; createdAt: string; expiresAt: string;
                     keep: boolean; state: "pending" | "consumed" | "expired"; usedBy: string /* equipos, separados por comas */ }
interface ServerSetupReq { admin: string; name: string /* "" = el del equipo */; user: string /* "" = copysse */; default: boolean }
interface PushReq  { server: string; tool: string; account: string; ids: string[] /* [] = todas las que cambiaron */; withMemory: boolean }
interface PullReq  { server: string; tool: string /* "" = todas */; account: string; ids: string[] /* [] = todas las nuevas */; cwd: string }
interface AccountPushReq { server: string; tool: string; account: string; mode: "token" | "creds"; ttlHours: number /* 1–168; 0 = 24 */; keep: boolean }
interface AccountPullReq { server: string; delivery: string /* "" = la más reciente pendiente */; tool: string; account: string }
```

| Método | Devuelve / Notas |
|---|---|
| `Servers()` | `Server[]`: `app.Servers.List`, sin conectarse |
| `ServerChecks(name)` | `Check[]` con el mismo tipo que Diagnóstico (`tool` y `account` vacíos). Una conexión, sin cambiar nada (`Check(ctx, name, nil)`). Una revisión con fallos **no** rechaza la promesa: las comprobaciones dicen qué falta; sí la rechaza no poder conectar. Un aviso de peligro (`Danger`, p. ej. el usuario puede usar sudo) llega con `level: "error"`; las correctas, sin `detail`. El arreglo de permisos llega con `fixId: "fix-perms"` y `fixLabel` |
| `HubList(req: PullReq)` | `HubList`: `pull --list`. Sin ids mira **todos los proyectos** (la app no tiene carpeta actual) y también lo que solo está aquí |
| `Deliveries(server)` | `Delivery[]`: `server ls --accounts`. Nunca lleva el nombre del objeto ni el secreto |
| `StartServerSetup(req, spacePassphrase)` | `server setup`: `op:review` con la orden como root, `op:confirm` normal `create_key` si no hay llave y `op:confirm` **de peligro** `server_setup`. La contraseña de sudo, solo si el servidor la pide, llega con `op:input` (`secret: true`) y la responde `Input` |
| ~~`StartServerAdd(name, target, spacePassphrase)`~~ | Ya no existe: es `StartServerUse` (ampliación de la v0.3.0) |
| `StartServerRemove(name, purge)` | `server rm`: `op:confirm` normal y, con `purge`, otro **de peligro** |
| `StartServerCheck(name)` | `server check` con arreglo: `op:review` con la revisión y, si los permisos están abiertos, `op:confirm` `fix_perms`. "No" no es un fallo |
| `StartPush(req)` | `push`: `op:review` y `op:confirm` `hub_push`. Lo que se separó se sube como copia aparte |
| `StartPull(req)` | `pull`: `op:review`, `op:confirm` `hub_pull` y, si la carpeta sale de la conversación, la confirmación de peligro de siempre. `op:done.resume` lleva el comando para continuar cada una (fuera de `lines`) |
| `StartAccountPush(req, deliveryPassphrase)` | `push --account`: confirmaciones **de peligro** `account_share`, `creds_shared` (si es «Copiar mi sesión») y `keep_delivery` (si `keep`) |
| `StartAccountPull(req, deliveryPassphrase)` | `pull --account`: `account_share` (y `creds_shared`) de peligro, después el flujo de instalar de siempre (`op:choose` si la cuenta ya tiene sesión). Una frase incorrecta termina en `op:error` sin revelar nada y la entrega vuelve a su sitio |

Reglas:
- **Confirmaciones.** El puente es el `Confirmer` de estas operaciones, nunca un `ConfirmGate`: lo que en la CLI pide `--accept ID` aquí es un `op:confirm` con `danger: true` (botón rojo y «Entiendo el riesgo»), y lo que pide `-y`, un `op:confirm` normal. Nunca llega `NeedsConfirmation`.
- **Frases de paso.** La del espacio y la de entrega entran como argumento suelto de `Start*`, como la de `StartAuthExport`, y se validan antes de lanzar nada (la regla de fortaleza de `secret/strength.go`: 12 caracteres, 8 distintos y letras mezcladas con números, símbolos o espacios, sin saltos de línea; la de bajar una entrega, solo que no esté vacía). Viven en la goroutine de la operación (`opPhrases`, un `app.Passphrases` de una sola operación) y llegan al caso de uso con `compose.Graph.HubWith(p)`, que da un `Servers` y un `Hub` iguales a los del grafo con esas frases. La de sudo solo cruza `Input`. Ninguna sale en un evento, un error ni un registro.
- **ssh sin preguntas.** La app de escritorio construye el grafo con `compose.Options.Batch`: el ssh del servidor propio va con `BatchMode=yes` y nunca pregunta (no hay terminal). Una huella que no está en `known_hosts` es un error que dice cómo aceptarla en una terminal; copysse nunca la acepta.
- **Textos.** Los resultados y planes salen de `present` (`ServerSetupResult`, `ServerChecks`, `PushResult`, `PullResult`, `AccountPushResult`…). Los que aún nombran órdenes de la CLI (p. ej. «copysse pull --account») van en «Detalles», plegados; la pantalla de éxito da los pasos con nombres de pantallas.
- **`Caps.hub`.** La herramienta puede llevar conversaciones al servidor (`domain.Capabilities.Hub`: Claude Code, Codex y, desde la fase 2, Antigravity como experimental). «Conversaciones en tu servidor» elige la cuenta con `useAccountChoice("hub")` y no ofrece las demás.
- **Sin aviso `server_sudo`.** Si el usuario del servidor sigue pudiendo hacerse root después de la preparación, ahora es un error (`unsafe_user`, código 34 del script) y el servidor no se registra. La app se cierra limpia con SIGTERM o SIGHUP, y al arrancar barre los temporales abandonados que creó copysse (ARQUITECTURA.md, `infra/scratch`). Al cerrar espera a las operaciones un minuto como mucho.

## Ampliación: servidor propio, fase 2 (2026-11-26, docs/SERVIDOR.md §3, §4, §8 y §14)

Grupos y chat sin cuenta en la app, sobre la API de la fase 2 del motor (`app.Team`, `compose.Graph.TeamWith`, `HubPushPreview.Team`/`Warnings`, `HubChatLine.Modified`/`FirstPrompt`/`Secrets`, `PulledChat.Fork`). Todo tiene su orden en la CLI: `team ls|init|join`, `server setup --team`, `server add --team`, `push|pull --team` y `push --dry-run`.

```ts
interface Server         { /* … */ team: string /* "" = personal; si no, el usuario de ese grupo (copysse-<grupo>) */ }
interface ServerSetupReq { /* … */ team: string; member: string; memberKey: string /* .pub de OTRO miembro */; removeMember: string }
interface PushReq        { /* … */ team: string /* "" = tu espacio personal */ }
interface PullReq        { /* … */ team: string }
interface TeamEntry      { team: string; server: string; target: string; joined: boolean; members: string[]; chats: number; consent: boolean }
interface TeamInitReq    { team: string; name: string /* "" = tu usuario */; admin: string /* "" = ya registrado */; server: string }
interface TeamJoinReq    { team: string; name: string; host: string /* "" = ya registrado */; server: string }
interface PreviewChat extends HubChat { modified: string; firstPrompt: string; secrets: string /* present.SecretCounts */; secretLines: number }
interface PushPreview    { server: string; team: string; chats: PreviewChat[]; behind: number; unchanged: number; withMemory: boolean; warnings: Line[] }
interface OpDonePayload  { /* … */ resumeFork?: string[] /* en paralelo a resume */ }
```

| Método | Devuelve / Notas |
|---|---|
| `TeamList()` | `TeamEntry[]`: `team ls`, con el destino de cada servidor de grupo (`target`) y el consentimiento de este equipo. Lee el índice de cada grupo al que te uniste (una conexión por grupo); si un servidor no responde, `app.Team.List` falla entero y la promesa se rechaza |
| `HubPushPreview(req)` | `PushPreview`: `push --dry-run` (con `team`, `push --team G --dry-run`). No sube ni pregunta nada (su `Confirmer` respondería «no»). En un grupo, cada conversación con su fecha, su primer mensaje y sus posibles secretos, y los avisos ya dibujados (`present.HubWarnings`: lo que verá el grupo y los secretos, `danger`; las herramientas experimentales, `warn`) |
| `StartTeamInit(req, groupPassphrase)` | `team init`: frase nueva (regla de fortaleza) y la confirmación **de peligro** `team_share`. Con `admin`, antes y en la misma operación, `server setup ADMIN --team G` (`create_key`, `server_setup` de peligro y la contraseña de sudo por `op:input`), y el grupo se crea en el servidor que quedó registrado: la frase del grupo cruza el puente una sola vez |
| `StartTeamJoin(req, groupPassphrase)` | `team join` con `team_share` de peligro. Con `host`, antes `server add <server> copysse-G@host --team G`. Si este equipo ya tiene la llave del grupo, la frase puede ir vacía: así se da el consentimiento que falta («Dar mi consentimiento») |
| `StartServerSetup(req, "")` con `team` | `server setup --team`: prepara el usuario del grupo y añade la llave de este equipo (y lo registra), o con `memberKey` la de otra persona (este equipo no se registra), o con `removeMember` la quita y corta sus sesiones. El usuario del grupo no tiene espacio personal: **sin frase** (se ignora la que llegue) |
| `HubList`, `StartPush`, `StartPull` con `team` | `HubTarget.Space = team` en su servidor de grupo. Al subir a un grupo el motor pregunta, además de `hub_push`, `team_new` (las que van por primera vez sin elegirlas por su id) y `team_memory` (con `withMemory`), las dos **de peligro**. Al traer, `experimental` **de peligro** si alguna es de una herramienta experimental (agy) |

Reglas:
- **Servidores de grupo.** Son los de `Server.team != ""`. No salen en Mi servidor ni cuentan como «tu servidor» (Inicio, Llevar y Traer mi cuenta, el espacio por defecto de Conversaciones): el frontend usa `personalServers` y `defaultServer`, que los dejan fuera. Toda operación sobre un grupo lleva `team`: sin él, el motor da un error de uso.
- **Consentimiento.** `team_share` se pide una vez por grupo, en `StartTeamInit` o `StartTeamJoin`, como `op:confirm` de peligro (nunca `--accept`). Sin él, subir falla con `app.ErrNoConsent`: el puente lo cambia por «Falta tu consentimiento para compartir conversaciones con el grupo G: ve a Grupo → Dar mi consentimiento», y el frontend ya no ofrece subir (`TeamEntry.consent`). Igual con `ErrNotConnected` («ve a Grupo → Unirme») y, al crear o unirse, `ErrHubExists` y `ErrHubMissing`: el error del motor queda envuelto (`errors.Is` sigue valiendo), solo cambia la pista.
- **Frase del grupo.** Como la del espacio: argumento suelto de `Start*`, en `opPhrases` y por `TeamWith(p)`; nunca en un evento, un error ni un registro. La de sudo, solo por `Input`.
- **Posibles secretos.** Nunca cruza el puente un valor: el título y el primer mensaje llegan ya tapados del caso de uso, y de cada posible secreto solo el tipo y el recuento (`present.SecretCounts`, `secretLines`).
- **Rama al traer.** Si la última versión es de otra persona del grupo (`PulledChat.Fork`), el comando de `resume` es el de rama de la herramienta (`claude --resume ID --fork-session`, `codex fork ID`) y `resumeFork` dice, en la misma posición, de quién es (`nombre@equipo`); `""` si es tuya. `resumeFork` es siempre un array (vacío en las demás operaciones).
- **agy.** `Caps.hub` es `true` también para Antigravity, que sigue siendo experimental: la app lo dice en la pantalla y el motor avisa en la vista previa y pide `experimental` al traer.
- **Textos.** Los resultados salen de `present` (`TeamResult`, `ServerSetupResult` del grupo, `PushResult`, `PullResult`) y van en «Detalles». Quedan del motor algunas pistas con órdenes de la CLI en planes y preguntas (la vista previa del grupo, `team_share`), como en la fase 1.

## Ampliación: servidor propio, fase 3 (2026-11-26, docs/SERVIDOR.md §5, §8 y §17)

Pasar el trabajo al servidor en la app, sobre la API de la fase 3 del motor (`compose.Graph.Handoff`: `Start`, `Status` y `Back`; `Graph.Servers.InstallCopysse`). Todo tiene su orden en la CLI: `handoff --dry-run`, `handoff`, `handoff status --all`, `handoff back --id` y `server check --install-copysse`.

```ts
interface Caps         { /* … */ handoff: boolean /* Hub, no experimental y sabe reanudar (app.Resumer): Claude Code y Codex */ }
interface HandoffReq   { server: string; tool: string; account: string; project: string /* obligatoria */; chat: string /* "" = la más reciente */;
                         remoteAccount: string; auth: "auto" | "none" | "token"; snapshot: "" | "git" | "rsync"; history: boolean /* --history */;
                         files: string[] /* --with-file */; replace: boolean }
interface HandoffPlan  { ready: boolean; busy: boolean; needsCopysse: boolean; checks: Check[]; ignored: string[];
                         project: string; root: string; tool: string; chat: string; title: string; snapshot: "git" | "rsync"; history: boolean; changes: number;
                         files: string[]; auth: "none" | "token"; sharedUser: boolean /* el usuario no consta como dedicado */;
                         remoteAccount: string; workDir: string; lines: Line[]; warnings: Line[] }
interface HandoffEntry { id: string; server: string; project: string; root: string; tool: string; chat: string; title: string;
                         state: "running" | "stopped" | "missing"; stateLabel: string /* present.HandoffLiveText */; exitCode: number /* -1 */;
                         startedAt: string; lastActivity: string; changes: number; chatSize: number; auth: string; snapshot: string;
                         attach: string /* lista para copiar */; attachArgv: string[] /* para SSHorus */; returned: boolean;
                         kept: boolean /* ya se trajo y el servidor se quedó como estaba: volver otra vez trae lo nuevo y limpia */; error: string }
interface HandoffBackReq { id: string; server: string; stop: boolean; keepRemote: boolean; keepAuth: boolean }
interface OpDonePayload  { /* … */ handoff?: HandoffStarted /* StartHandoff */; back?: HandoffReturn /* StartHandoffBack */ }
interface HandoffStarted { id: string; server: string; project: string; title: string; workDir: string; auth: string; attach: string; attachArgv: string[] }
interface HandoffReturn  { id: string; server: string; project: string; root: string; snapshot: string; applied: number; conflicts: string[];
                           branch: string; backup: string /* git: refs/copysse/antes-de-volver/ID/N */;
                           written: string /* git: refs/copysse/escrito/ID/N, lo que escribió la vuelta */;
                           chat: "replaced" | "forked" | "installed" | "returned"; forkId: string; cleaned: boolean;
                           held: string[] /* no se escribieron aquí: git, en branch (lo sensible, solo en sensitiveRef); rsync, en heldDir */; heldDir: string; sensitiveRef: string;
                           kept: boolean; keepAuth: boolean;
                           memory: "" | "unchanged" | "installed" | "skipped"; warnings: Line[] }
interface OpConfirmPayload { /* … */ kind: string /* id del motor: handoff, handoff_token, keep_auth, memory… */; memory?: HandoffMemory }
interface HandoffMemory  { dir: string; lines: number /* se cuentan, no se enseñan */; files: string[] /* nuevos, relativos a dir */ }
```

| Método | Devuelve / Notas |
|---|---|
| `HandoffPreview(req)` | `HandoffPlan`: `handoff --dry-run`, sin pasar ni preguntar nada (su `Confirmer` respondería «no»). Dos conexiones (la sonda y `handoff inspect`). Una comprobación con fallo (`app.CheckFailed`, también `Busy`, el código 7) **no** rechaza la promesa: `ready: false` y solo las comprobaciones (y `ignored`). Sí la rechazan no poder conectar, la conversación abierta aquí (`ErrChatOpen`) y las peticiones imposibles |
| `StartHandoff(req)` | `handoff`: `op:review` (present, sin pistas de la CLI) y `op:confirm` `handoff` (normal) y, con `sharedUser`, `handoff_shared_user` (también normal); `handoff_token` (va tu llave: lo que ejecute el agente allí puede leerla), `with_file` y `replace`, **de peligro**. `op:done.handoff` trae la orden para ver el agente (con el endurecimiento de ssh). Con un fallo de la comprobación, `op:error` con lo que pide algo |
| `HandoffStatus()` | `HandoffEntry[]`: `handoff status --all`, una conexión por servidor (sin traspasos, ninguna). Si un servidor no responde, sus traspasos llegan igual con `error` |
| `StartHandoffBack(req)` | `handoff back --id`: `op:review` y `op:confirm` `handoff_back` (normal); con `keepAuth`, `keep_auth` **de peligro**. Si la memoria del proyecto trae algo nuevo, otro `op:confirm` **de peligro** `memory` con `memory: {dir, lines, files}`; «No» no es un fallo: vuelve todo lo demás sin la memoria (`back.memory: "skipped"`). **Con conflictos** (`app.HandoffConflicts`, el código 4) termina en `op:done` con `back.conflicts`: lo del servidor ya está aquí. Si el trabajo volvió pero el servidor no quedó limpio (`app.HandoffNotCleaned`), `op:error` con la pista de la app («tráelo de vuelta otra vez») |
| `StartInstallCopysse(server)` | `server check --install-copysse`: sube el copysse que va junto a la app (`Options.CLIBeside`) con la confirmación normal `install_copysse`; si ya está al día, no sube nada. Sin la CLI al lado, el error del motor lo dice |

Reglas:
- **Pistas de la app.** Las comprobaciones del motor llevan la pista de la CLI aparte (`DoctorCheck.CLIHint`; la terminal enseña `Detail` + `CLIHint`, `TerminalDetail`), y el puente solo manda `Detail`. Si había pista, cambia la explicación por lo que hay que pulsar (`copysse`, `ignored`, `busy` y `account`, por su `Kind`) y quita de los títulos las notas « (--opción…)» (`present.WithoutCLIFlags`). Los errores del motor que nombran la CLI (`findRecord`, la llave sin guardar, la foto, los archivos extra, `--bin`) son `app.HintError`: la app enseña `Base` y sus pasos (`StepHandoffs` → «Servidor → Sesiones», `StepHandoffLogin` → «Iniciaré sesión yo allí»; `present.ErrorText`). La que falta copysse lleva `fixId: "install-copysse"` y `fixLabel: "Subir copysse"`. Los planes y el resultado usan `present.HandoffPreviewWith`, `HandoffBackPreviewWith` y `HandoffResultWith` con `NoCLIHints`. Los errores `busy` al pasar y «el agente sigue trabajando» al volver sin `stop` (`ErrHubLocked`) llegan con la pista de la app; el original sigue envuelto.
- **`ignored`** es `HandoffPreview.Ignored` del motor (y, con un fallo, `CheckFailed.Ignored`): lo que no viaja, sin los `files`. El asistente dice cuántos y los lista plegados en «Archivos extra», y el resumen lateral, cuántos.
- **`busy`** mira todos los fallos (`CheckFailed.Busy`). Si además falta algo en el servidor, el error dice las dos cosas (código 6 en la CLI).
- **`op:confirm.kind`** es el id de la confirmación del motor, para que la pantalla explique las de peligro del traspaso (`handoff_token`, `keep_auth`, `memory`) y la de borrar del servidor (`server_chat_rm`). El texto de todas las preguntas llega sin las notas « (--opción…)» ni « (copysse …)» (`present.WithoutCLIFlags`); `memory` sale de la vista previa de la vuelta, que el motor rellena justo antes de preguntar.
- **Resultado de la vuelta** con `present.HandoffBackResultWith(…, NoCLIHints)`: con `keepAuth`, «quien entre en esa cuenta puede usarla hasta que la quites de ella en el servidor» (en la CLI, `copysse auth forget` allí); con `kept`, «sigue en Inicio → En el servidor».
- **Sin frases de paso.** Un traspaso no toca el almacén cifrado: la foto, la conversación y la llave viajan en claro por la entrada de ssh y se borran del servidor al volver. La llave la lee el caso de uso; nunca cruza el puente.
- **Sin carpeta actual.** `project` es obligatorio; la conversación la elige la pantalla (la abierta ahora no se ofrece).

## Ampliación: un usuario que ya tienes y archivo para otra persona (2026-11-29, docs/SERVIDOR.md §14 y §18)

```ts
interface ServerUseReq { name: string; target: string /* usuario@equipo */; identity: string /* ruta absoluta de la llave PRIVADA de este equipo; "" = la que elija ssh */ }
interface HandoffPlan  { /* … */ sharedUser: boolean }
interface ExportReq    { /* … */ share: boolean }
```

| Método | Devuelve / Notas |
|---|---|
| `StartServerUse(req: ServerUseReq, spacePassphrase)` | `server add NOMBRE DESTINO --identity`: registra un usuario que ya existe (dedicado o no), sin administrador y sin cambiar nada allí más que la carpeta del almacén, y crea o abre su espacio. Rechaza la promesa, antes de lanzar nada, con una llave `.pub`, una ruta que no sea absoluta, un destino que no vale o una frase débil. **Sustituye a `StartServerAdd`**, que desaparece |
| `HandoffPreview`, `StartHandoff` | `sharedUser: true` si el usuario del servidor no consta como dedicado. El aviso va en `warnings` (y en `op:review`) y se pregunta aparte con `op:confirm` `handoff_shared_user`, `danger: false`. Que pueda hacerse root sigue llegando como comprobación de peligro en `checks` |
| `StartExport` con `share` | `session export --share`: `op:review` dice qué se tapa (lo que se reconoce), cuántas líneas ilegibles se quitan y cuántos posibles secretos hay (tipo y recuento). La memoria y los checkpoints no van aunque se pidan (el motor lo avisa; el frontend los manda en `false`). Si la herramienta no sabe taparlo, otro `op:confirm` **de peligro** `experimental`. Si al escribirlo hay más posibles secretos de algún tipo que en la vista previa, lo dice el resultado |

**Un paquete de otra persona o de un grupo va sin el nombre del equipo:** `BundleSummary.sourceHost` llega vacío. Los textos del motor (el plan y la pregunta de la carpeta) y la ficha del archivo dicen «otro equipo».

## Ampliación: lo que hay en tu servidor (2026-11-30, docs/SERVIDOR.md §18)

Sobre `app.ServerContent` (`compose.Graph.Content`, `HubDeps.Content`). Todo tiene su orden en la CLI: `server show`, `server show --versions` y `server chat rm`.

```ts
interface ServerContent  { server: string /* "" = solo hay grupos */; target: string; working: ServerWork; spaces: StoredSpace[] }
interface ServerWork     { handoffs: HandoffEntry[]; error: string /* "" = se pudo leer */ }
interface StoredSpace    { server: string; team: string /* "" = tu espacio personal */; size: number /* todas las versiones, cifradas */;
                           chats: StoredChat[]; error: string }
interface StoredChat     { tool: string; id: string; title: string; project: string; author: string; by: string /* nombre@equipo, declarados */;
                           parent: string /* de qué conversación es rama; "" = de ninguna */; rev: number /* identifica la última: no empieza en 1 */;
                           versions: number /* cuántas se guardan: lo que se enseña */; size: number /* la última */;
                           storedSize: number /* todas */; pushedAt: string; status: SyncStatus; statusLabel: string;
                           note: string /* por qué no se puede traer; "" = se puede */; localAccount: string /* "" = no está aquí */ }
interface ChatVersion    { n: number; pushedAt: string; by: string; size: number; toolVersion: string; withMemory: boolean }
interface ChatVersions   { chat: StoredChat; versions: ChatVersion[] /* la última, primero */ }
interface StoredChatRef  { server: string; team: string; tool: string; id: string }
interface ChatRemoveReq  { server: string; team: string; ids: string[] /* «id» o «herramienta:id», sin versión */ }
interface ChatRemoveInfo { titles: string[]; onlyCopy: string[] /* no están en este equipo */; newer: string[]; freed: number /* bytes */ }
interface OpConfirmPayload { /* … */ remove?: ChatRemoveInfo }
```

| Método | Devuelve / Notas |
|---|---|
| `ServerShow(server)` | `ServerContent`: `server show` (`""` = el único o el de por defecto), con todos los grupos de este equipo. No cambia nada. Cada bloque lleva su `error` y los demás llegan igual; sin ningún servidor sí rechaza la promesa |
| `ServerChatVersions(ref)` | `ChatVersions`: `server show --versions herramienta:id` en ese espacio. Solo se miran: no se puede bajar una versión antigua |
| `StartChatRemove(req)` | `server chat rm`: `op:review` con lo que se borra y `op:confirm` **de peligro** con `kind: "server_chat_rm"` y `remove`. Nunca toca las de este equipo. Rechaza la promesa sin ids. `op:error` si tiene un traspaso, si en un grupo no es solo tuya o si otro equipo la cambió a la vez (no se borró nada). Si se perdió la respuesta, o si se cancela (`Cancel`) con el borrado a medias, el error dice que no se sabe si se borró y que hay que volver a mirar, con `canceled: false` (no es una cancelación limpia) |

Reglas:
- **`remove`** sale de la última vista previa enseñada. `onlyCopy` son los títulos de las que no están en este equipo; `newer`, los de las que tienen allí partes que aquí faltan. Las que no se pudieron comparar no van en ninguna: las cuenta el aviso `not_compared` de `op:review`.
- **Sin `@rev`:** la vista previa y el borrado van en la misma operación, que ya ata lo enseñado. `ids` con versión vale, pero la app no lo usa.
- **Qué se puede borrar (v0.4.0):** `StoredChat.canRemove` y `keepNote`; el frontend no ofrece borrar lo que el motor rechazaría.
- **Sin pistas de la CLI:** los errores de cada bloque pasan por `userMessage` y, en los grupos, por `teamHubError`. La nota de una que no se pudo comparar (`unknown`) no se manda: basta su estado.
- **`localAccount`** es la cuenta a la que se trae (`StartPull`); si está vacía, la principal.
- Los pasos nuevos de `HintError` (`StepServers`, `StepTeams` y `StepPickChat`) se enseñan como «Servidor», «Servidor → Grupos» y «elige otra conversación» (nombres del menú de la v0.4.0, en `present/hints.go`). El error de una cuenta ajena propone otro usuario o «Usar un usuario que ya tengo», sin la orden de adoptarla. Los 14 errores que aún nombran la CLI están en SERVIDOR.md §18.6; los dos de `team.go` los reescribe el puente (`teamError`).

## Ampliación: gestión, skills, sesiones del servidor y equipo (v0.4.0, 2026-12-01)

Sobre `compose.Graph.Chats`, `Extensions`, `Skills`, `ServerSessions`, `Content`, `Hub` y `Devices`. Los tipos completos están en `desktop/frontend/src/bridge/{chatTypes,extTypes,extTrashTypes,extBundleTypes,sessionTypes,contentTypes,opTypes}.ts` y, con los mismos nombres, en `internal/desktop/dto_{chats,ext,sessions,content}.go`; las firmas, en `manageApi.ts`. Todo tiene su orden en la CLI (`session`, `ext`, `server sessions|session|account|chat show`, `device`). Qué hace cada cosa: [API_v0.4.0.md](API_v0.4.0.md).

| Método | Devuelve / Notas |
|---|---|
| `ChatsList(req)`, `ChatInfo(ref)`, `ChatShow(ref, from, limit)` | Las conversaciones de este equipo (sin conectarse), los datos exactos de una y una página de su chat (200 mensajes; 1000 como mucho; `from` negativo, los últimos). Texto plano saneado: se pinta como texto, nunca como HTML. `LocalChat.state`: `open`, `handed_off` o `idle`; `resume` viene vacía si está abierta |
| `StartChatsRemove(refs)`, `StartChatsPrune(req)` | A la papelera: `op:confirm` normal `session_rm`. `Remove`, todas o ninguna; `Prune` exige `olderThanDays` y deja con su motivo las que no puede |
| `ChatsTrash()`, `StartTrashRestore(ids)`, `StartTrashRecover(ids)`, `StartTrashEmpty(días)` | La papelera. `TrashedChat.problem` ≠ "" (incompleta o en conflicto): se usa `Recover`. `broken`: cuántas no se pueden leer (las borra `Empty`). `Empty` es de peligro (`trash_empty`, con `trash`) |
| `ExtList`, `ExtMatrix`, `ExtShow`, `ExtInspect(path, index, file)`, `ExtTrash`, `ExtFavorites`, `ExtFavoriteSet`, `ExtRemoteList`, `ExtRemoteShow`, `DefaultExtExportPath` | Lecturas. `ExtItem` vale como `ExtRef` (lleva su `scope`). `ExtInspect` dice qué trae un archivo y qué ejecuta, sin instalar nada. En el servidor se pasa siempre `RemoteExt.ref` (con `@N`) |
| `StartExtCopy`, `StartExtExport(req, frase)`, `StartExtImport(req, frase)`, `StartExtPush`, `StartExtPull` | Normales `apply`, `create`, `ext_push`, `ext_pull`; **de peligro** `runs_code` (con `code`), `ext_plugin` (con `code`; solo si la petición lleva `allowPlugin`) y `with_secrets` (con `secrets`: nombres o tipos, nunca valores). La frase, solo en archivos con `withSecrets` |
| `StartExtRemove(refs)`, `StartExtTrashRestore(ids)`, `StartExtTrashRecover(ids)` (las dañadas, `problem`), `StartExtTrashEmpty(días)`, `StartExtRemoteRemove(req)` | `ext_rm` normal, una por cuenta; `trash_empty` y `server_ext_rm` (con `remove`) de peligro |
| `ServerSessions(server, all)`, `ServerSessionAttach(server, id)` | Lo que hay abierto allí. `missing`: `""`, `no_copysse` u `old_copysse`. Lo que no se pudo mirar lleva su error (`handoffsError`, `sessionsError`) |
| `StartServerSessionStop(server, id)`, `StartServerSessionRemove(server, ref)` | `id` = `RemoteHandoff.id`, `RemoteChat.ref` o `RemoteProc.ref`. `handoff_stop` normal; `server_stop` **de peligro**, con `stop`. `server_session_rm`, normal |
| `ServerStatus(server)`, `StartCopysseUpdate(server)` | El estado con una conexión. «Instalar / Actualizar» mira `copysse.needsUpdate`, no los fallos. `install_copysse` normal; `reinstall_copysse` **de peligro** |
| `ServerChatShow(req)` | Una página de una conversación guardada. Se baja entera en cada página: pedirlas grandes |
| `StartDeliveryRemove(server, id)` | `server_account_rm`, normal |
| `DeviceShow()`, `StartDeviceRename(name)` | El nombre fijo de este equipo. No pregunta nada |

**Cambios en lo anterior:**
- `AccountPushReq.noPassphrase?` (por defecto `false`: con frase). Con `true` la frase va `""`; si llega escrita, se rechaza. Además de `account_share`, pregunta `no_delivery_passphrase` y, con `keep`, `keep_no_passphrase`, las dos de peligro y con `delivery`.
- `AccountPullReq.noPassphrase?` y `Delivery.noPassphrase?`. Con `true`, `delivery` no puede ir vacío y la frase va `""`; un desacuerdo con lo que es la entrega es un error, en los dos sentidos. Pregunta `unverified_delivery` (de peligro, con `delivery`: `from` y `createdAt` son lo que dice el registro). El frontend nunca elige solo una entrega sin frase.
- `ServerContent` gana `accounts` y `skills`; `StoredChat`, `canRead`, `canRemove` y `keepNote`; `DetectFile` puede devolver `"extensions"`.
- `RemoteHandoff` lleva `kept`, `returned` y `unreadable`.
- **Operaciones:** una pregunta sin respuesta termina a los 30 minutos; recargar la ventana cancela todas; salir de una pantalla cancela la suya; al cerrar no empieza ninguna y se espera a las lecturas. Un pánico es un `op:error` sin su texto.
- **SIGHUP y SIGTERM** cierran la app limpia (dicen qué señal fue; con `nohup`, SIGHUP no). Un stderr roto ya no la mata.

## Ampliación: límites de uso de cada cuenta (2026-12-14)

`AccountsUsage(tool)` devuelve lo que le queda a cada cuenta, tal como lo dejó la herramienta en disco la última vez que habló con su servidor. No usa la red, ni la sesión de la cuenta, ni lanza procesos. Se lee con `useAccountsUsage` (clave `accounts:usage`: cualquier operación con cuentas la vuelve a leer).

- `AccountUsage {tool, name, state, live, canProbe, readAt, plan, windows: UsageWindow[], error}`, con `canProbe` = se le puede preguntar en vivo con `AccountUsageProbe` (aunque lo apunte en disco), y con `state` = `ok`, `no_data` (aún no lo apuntó), `unsupported` (la herramienta ni lo deja en disco ni se le puede preguntar), `live` (se le pregunta en vivo con `AccountUsageProbe`) o `error` (el texto, en `error`).
- `UsageWindow {kind: "5h"|"week"|"other", scope, minutes, usedPercent, leftPercent, resetsAt, renewed}`. Los porcentajes van de 0 a 100. `scope` acota a unos modelos («Opus», «Sonnet»). `renewed` dice que la ventana se renovó después de apuntarse el dato: lo gastado ya no cuenta, y la app enseña «Ya se renovó» con la barra llena.
- **De dónde sale.** Claude Code: `cachedUsageUtilization` del `.claude.json` de la cuenta (`five_hour`, `seven_day` y, si los hay, `seven_day_opus` y `seven_day_sonnet`). Codex: el último `rate_limits` de sus rollouts más recientes (`primary` y `secondary`, por `window_minutes`). OpenCode: `unsupported`. Antigravity no lo guarda: `live` (abajo). Los dos formatos son internos y sin documentar: si cambian, no hay dato (nunca un error).
- **La misma cuenta en dos carpetas** (mismo `accountUuid` de Claude) comparte límites: las dos enseñan el dato más reciente.
- **En la app:** Inicio abre con «Lo que te queda» (una tarjeta por cuenta con dato o sin él todavía; las de herramientas que no lo apuntan no salen, y si ninguna lo apunta, la sección tampoco). En Gestión → Cuentas, cada fila y cada tarjeta lleva sus barras (`UsageMeters`): lo que **queda**, en verde, ámbar por debajo del 30 % y rojo por debajo del 10 %, cuándo se renueva y de cuándo es el dato.
- La CLI hace lo mismo con `copysse account usage [-t HERRAMIENTA] [--json]` (docs/SERVIDOR.md §18.5).
- **Claude Code y Codex, en vivo** (pedido del usuario, 2026-12-14: la app decía «queda todo» cuando ya se había gastado). Lo apuntado en disco solo se pone al día cuando la herramienta habla con su servidor, así que puede ir muy atrasado. Las dos implementan también `UsageProber` (`canProbe`), y su tarjeta o fila enseña lo apuntado con «Consultar ahora»; Inicio tiene «Consultar todas». Sin gastar turnos ni tokens:
  - **Claude Code:** `GET https://api.anthropic.com/api/oauth/usage` (lo mismo que pide Claude Code para `/usage`; `anthropic-beta: oauth-2025-04-20`) con el `accessToken` de `claudeAiOauth` de la cuenta (archivo o Llavero) o, sin él, la llave guardada por copysse (el servidor puede rechazarla: 403, se dice). Misma forma que `cachedUsageUtilization`. **Nunca renueva la sesión ni escribe nada:** si el token caducó (o el servidor responde 401) dice que se abra `claude` en esa cuenta y se vuelva a consultar, porque el `refreshToken` es de un solo uso y renovarlo aquí dejaría fuera a Claude Code (y al otro equipo, si la sesión se copió). Dirección sin documentar: si cambia, es un error, no un dato falso.
  - **Codex:** `codex app-server` por JSON-RPC (`initialize`, `initialized`, `account/rateLimits/read`), el servidor oficial de sus extensiones; se cierra la entrada al recibir la respuesta. Corre con el `CODEX_HOME` real de la cuenta, no con una copia: si Codex tiene que renovar la sesión, la guarda donde la espera (en una copia la renovaría y dejaría inválida la de la cuenta). Toca sus bases de datos de estado como cualquier arranque de Codex; no abre conversaciones. Con clave de API no hay límites: se dice.
  - Si preguntar falla, se sigue viendo lo apuntado, con el error al lado.
- **Antigravity, en vivo** (2026-12-14). `AccountUsageProbe(tool, name)` ejecuta `agy --output-format json -p "/usage"` (agy 1.5.21 o posterior; en una anterior, `/usage` podría llegar al modelo) y devuelve lo que **queda** de cada grupo de modelos («Gemini», «Claude y GPT»), con 5 h y semana. Usa la sesión de la cuenta y no gasta turnos ni tokens; si la respuesta trae turnos o no es la orden `usage`, es un error. **No deja nada en la cuenta:** corre con `--gemini_dir` en una carpeta temporal privada (`copysse-agy-usage-`, infra/scratch: si el proceso muere, la barre el siguiente arranque), con una copia de la llave de la cuenta (la principal usa el llavero del sistema) y una carpeta de trabajo vacía. Al terminar se borra entera: ni logs, ni índices de conversaciones, ni historial en `~/.gemini*`.
- **Cuándo se pregunta** lo elige Ajustes → «Lo que te queda» → «Consultar lo real» (antes «Consultar Antigravity»; vale para las tres) (`copysse.liveUsage`, lista cerrada): «Al pulsar» (por defecto: «Consultar ahora» en su tarjeta o fila) o «Automático» (al abrir Inicio o Cuentas, y como mucho cada 5 minutos). La respuesta se guarda solo en memoria (`liveUsage:TOOL:NOMBRE`, fuera de `MUTABLE_QUERIES`: una operación no vuelve a preguntar). En la CLI, `copysse account usage --live` (pregunta a todas las que se puede, también las que lo apuntan en disco).

## Ampliación: conectar, workspaces y usar en el servidor (v0.5.0, 2026-12-24)

Los tipos, en `desktop/frontend/src/bridge/{serverTypes,workspaceTypes,opTypes}.ts` y, con los mismos nombres, en `internal/desktop/dto*.go`. Qué hace cada cosa: [API_v0.5.0.md](API_v0.5.0.md) §4 y §5.

| Método | Devuelve / Notas |
|---|---|
| `SSHHosts()`, `LocalSSHKeys()`, `PickSSHKey()` | Los alias de `~/.ssh/config`, las llaves de `~/.ssh` (nunca su contenido) y el diálogo para elegir una |
| `StartServerConnect(req, contraseña)` | Conecta y recuerda. Pregunta la huella nueva (`host_key`, **de peligro**) y, si la llave tiene una frase, la pide con `op:input`. Si falta la contraseña, `op:error` lo dice |
| `StartServerInstallKey(server, contraseña)` | «No volver a pedir la contraseña» |
| `SelectServer(name)`, `ServerDisconnect(name)`, `StartServerForget(name)` | El último usado, cerrar la conexión y quitarlo de aquí. La conexión de la app dura 30 min sin uso y se cierra al salir |
| `ServerSummary(server)` | Todo de un vistazo; lo que falla, en `errors` |
| `Workspaces(server, items)`, `StartWorkspaceNew(server, name, encrypted, frase)`, `StartWorkspaceOpen(server, name, frase)`, `StartWorkspaceRemove(server, name)` | `plain_space` y `space_rm`, **de peligro** |
| `StartWorkspacePair(server, name)`, `StartWorkspaceOpenCode(server, name, código)` | El código llega en `op:done.secretCode` |
| `StartWorkspaceNewRecovery(server, name, path)` | Guarda el código de recuperación en `path` (de `SaveFile`; nuevo) antes de crear. El código no cruza el puente |
| `LooseList(server)`, `StartLoosePush(req, frase)`, `StartLoosePull(req, frase)`, `StartLooseRemove(server, ids)` | `loose_plain` y `loose_rm`, **de peligro** |
| `StartServerRun(req, frase)` | «Usar en el servidor». La frase, solo si es algo suelto. Termina como un traspaso: `op:done.handoff` |

**Cambios en lo anterior:**
- `op:done.secretCode` es la **única excepción** a «ningún secreto va hacia el frontend»: solo en `StartWorkspacePair`. Vive en el estado de esa operación y se pierde al cerrar el diálogo; nunca en una caché, `localStorage` ni un registro.
- `StartServerUse` desaparece (`StartServerConnect`), y `StartServerSetup` ya no recibe la frase del espacio.
- `Deliveries`, `ExtRemoteList` y `ExtRemoteShow` reciben el workspace (`""` = el último usado).
- `HandoffReturn` gana `savedSpace` y `savedRev`: dónde quedó guardado lo que se trajo.
