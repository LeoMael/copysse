# copysse — diseño (propuesta v1)

CLI para llevar agentes de programación de un equipo a otro sin iniciar sesión por web en el destino, y para manejar varias cuentas a la vez. Cubre tres cosas: el inicio de sesión, las sesiones de chat y las cuentas múltiples.

- **Herramientas:** Claude Code es la prioridad y tiene soporte completo. También Codex CLI, Antigravity CLI (`agy`) y OpenCode, con el nivel que permita cada una.
- **Sistemas:** Linux, macOS y Windows (nativo y WSL).

Estado: propuesta, todavía sin código. Fecha: 2026-11-13.
Versiones de referencia en el equipo de origen: claude 2.1.323, codex-cli 0.167.0, agy 1.5.8, opencode 2.2.5.

Etiquetas usadas: **[DOC]** está en la documentación oficial; **[LOCAL]** lo observé en este equipo; **[?]** está sin verificar.

---

## 1. Lenguaje: Go (cambia respecto a la v0, que proponía Python)

Al añadir Windows y los llaveros del sistema, Go encaja mejor:

| Necesidad | Go | Python con solo stdlib |
|---|---|---|
| Un ejecutable sin instalar nada en el destino (Windows, Mac, Linux) | Sí: compilación cruzada a `copysse-linux-amd64`, `copysse-darwin-arm64` y `copysse.exe` | No: Windows necesita instalar Python, y en Mac depende de las herramientas de Xcode |
| Llavero del sistema (Codex en modo keyring, Claude en macOS, `agy`) | `zalando/go-keyring`: Secret Service, Keychain y Credential Manager | No hay nada en la stdlib |
| SQLite (Codex, `agy`, OpenCode) | `modernc.org/sqlite`, en Go puro | `sqlite3` (sí) |
| Cifrar el paquete del USB en todos los sistemas | `filippo.io/age` con frase de paso, integrado | Depende de que `gpg` esté instalado, y en Windows no suele estarlo |
| JSONL, tar.gz, ssh | Sí | Sí |

Los tres ejecutables caben en el USB junto con el paquete.

```
CLAUDE_COPY/
├── cmd/copysse/main.go
├── internal/
│   ├── cli/          # subcomandos (cobra)
│   ├── platform/     # rutas por SO, shell (zsh, bash, PowerShell), permisos/ACL, WSL
│   ├── bundle/       # tar.gz + manifest.json + cifrado age
│   ├── secret/       # archivo 600 / llavero; nunca por argv
│   ├── transport/    # ssh/scp
│   └── tools/        # un adaptador por herramienta
│       ├── tool.go   # interfaz común
│       ├── claude/
│       ├── codex/
│       ├── agy/
│       └── opencode/
├── testdata/         # fixtures sintéticos; nunca sesiones ni credenciales reales
└── docs/DISENO.md
```

### Interfaz del adaptador

```go
type Tool interface {
    Name() string                       // "claude", "codex", ...
    Detect() (version string, ok bool)
    Home(account string) string         // carpeta de datos de esa cuenta
    AccountEnv() string                 // CLAUDE_CONFIG_DIR, CODEX_HOME, "" si no hay
    AuthModes() []AuthMode              // token, creds-file, keyring, native, guided
    ExportAuth(mode, account) / ImportAuth(...)
    AuthStatus(account) (Status, error)
    ListSessions(project, account) ([]Session, error)
    ExportSessions(ids, opts) / ImportSessions(bundle, opts)
    ResumeHint(session, cwd) string     // comando para reanudar
}
```

## 2. Comandos

`--tool` (o `-t`) vale `claude` por defecto.

```
copysse tools                                   # qué herramientas hay, versiones y soporte

copysse session list    [-t T] [--project RUTA|--all] [--account A]
copysse session export  [-t T] [ID...] [-o paquete.copysse] [--with-memory] [--with-checkpoints] [--encrypt]
copysse session import  PAQUETE [--cwd RUTA] [--account A] [--with-memory] [--with-checkpoints]
                      [--no-rewrite] [--force] [--dry-run] [-y]   # memoria y checkpoints solo si se piden
copysse session send    HOST [-t T] [ID...] [--cwd RUTA_REMOTA]
copysse session copy    ID --to-account A [-t T]

copysse auth setup      [-t T] [--account A]       # guía el método recomendado de cada herramienta
copysse auth export     [-t T] --mode token|creds -o ARCHIVO   # siempre cifrado
copysse auth import     ARCHIVO [--account A]
copysse auth send       HOST [-t T] [--mode ...]   # el secreto viaja por stdin de ssh
copysse auth status     [-t T|--all] [--account A]
copysse auth revoke-help [-t T]

copysse ext list        [-t T] [--account A] [--kind skill,command,agent,rule] [--project RUTA] [--all-info]
copysse ext diff        [-t T[,T...]] [--accounts A,B,...|--all] [--all-tools] [--kind ...]   # matriz de cuentas y herramientas
copysse ext copy        --from T[:A] --to T[:A] (--kind ...|--name TIPO:NOMBRE,...|--all)
                      [--replace] [--with-secrets] [--dry-run] [--codex-agents-dir] [-y]
copysse ext export      --from T[:A] (--kind ...|--name ...|--all) [--project RUTA] [--with-secrets] [-o paquete.copysse] [-y]
copysse ext import      PAQUETE [--to T[:A] | --to :A] [--kind ...] [--name ...] [--replace] [--with-secrets] [--dry-run] [-y]

copysse account add     NOMBRE [-t T] [--copy settings,hooks,claude-md,skills,agents,commands]
copysse account list    [-t T]
copysse account remove  NOMBRE [-t T]

copysse shell-init      [--shell zsh|bash|pwsh]    # genera funciones por cuenta
copysse doctor
```

Un mismo paquete puede llevar sesiones de varias herramientas. Todo lo que escribe acepta `--dry-run` y hace una copia de respaldo antes de pisar algo.

### Extensiones (`copysse ext`)

Skills, commands, agents y reglas (el modelo y las reglas están en `EXTENSIONES.md`). Es una CLI fina: opciones → `app.Extensions` → `present`; los archivos `cmd/copysse/ext*.go` no contienen lógica de negocio.

- **Extremos.** `--from` y `--to` se escriben `HERRAMIENTA[:CUENTA]` (`claude`, `claude:trabajo`, `codex`); sin cuenta, la principal. `ext list` usa `-t` y `--account` como `session list`. `ext import` sin `--to` instala en la herramienta del paquete y su cuenta principal; `--to :CUENTA` indica solo la cuenta y toma la herramienta del paquete.
- **Qué elegir.** `--kind skill,command,...` elige todas las de esos tipos; `--name` elige por nombre (`skill:mi-skill` o solo el nombre si hay un único `--kind`); `--all` son los cuatro tipos. En `copy` y `export` hay que dar uno de los tres; en `import`, sin nada se instala todo el paquete. `--all` no se combina con `--kind`/`--name`. Un tipo desconocido, o conocido pero aún sin soporte (`mcp`, `plugin`…), da un error que lista los válidos.
- **`ext diff`.** Sin opciones compara todas las cuentas de la herramienta. `--accounts a,b` compara esas cuentas (`claude:a,codex:b` para mezclar herramientas); `-t claude,codex,agy` o `--all-tools` compara la cuenta principal de cada herramienta (con `--all`, todas sus cuentas). Las extensiones del equipo (agy) salen en una sola columna por herramienta.
- **No se pisa nada.** Lo que ya existe y es distinto se conserva; `--replace` lo reemplaza con respaldo. `--dry-run` muestra el plan y simula sin escribir (en `copy` e `import`). `--codex-agents-dir` instala las skills de Codex en `~/.agents/skills` (compartido) en vez de en la carpeta de la cuenta.
- **Confirmaciones.** Cada operación que escribe muestra el plan y pregunta (`-y` acepta sin preguntar). Sin terminal y sin `-y` cancela con un mensaje propio («no hay terminal para preguntar… usa -y», distinto de «cancelado» a secas cuando el usuario dice que no), sin escribir ni pedir la frase de paso; la pregunta sale una sola vez (el plan no la repite). Lo que ejecuta código y lo que lleva secretos se pregunta aparte, destacado.
- **Secretos.** Por defecto no viajan (quedan como `${NOMBRE}`). Con `--with-secrets` en `export`, el paquete se cifra con una frase de paso (la misma ruta que `auth export`: terminal, o la entrada estándar sin terminal); en `import` hace falta la misma frase para descifrarlos, y se pide **después** de mostrar el plan y confirmar (si el usuario cancela, o con `--dry-run`, nunca se pide). La salida nunca muestra valores, solo nombres de variables.
- **Errores y salida.** Una herramienta sin soporte, una cuenta inexistente o una selección vacía salen en español con la pista de qué hacer (`present.CLIFlags` escribe `-t`/`--account` de la pista). Ctrl-C termina con código 130 como el resto de comandos.

## 3. Nivel de soporte por herramienta

| | Claude Code | Codex CLI | Antigravity `agy` | OpenCode |
|---|---|---|---|---|
| **Login sin web en el destino** | **Token** `setup-token` (1 año) [DOC] | **`codex login --device-auth`** [DOC]: el código se aprueba desde otro dispositivo | **Flujo manual por URL** [DOC]: abres la URL en otro equipo y pegas el código | **`opencode auth export/import`** [DOC] (nativo) |
| **Copiar credenciales** | `.credentials.json` (Linux/Windows); Llavero en macOS [DOC] | `auth.json` [DOC]. **Es mover, no compartir**: la doc prohíbe usar el mismo archivo en dos equipos | No: solo en el llavero del sistema [DOC] | Ya incluido en el export nativo |
| **Sesiones** | jsonl + subagentes + memoria; reescribe `cwd` | rollout `.jsonl` + `session_index`; Codex reconstruye su SQLite [LOCAL]; **nunca se copian sus `.sqlite`** | `conversations/<id>.db` + `brain/<id>` [LOCAL]; **experimental**: la CLI consulta el servidor al reanudar [DOC] | **`opencode session export/import`** [DOC] (nativo) |
| **Reanudar** | `claude --resume <id>` | `codex resume <id>` (o `--all`) | `agy --conversation <id>` | `opencode -s <id>` |
| **Varias cuentas** | `CLAUDE_CONFIG_DIR` [DOC] | `CODEX_HOME` (la carpeta debe existir) [DOC] | No documentado: **no soportado** en v1 | Nativo: `opencode auth switch` [DOC] |
| **Prioridad** | Fase 1–3 completa | Fase 5 | Fase 6 (solo guía y sesiones experimentales) | Fase 6 (envoltorio fino) |

Principio general: **si la herramienta ya tiene un mecanismo oficial, copysse lo usa** (device-auth, export de OpenCode). Copiar archivos queda como alternativa y siempre se avisa de que no es oficial.

## 4. Sistemas operativos

| | Linux / WSL | macOS | Windows nativo |
|---|---|---|---|
| Datos de Claude | `~/.claude`, `~/.claude.json` | igual | `%USERPROFILE%\.claude`, `%USERPROFILE%\.claude.json` [DOC] |
| Credenciales de Claude | `.credentials.json` 0600 | **Llavero**, una entrada por `CLAUDE_CONFIG_DIR`; nombre del servicio sin documentar [?] | `.credentials.json` con la ACL del perfil [DOC] |
| Datos de Codex | `~/.codex` | igual | `%USERPROFILE%\.codex` [DOC] |
| Datos de `agy` | `~/.gemini/antigravity-cli` [LOCAL] | [?] | `%USERPROFILE%\.gemini\…` (comunidad) |
| Datos de copysse | `~/.config/copysse` | `~/Library/Application Support/copysse` | `%APPDATA%\copysse` |
| Integración de shell | funciones en `~/.config/copysse/shell.zsh` / `.bash` | igual (zsh) | funciones en `$PROFILE` de PowerShell |
| Protección del token | `chmod 600` | `chmod 600` | `icacls`: solo el usuario actual |

**Ejemplo de función de cuenta en PowerShell.** El token se lee en cada llamada y el entorno se restaura al salir:

```powershell
function claude2 {
  $old = $env:CLAUDE_CONFIG_DIR, $env:CLAUDE_CODE_OAUTH_TOKEN
  try {
    $env:CLAUDE_CONFIG_DIR = "$HOME\.claude-cuenta2"
    $env:CLAUDE_CODE_OAUTH_TOKEN = (Get-Content -Raw "$env:APPDATA\copysse\tokens\claude-cuenta2").Trim()
    claude @args
  } finally { $env:CLAUDE_CONFIG_DIR, $env:CLAUDE_CODE_OAUTH_TOKEN = $old }
}
```

### Rutas de sesión entre sistemas distintos

- Carpeta de proyecto de Claude: cada carácter no alfanumérico pasa a `-` [DOC]. Por ejemplo, `C:\Users\mael\repo` → `C--Users-mael-repo`. Esto es una inferencia de la regla documentada; se verifica en E5.
- Al pasar entre sistemas, `--cwd` es **obligatorio**: copysse no adivina una ruta Windows a partir de una Unix.
- Se reescribe solo el `cwd` de los metadatos (`cwd` en Claude, `session_meta.cwd` en Codex). Las rutas y los comandos Bash que aparecen dentro de la conversación no se tocan. copysse avisa de que el historial menciona otro sistema.
- WSL cuenta como Linux y tiene su propio `~/.claude`, distinto del de Windows. `doctor` lo detecta y pregunta a cuál de los dos copiar.
- Hooks `.sh` copiados a Windows nativo: se avisa de que necesitan Git Bash (`CLAUDE_CODE_GIT_BASH_PATH`). Si no está, Claude usa PowerShell y el hook no se ejecuta. Esto es importante para tu hook `block-claude-coauthor.sh`.
- Transporte hacia Windows: en Windows el servidor SSH casi nunca está activo, así que lo normal es un paquete en USB o en una carpeta compartida. `send` por ssh es para Linux o Mac de destino, o para Windows con OpenSSH Server.

## 5. Claude Code en detalle (prioridad)

### Inicio de sesión

**A. Token** (recomendado)
- Requiere plan Pro, Max, Ultra, Team o Enterprise.
- Solo sirve para peticiones al modelo: no funcionan Remote Control ni los conectores de claude.ai; los MCP locales sí.
- `--bare` lo ignora.
- Se guarda en el archivo de tokens de copysse y lo cargan las funciones de shell.
- Se verifica con `claude auth status --json`: debe devolver `authMethod: "oauth_token"` y salir con código 0.

**B. Copia de credenciales** (no oficial)
- Se avisa de que el `refreshToken` queda compartido entre los dos equipos.

### Sesiones

- Contenido del paquete:
  - siempre `projects/<enc>/<id>.jsonl` y la carpeta `<id>/` (subagentes y resultados de herramientas);
  - con `--with-memory`, `memory/`, que se toma de la raíz git y no del cwd [DOC];
  - con `--with-checkpoints`, `file-history/<id>`.
- Al importar:
  - Se calcula la carpeta de destino. Si el nombre pasa de 200 caracteres, se busca una carpeta existente.
  - Si la ruta cambió, se reescribe `cwd` línea a línea. Las líneas sin `cwd` se copian byte a byte y se guarda respaldo.
  - El mtime se pone en "ahora", para que la limpieza de 30 días no borre la sesión.
  - Si el ID ya existe en otro proyecto, se detiene: `--resume` se niega a abrir IDs ambiguos [DOC].
- Avisos:
  - diferencia de versión entre origen y destino;
  - sesión abierta en ese momento;
  - tamaño, porque reanudar sesiones largas consume límite;
  - `git status` sucio o commits sin push;
  - datos sensibles.

### Cuentas

- `account add` crea `~/.claude-<nombre>` (o `%USERPROFILE%\.claude-<nombre>` en Windows).
- Por defecto copia `settings.json`, `hooks/` y `CLAUDE.md`, y reescribe las rutas de los hooks. Así tu bloqueo de coautoría también vale en la cuenta 2.
- Nunca copia credenciales, `.claude.json`, `projects/` ni `history.jsonl`.

## 5b. Gestor de cuentas multi-herramienta (ampliación pedida el 2026-11-13)

copysse es también el **gestor de cuentas** de todos los agentes: varias cuentas de Claude, de Codex, etc., cada una aislada y con su propio comando. El registro (`accounts.json`) ya guarda `tool` por cuenta, así que el modelo es el mismo para todas.

| Herramienta | Aislamiento por cuenta | Comando generado | Login de la cuenta |
|---|---|---|---|
| Claude Code | `CLAUDE_CONFIG_DIR=~/.claude-<n>` [DOC] | `claude-<n>` | token (`setup-token`), `/login` o credenciales |
| Codex CLI | `CODEX_HOME=~/.codex-<n>` [DOC]; el llavero también va por `CODEX_HOME` [SRC] | `codex-<n>` | `codex login --device-auth` o mover `auth.json` |
| OpenCode | cuentas nativas (`opencode auth list/switch`) [DOC] | — (copysse solo las muestra y cambia) | `opencode auth login` |
| Antigravity `agy` | `--gemini_dir` + `AGY_CLI_FORCE_FILE_TOKEN_STORAGE=1` (>= 1.5.16) | `~/.gemini-copysse-<cuenta>` | cuentas aisladas y login desde la app; traslado de credenciales pendiente |

Comandos (la misma CLI para todas, con `--tool`):
```
copysse account add trabajo --tool codex      # crea ~/.codex-trabajo + función codex-trabajo
copysse account list [--tool T]               # todas las cuentas de todas las herramientas: estado de login, email, sesiones
copysse account use trabajo --tool claude     # el comando "claude" a secas pasa a usar esa cuenta (función generada)
copysse account rename / remove
copysse profile add trabajo --claude trabajo --codex trabajo   # opcional: perfil que agrupa cuentas
copysse profile use trabajo                   # activa todas las cuentas del perfil en la shell
```
Reglas: nunca se mezclan credenciales entre cuentas; `use` solo cambia funciones de shell (no mueve archivos); toda cuenta se puede exportar/importar con `auth` y sus sesiones con `session --account`.

## 6. Seguridad (común a todas las herramientas)

- Los secretos nunca pasan por argv, logs ni el portapapeles.
- Lo que se exporta a archivo se cifra siempre con age y frase de paso. Al importar, copysse ofrece borrar el archivo del medio.
- `auth revoke-help` por herramienta:
  - **Claude:** `claude auth logout`. Revocar en el servidor no está documentado [?].
  - **Codex:** `codex logout`. Si se copió `auth.json`, cerrar sesión en el origen.
  - **agy:** `/logout`.
  - **OpenCode:** `opencode auth logout`.

## 7. Pendientes a verificar con pruebas aisladas

Se prueban en carpetas temporales, sin tocar tus datos reales.

| # | Pregunta |
|---|---|
| E1 | Claude con solo `CLAUDE_CODE_OAUTH_TOKEN` en una carpeta limpia: ¿sale la pantalla de bienvenida o de login? (necesita que generes un token) |
| E2 | `claude --resume` con un jsonl movido a otra ruta, con y sin reescribir `cwd` |
| E3 | Codex: ¿basta copiar el rollout para que `codex resume <id>` funcione en un `CODEX_HOME` nuevo? (`migrate-rollouts` ya lo detecta [LOCAL]) |
| E4 | `agy`: ¿se puede reanudar una conversación copiada, con la misma cuenta, en otro equipo? |
| E5 | Claude en Windows: nombre real de la carpeta para `C:\…` y reanudar una sesión que vino de Linux |
| E6 | Claude en macOS: nombre del servicio del Llavero (para el modo B) |

## 8. Fases

1. **Base y sesiones de Claude** (Linux): `platform`, `bundle`, `session list/export/import`. ✅ Hecha el 2026-11-13; falta E2 (probar `claude --resume` real).
2. **Cuentas de Claude:** `account`, `shell-init` (zsh y bash), `doctor`.
3. **Login de Claude:** modos A y B, `auth send`, cifrado age; E1.
4. **Windows y macOS para Claude:** PowerShell, ACL, rutas cruzadas, Llavero; E5 y E6.
5. **Codex:** device-auth guiado, mover `auth.json`, sesiones y **cuentas con `CODEX_HOME`** (mismo gestor de cuentas, `--tool codex`); `account use`; E3.
6. **OpenCode** (envoltorio de sus comandos nativos) y **agy** (guía de login y sesiones experimentales); E4.
7. **Interfaz visual** (pedida por el usuario el 2026-11-13). Usa el mismo núcleo: la interfaz solo llama a los paquetes `internal/...` y no duplica lógica. Opciones:
   - **TUI** dentro de la terminal (Go + Bubble Tea): `copysse ui`. Va en el mismo ejecutable y sirve por SSH. Recomendada como primer paso.
   - **App de escritorio** (Wails, con Go en el backend y web en el frontend): ventanas, arrastrar un `.copysse` para importarlo, botón "enviar al PC". Cuando el núcleo esté estable.
   - Pantallas mínimas: lista de sesiones por proyecto (filtro, tamaño, si está abierta), asistente de exportar/importar con los avisos, cuentas con su estado de login y estado por herramienta (Claude, Codex, agy, OpenCode).
   - Regla: todo lo que hace la interfaz debe poder hacerse también por CLI. Las confirmaciones de seguridad (datos sensibles, secretos) no se pueden saltar desde la interfaz.

## 9. Estado (2026-11-14)

| Fase | Estado | Pendiente de verificación real |
|---|---|---|
| 1. Sesiones de Claude | ✅ | E2: `claude --resume` en otro equipo |
| 2. Cuentas de Claude | ✅ `account add/list/use/remove`, funciones zsh/bash/pwsh, email por cuenta | Uso con cuentas reales |
| 3. Inicio de sesión de Claude | ✅ token, credenciales, export/import cifrado, `send` por ssh | E1: arrancar con solo el token |
| 4. Windows y macOS | ✅ código y binarios para Windows; Llavero experimental | Ejecutar en un Windows real; E6 en un Mac |
| 5. Codex | ✅ sesiones (9 rutas de cwd), auth (mover `auth.json`), cuentas con `CODEX_HOME` | E3: `codex resume` en otro equipo |
| 6. OpenCode y agy | ✅ OpenCode (sobre su CLI); agy experimental | E4: reanudar en agy |
| 7. Interfaz visual | ✅ TUI (`copysse ui`) y app de escritorio (`desktop/build/bin/copysse-desktop`, `.exe`) | Probar en Windows; compilar en un Mac |
| Arquitectura | ✅ hexagonal; `make lint-strict` con 0 incumplimientos; 3 revisiones independientes resueltas | — |

Cómo compilar: `make build` (CLI), `make dist` (CLI para los 6 sistemas), `make desktop-build` (Linux), `make desktop-windows` (Windows desde Linux).

## 10. Pendiente (anotado el 2026-11-14, a petición del usuario)

Límites **locales** de duración de credenciales. No revocan nada en el servidor de Anthropic: la llave de `setup-token` dura 1 año y la revocación en el servidor no está documentada.
1. **Caducidad del archivo que viaja** (`.copysse-auth`): 24 h por defecto, configurable. Pasado ese plazo, `import` se niega a usarlo.
2. **Caducidad de la llave por equipo y cuenta**, por ejemplo `--expires 30d`:
   - al vencer, la función de shell deja de inyectar el token;
   - copysse borra la llave y avisa.
3. **Aviso antes de la caducidad anual** de la llave, en Diagnóstico y en `auth status` ("caduca en N días").
4. **"Olvidar en este equipo"** (`auth forget`) accesible desde la app de escritorio.
- `auth token install` no acepta `-y` como el resto de comandos (coherencia de opciones; anotado el 2026-11-14).
