# Extensiones: skills, agents, commands, reglas, MCP, plugins

Documento normativo, complemento de `ARQUITECTURA.md` (mismas reglas medibles de §4).
Fecha: 2026-11-18; última revisión, 2026-12-01 (v0.4.0: §6, §12 y §13). Se basa en tres informes de campo (Claude Code, Codex 0.167.0 y agy 1.5.8) hechos sobre archivos reales y documentación oficial.

## 1. Qué se quiere

Que copysse **detecte, ordene, compare, exporte, importe y pase** las extensiones de una cuenta:

- entre cuentas de la misma herramienta (`claude` → `claude2`),
- entre herramientas (Claude ↔ Codex ↔ agy),
- entre equipos (paquete `.copysse`),

con avisos claros de lo que se pierde, de lo que lleva secretos y de lo que ejecuta código.

## 2. Alcance de cada extensión: ¿por cuenta o todo junto?

No hay una respuesta única. Cada extensión tiene un **alcance** (`domain.ExtScope`) y la detección lo muestra:

| Alcance | Significa | Ejemplos |
|---|---|---|
| `account` | Vive en la carpeta de la cuenta; cada cuenta tiene las suyas | Claude `<Home>/skills`, `agents`, `commands`, `plugins`; Codex `$CODEX_HOME/skills`, `prompts`, `config.toml` |
| `machine` | Lo comparten las cuentas del equipo | agy `~/.gemini/config/*` (la cuenta **principal**); Codex `~/.agents/skills` |
| `project` | Vive en el repositorio, vale para cualquier cuenta que lo abra | `<proy>/.claude/skills`, `<proy>/.agents/skills`, `.mcp.json` |

Consecuencias:
- **agy:** la cuenta principal guarda sus extensiones en `~/.gemini/config`, que es del equipo; las cuentas **añadidas** con copysse (`~/.gemini-copysse-<nombre>`) están aisladas y tienen las suyas. Así, lo del equipo se puede copiar a una cuenta añadida y al revés. Lo que no tiene sentido es pasar lo de alcance `machine` a otra cuenta que lo comparte: `Extensions.Transfer` da error si todo lo elegido es eso (si hay mezcla, omite lo compartido con un aviso) y `Extensions.Matrix`, igual al comparar cuentas de una herramienta que solo tienen extensiones del equipo. Los avisos de «compartido por todas las cuentas» (`WarnShared`, `WarnMachineScope`) solo salen para lo que de verdad se instala o reemplaza.
- **La misma en la cuenta y en el equipo (v0.4.0).** El alcance va en la identidad (`ExtRef.Scope`): por nombre hay que decirlo (`--scope account|machine` en show, rm, copy, export y push); por tipo va la de la cuenta y se avisa de la otra (`ext_other_scope`). Nada se pierde en silencio.
- Las de proyecto solo se **listan y exportan** (viajan con git); no se "pasan entre cuentas" porque ya valen para todas.
- La cuenta principal de Claude sin `CLAUDE_CONFIG_DIR` guarda `.claude.json` **fuera** de su carpeta (`~/.claude.json`); las cuentas extra lo guardan dentro. El adaptador resuelve esa ruta con la misma lógica que `seed.go`.

## 3. Modelo canónico (hub-and-spoke)

Con N herramientas, traducir de dos en dos es N². Se traduce **siempre vía un modelo canónico**: cada adaptador sabe leer su formato hacia el canónico y escribir desde el canónico a su formato. Añadir una herramienta = un adaptador, nada más (OCP, como §1 de `ARQUITECTURA.md`).

```go
package domain

type ExtKind string   // skill, command, agent, rule, mcp, plugin, marketplace, hook
type ExtOrigin string // user, project, plugin, synced (claude.ai), builtin, managed
type ExtScope string  // account, machine, project

// TransferMode dice cómo viaja una extensión.
type TransferMode string // files | merge | reference | info

// Extension es una fila del inventario. No lleva contenido ni secretos.
type Extension struct {
    Tool        ToolID
    Account     string // "" si el alcance es machine o project
    Kind        ExtKind
    Name        string // identidad legible (nombre del frontmatter, clave MCP, id plugin@mkt)
    Key         string // identidad normalizada: Kind + nombre NFKC en minúsculas
    Origin      ExtOrigin
    Scope       ExtScope
    Project     string // ruta del proyecto si Scope == project
    Version     string
    Hash        string // hash del contenido (ver §4.1); "" si no aplica
    Description string
    Path        string // solo para mostrar
    Transfer    TransferMode
    HasSecrets  bool   // lleva o puede llevar secretos
    RunsCode    bool   // ejecuta, o puede ejecutar, código (§6)
    Plugin      bool   // es también un plugin (§6)
    Warnings    []Warning
}

// ExtPayload es el contenido canónico de una extensión, para exportar/instalar.
type ExtPayload struct {
    Ext   Extension
    Files []PayloadFile // skill, command, agent, rule: árbol relativo, modo y bytes
    MCP   *MCPServer    // kind == mcp
    Plugin *PluginRef   // kind == plugin: referencia, nunca archivos
}
```

`MCPServer` canónico: `Name`, `Transport` (`stdio` | `http`), `Command`, `Args`, `Env`, `Cwd`, `URL`, `Headers`, `Disabled`, y `Extra` (claves que no tienen equivalente, conservadas para avisar de la pérdida). Los valores sensibles viajan como `SecretRef{Name, Value}`; ver §6.

## 4. Puertos (pequeños, opcionales, ISP)

Cada adaptador implementa solo los que soporta y la app los descubre con `app.As`.

```go
package app

type ExtensionCatalog interface {
    // Solo lectura. No descubre skills de plugins/synced como "de usuario".
    ListExtensions(ctx context.Context, acc domain.Account, q ExtQuery) (ExtList, error)
}
type ExtensionReader interface {
    // Lee una o varias extensiones en forma canónica. No escribe nada.
    ReadExtensions(ctx context.Context, acc domain.Account, keys []ExtRef) ([]domain.ExtPayload, []domain.Warning, error)
}
type ExtensionWriter interface {
    // Describe cómo instalar; devuelve un plan fsplan (no escribe). Traduce el
    // canónico a su formato y avisa de lo que pierde (WarnLossy).
    PlanExtensionInstall(ctx context.Context, acc domain.Account, p []domain.ExtPayload, req ExtInstallRequest) (*ExtInstallPlan, error)
}
type NativeExtensionInstaller interface {
    // Para plugins: ejecuta la CLI nativa (claude plugin install, codex plugin add,
    // agy plugin install/import). Mismo patrón que NativeImporter.
    PlanNativeInstall(...) / RunNativeInstall(...)
}
```

`ExtList` lleva la herramienta y la cuenta listadas (`Tool`, `Account`, que pone `Extensions.List`), `[]domain.Extension`, `[]domain.Warning` y el `Scope` de cada fila. `ExtQuery`: tipos, orígenes, `Project string` (opcional) y `IncludeInfoOnly bool`.

### Casos de uso (`internal/app/ext_*.go`)

- `Extensions.List(acc, q)` → inventario ordenado (tipo → origen → nombre).
- `Extensions.Matrix(accs, q)` → una fila por `Key`, una columna por cuenta, estado `same | differs | missing | info`. Compara por `Key` y `Hash`.
- `Extensions.Transfer(ctx, src, dst, selection, req, c)` → `Reader(src)` → `Writer(dst)` → `Installer`. Es **un solo flujo** para cuenta→cuenta, herramienta→herramienta y equipo→equipo (el paquete solo serializa los `ExtPayload`).
- `Extensions.Export(...)` / `Extensions.Import(...)` → paquete `.copysse` con `manifest.kind = "extensions"` (el formato ya existe; se añade el tipo). Importar muestra el plan (`present.ExtPlan`) y pide confirmaciones antes de escribir. Con `--with-secrets` el plan se muestra con los nombres de las variables (están en el índice) y los valores de `secrets.age` se descifran —la frase de paso se pide— solo después de confirmar; se vuelve a planificar con los valores y, si el plan cambió, se aborta sin escribir.
- Errores tipados: `app.ErrExtNotFound` («no encuentro skill:x», «el paquete no trae skill:x»), `app.ErrNoExtensions`, `app.ErrUnsupported`; la CLI les añade la pista (`copysse ext list…`, `copysse ext import ARCHIVO --dry-run`) con `errors.Is`. La opción de instalación `codex-agents-dir` es la constante `app.OptCodexAgentsDir`, compartida por la CLI y el adaptador de Codex.

## 5. Dónde está cada cosa (resumen de los informes)

### 5.1 Skills, commands, agents, reglas

| Tipo | Claude | Codex | agy |
|---|---|---|---|
| Skill de usuario | `<Home>/skills/<n>/SKILL.md` (account) | `$CODEX_HOME/skills/<n>/` (account, ruta antigua aún activa) y `~/.agents/skills/<n>/` (machine) | `~/.gemini/config/skills/<n>/` (machine) |
| Skill de proyecto | `<proy>/.claude/skills/` | `<proy>/.agents/skills/` | `<proy>/.agents/skills/` (y alias `.agent`, `_agents`, `_agent`) |
| Command | `<Home>/commands/**/*.md` | `$CODEX_HOME/prompts/*.md` (obsoleto) | no existe: se convierte en skill |
| Agent | `<Home>/agents/*.md` | no existe | `~/.gemini/config/agents/*.md` |
| Regla / instrucciones | `<Home>/CLAUDE.md` | `$CODEX_HOME/AGENTS.md` | `~/.gemini/GEMINI.md`, `config/AGENTS.md`, `config/rules/*.md` (con `trigger`) |

**Nombre canónico de la regla global:** los tres catálogos devuelven la regla global principal (Claude `CLAUDE.md`, Codex `AGENTS.md`, agy `~/.gemini/GEMINI.md`) con `Name = domain.ExtNameInstructions` (`"instructions"`, clave `rule:instructions`) y su único archivo canónico `instructions.md`, así la matriz y el hash la ven como la misma extensión; `Extension.Path` y la descripción dicen cuál es el archivo real. Las demás reglas conservan su nombre propio (Codex `AGENTS.override.md` → `instructions-override`; agy `AGENTS.md`, `config-GEMINI.md`, `config-AGENTS.md` y `rules/*.md`). Los escritores también aceptan los nombres antiguos (`CLAUDE.md`, `AGENTS.md`, `GEMINI.md`) y solo instalan las instrucciones globales en el archivo principal de su herramienta (`extkit.IsGlobalRule`); otra regla en Claude o Codex sale como `unsupported` («esta herramienta solo admite una regla global»). Una carga de agy es más estricta: su `AGENTS.md` suelto es otra regla, no la global, así que `GEMINI.md` y `AGENTS.md` nunca compiten por el mismo destino. `instructions-override` de Codex solo va a `AGENTS.override.md` de Codex; en agy se instala como regla `always_on` en `rules/` con un aviso de que pierde su prioridad, y en Claude no se instala.

El formato `SKILL.md` es el mismo en las tres (estándar Agent Skills): **carpeta entera, sin pérdida de lo esencial**. Lo que no tiene equivalente (`allowed-tools`, `model`, `context`, `argument-hint`… de Claude; `agents/openai.yaml` de Codex) se conserva en el archivo, se ignora en el destino y se **avisa**.

### 5.2 No son skills de usuario (nunca se listan ni copian como tales)

- Claude `<Home>/skills/synced/**` y `skills/.trash/**`: caché de la cuenta claude.ai (se regenera; solo se listan con `Origin = synced`, sin copiar).
- Skills de plugins (`plugins/cache/**`, `plugins/marketplaces/**`, `config/plugins/**/skills`): pertenecen al plugin (`Origin = plugin`).
- Codex `$CODEX_HOME/skills/.system/`, agy `builtin/`: vienen con el producto.
- Un escáner `**/SKILL.md` está **prohibido**: el inventario lee solo las rutas de la tabla.
- `copysse account add --copy skills` hoy copia la carpeta entera, **incluidos `synced/` y `.trash/`**. Debe pasar a usar el mismo inventario (se corrige en la fase 1).

### 5.3 MCP

| | Claude | Codex | agy |
|---|---|---|---|
| Usuario | `<Home>/.claude.json` → `mcpServers` | `$CODEX_HOME/config.toml` → `[mcp_servers.<n>]` | `~/.gemini/config/mcp_config.json` → `mcpServers` |
| Proyecto | `<proy>/.mcp.json` | `<proy>/.codex/config.toml` | `<proy>/.agents/mcp_config.json` |
| Local por proyecto | `.claude.json` → `projects[ruta].mcpServers` | — | — |

Traducción (canónico ↔ formato): `command/args/env` y `url/headers` pasan **sin pérdida** entre las tres. Con pérdida (se avisa): `cwd` (Claude no lo tiene), `type: sse` de Claude (Codex y agy no lo soportan: no se importa), `${VAR:-def}`, timeouts, listas de herramientas y `enabled/required` de Codex, `oauth`/`tools` de agy. **Conectores de claude.ai**: son del servidor, no hay archivo; solo se listan (`info`) con el aviso de que aparecen al iniciar sesión con esa cuenta y no con una llave.

### 5.4 Plugins y marketplaces

Se transfieren **por referencia**, no por archivos: `{id plugin@marketplace, source del marketplace, versión/SHA, scope, enabled}`. En el destino los instala la CLI nativa (`NativeExtensionInstaller`). No se convierten entre herramientas en la primera versión: solo se listan; la excepción es claude→agy, que ya hace `agy plugin import claude` y se delega ahí. `plugins/{cache,marketplaces,data,store,synced}` y `blocklist.json` nunca se copian. Un marketplace de origen `directory`/`file` local no es portable: se avisa de que hay que llevar también esa carpeta. Los valores sensibles de `userConfig` están en el llavero y no se copian.

### 5.5 Hooks

Claude→Claude: sí (la clave `hooks` de `settings.json` + `hooks/`, con la reescritura de rutas que ya existe en `provision_*`), con vista previa del comando y confirmación de peligro. Entre herramientas **no se traducen** (eventos y herramientas distintos): solo informativo.

## 6. Secretos y código que se ejecuta

- Un MCP puede llevar tokens en `env`, `headers`, `args` o URL. Reglas:
  1. **Por defecto el paquete no lleva valores sensibles**: se sustituyen por `${NOMBRE}` y se avisa de qué variables hay que definir en el destino. Los `${VAR}` que ya existen se copian tal cual (no son secretos).
  2. Con `--with-secrets` (y confirmación) los valores viajan, pero el paquete de extensiones se **cifra** (`SecretVault`, age) y `present` nunca los muestra (solo nombres de clave).
  3. Los tokens OAuth ya concedidos (llavero, `auth.json`, `mcp_oauth_tokens.json`) **nunca** se copian: se avisa de volver a autenticar.
- **Qué ejecuta código** (`extkit.CodeHints`): es el único criterio, y lo usan el inventario, los planes y lo que se enseña antes de instalar. **Ante la duda, ejecuta.** Cuenta:
  - los hooks, MCP, `allowed-tools`, `permissionMode` y demás permisos del encabezado;
  - las órdenes en línea (`` !`…` `` y `` ```! ``, en cualquier sitio y con saltos de línea, como las lee Claude Code);
  - un encabezado que no se sabe leer o que otra herramienta puede leer distinto (anclas, `<<`, claves repetidas, varios documentos, separadores raros);
  - los scripts y programas, también sin bit de ejecución (por extensión, `#!` o por estar en `scripts/`, `hooks/` o `bin/`), y `agents/openai.yaml`, `SKILL.json` o `SKILL.toml` con herramientas u órdenes;
  - los archivos de un tipo que no se conoce.

  Lo más grave sale primero y entero (hasta 40; de los scripts, 8, con «y N más»). Se tapan los posibles secretos antes de recortar.
- **`runs_code` es de peligro** en copy, import y pull, con lo que ejecuta cada una. **`-y` no la acepta**, ni una tubería: `--accept` o contestarla en una terminal de verdad. Igual `ext_plugin` y `with_secrets`.
- **Una skill que es también un plugin** no se instala: Claude Code adopta como plugin la carpeta de `skills/` que lleva `.claude-plugin/` en su raíz, y sus hooks, MCP y monitores arrancan **al abrir la siguiente sesión, sin usar la skill**. Cuenta como plugin una carpeta de manifiesto (`.claude-plugin`, `.codex-plugin`, `.cursor-plugin`) a cualquier nivel, o `plugin.json`, `.mcp.json`, `.lsp.json`, `.app.json`, `mcp_config.json`, `hooks.json`, `monitors.json`, `gemini-extension.json` o `marketplace.json` en la raíz. Los mismos nombres más abajo (`references/hooks.json`) son ejemplos: solo se dice qué ejecutarían.
  - La regla es la misma en las tres herramientas (una copia puede volver a Claude). Sale como `unsupported`, con `cause: plugin` y el motivo.
  - `account add --copy skills` (entre cuentas propias) solo avisa.
  - Con `--allow-plugin` se instala, con la confirmación de peligro `ext_plugin`, que dice qué y cuándo se ejecuta. `export` y `push` avisan de que lo es.
- **Posibles secretos dentro de los archivos** (`ext_filesecrets.go`, `infra/secretname`, `infra/secretscan`):
  - por nombre (la misma lista que los traspasos: `.env`, `*.env`, `.envrc`, `.npmrc`, `.netrc`, llaves, `credentials*`…), salvo la documentación, el código y las plantillas `.env.example`, donde decide el contenido (`.env*` e `id_rsa*` cuentan siempre, también `.env.sh`);
  - por contenido: claves de Anthropic, OpenAI, GitHub, GitLab, Google, npm, AWS y Slack, llaves privadas y contraseñas o claves escritas en JSON o YAML. En la documentación y el código con nombre de secretos se miran además `password = "…"`, `DB_PASS=…`, `Bearer …` y `postgres://usuario:contraseña@…`. Un ejemplo evidente («your-api-key», casi todo relleno y corto) no cuenta. Reconoce patrones: **no es una garantía**.
  - `push` no sube lo que los lleva sin `--with-secrets`. `export` lo deja fuera y lo dice («El paquete NO está completo», `omitted[]`); con `--with-files TIPO:NOMBRE[/ARCHIVO]` va lo que nombres, sin llevar los valores secretos declarados, y se confirma igual (`with_secrets`). En un archivo **van sin cifrar**.
- Escribir en `.claude.json`, `config.toml`, `mcp_config.json`, `hooks.json` y `installed_plugins.json` es una **fusión por clave**, no un reemplazo (archivos vivos, compartidos, grandes). Nunca se copia el archivo entero y nunca se toca más que la clave de la extensión. Antes de escribir se comprueba que la herramienta no esté en ejecución (`infra/sys`, procesos vivos) o se avisa.

## 7. Escritura: nuevas operaciones en `fsplan` / `fsx` (única implementación)

Los adaptadores describen; solo `infra/fsx` escribe. Se añaden dos operaciones declarativas (fase 2):

- `fsplan.MergeJSONKey{Path, Keys []string, Value, Policy}`: fusiona una clave de un JSON, conservando el resto, con escritura atómica, respaldo y rollback. Política `FailIfExists` por defecto (si la clave existe y difiere → conflicto, no sobrescribe).
- `fsplan.AppendBlock{Path, Marker, Data, Validate}`: añade un bloque de texto (tablas TOML `[mcp_servers.x]`) al final sin reserializar el archivo, y re-valida el resultado; si no valida, rollback. No hay librería TOML que reescriba: solo se parsea para **leer** y validar.

`CODEX` también puede usar su CLI (`codex mcp add`) como vía alternativa verificada (conserva comentarios), pero la vía por defecto es `AppendBlock` para no depender del binario.

## 8. Reglas de validación (todo adaptador las aplica vía `infra/extkit`)

- **Una sola librería de utilidades**, `internal/infra/extkit` (sin conocimiento de herramientas): parseo de frontmatter, validación y normalización de nombres, hash de árbol, filtro de archivos efímeros, copia que **no sigue symlinks fuera de la raíz**, `${VAR}`/sustitución. Ningún adaptador repite esa lógica.
- **Nombres:** un solo segmento de ruta (sin `/`, `..`, separadores), NFKC + minúsculas para comparar, sin control/bidi/ancho cero/`<`/`>`; reservados `synced`, `anthropic-skills*`, nombres de dispositivo de Windows; `:` y `@` inválidos en plugins.
- **Hash de árbol:** rutas relativas ordenadas + bytes + bit de ejecución; excluye `.DS_Store`, `.git`, `.in_use`, `*.tmp`.
- **Symlinks:** al exportar no se sigue ninguno que salga de la carpeta de la extensión; al instalar no se escribe a través de un symlink preexistente.
- **Frontmatter:** una skill sin `description` válida se descarta en agy; el writer de agy valida antes de instalar y avisa.
- **Colisión de nombre** en el destino: `KeepExisting` por defecto con aviso `differs`; `--replace` reemplaza con respaldo. Mismo `Hash` = idéntica, se omite.
- **Limitaciones por herramienta** (24 KB de reglas en agy, 32 KiB de AGENTS.md en Codex) se avisan al instalar.
- Rutas absolutas dentro de configuraciones (`command`, `installPath`, hooks): `pathmap` para reescribir Unix↔Windows o avisar si no se puede.

## 9. Paquetes y archivos nuevos

```
internal/domain/extension.go         tipos de §3 (sin E/S)
internal/domain/extension_mcp.go     MCPServer, SecretRef, PluginRef
internal/app/ports_ext.go            puertos de §4
internal/app/ext_list.go             Extensions.List
internal/app/ext_matrix.go           Extensions.Matrix
internal/app/ext_transfer.go         Extensions.Transfer (cuenta/herramienta/equipo)
internal/app/ext_{export,import,codec}.go   Export/Import con paquete (manifest.kind = extensions)
internal/infra/extkit/               utilidades de §8
internal/infra/mcpjson/              (fase 2, sin hacer) JSON de MCP común a Claude y agy (mcpServers)
internal/tools/claude/ext_*.go       catálogo, lectura, escritura (skills, commands, agents, rules; después MCP, plugins, hooks)
internal/tools/codex/ext_*.go        ídem; TOML de MCP en ext_mcp_toml*.go
internal/tools/agy/ext_*.go          ídem; ámbito machine
internal/present/ext*.go             tablas, matriz y plan de extensiones (único formateador)
internal/app/contracttest/ext.go     contrato común: catálogo, lectura/instalación round-trip, mutantes
internal/app/ext_{show,rm,trash,fav,plugin,inspect,filesecrets}.go, hub_ext*.go   v0.4.0 (§6, §12 y §13)
internal/infra/extstore/             papelera y favoritas
cmd/copysse/ext*.go                  copysse ext … (fino)
internal/desktop/bindings_ext*.go    puente para la app (DESKTOP_BRIDGE.md)
```

Todos los archivos cumplen §4 de `ARQUITECTURA.md` (≤ 50 líneas por función, ≤ 350 por archivo, ≤ 12 de complejidad).

## 10. Fases

> **Estado (2026-12-01):** hechas la 1 y la 4. La 2 y la 3 **no**: los adaptadores listan, leen y escriben skills, comandos, agentes y reglas, pero todavía no los MCP, los plugins ni los hooks como extensiones (§5.3 a §5.5 son diseño).

1. **Cimientos y archivos sin secretos.** `domain`, puertos, `extkit`, `present`, casos de uso, contratos. Adaptadores de las tres herramientas para **skills, commands, agents y reglas** (catálogo, lectura, instalación). CLI `ext list|diff|copy|export|import`. Corregir `--copy skills` para excluir `synced/` y `.trash/`.
2. **MCP.** `MergeJSONKey` y `AppendBlock` en `fsx`; `mcpjson`; TOML de Codex; secretos (`${VAR}`, `--with-secrets`, cifrado); conectores de claude.ai como informativos.
3. **Plugins y hooks.** Plugins por referencia + `NativeExtensionInstaller`; marketplaces; `claude→agy` delegado en `agy plugin import claude`; hooks Claude→Claude.
4. **App de escritorio.** Hecha en la v0.4.0: Gestión → Skills (con la matriz), Llevar, Traer y Servidor → Skills.

Cada fase termina con tests verdes, `make lint-strict` sin nuevos incumplimientos y revisión de arquitectura antes de pasar a la siguiente.

## 11. Decisiones tomadas (2026-11-18)

- Destino por defecto de una skill en Codex: `$CODEX_HOME/skills` (aislado por cuenta; sigue activo aunque esté marcado como obsoleto), con aviso y opción `--codex-agents-dir` para escribir en `~/.agents/skills` (documentado pero compartido).
- Las extensiones de la cuenta principal de agy son del equipo; las cuentas añadidas tienen las suyas (§2, corregido el 2026-12-01). `AGY_ACCOUNT` aparece en el binario pero no está documentado: queda fuera hasta verificarlo en un entorno aislado.
- Plugins: solo por referencia y con la CLI nativa; nunca copiar `cache/` salvo una futura opción explícita de copia offline en la misma plataforma.
- Skills synced y conectores de claude.ai: informativos, no copiables.

## 12. Ver, borrar y favoritas (v0.4.0)

- **`ext show TIPO:NOMBRE [--file RUTA]`** y, para un paquete, **`ext inspect ARCHIVO [REF|N.º] [--file RUTA]`**: datos, archivos, contenido (saneado y con los posibles secretos tapados) y qué ejecuta, **sin instalar nada**. La app lo enseña en Traer → De un archivo antes de instalar. `description` también va tapada en todas las salidas.
- **`ext rm`** solo acepta lo tuyo (skills, comandos y agentes de usuario): nunca lo de plugins, la nube, el producto o un proyecto (`ext_not_yours`). Lo que dice `removable` es justo lo que acepta. Un enlace se mueve como enlace.
- **Papelera** (`<config>/ext-trash`, 30 días, reglas de ARQUITECTURA.md §8): `ext trash list|restore|empty` (`trash_empty`, de peligro). Al restaurar se comprueba el hash; una **dañada** solo vuelve con `--damaged` (en la app, «Recuperar»), y no caduca. Las que no se pueden leer salen como `broken` y las borra `empty`, con su confirmación.
- **Favoritas** (`<config>/ext-favorites.json`): por tipo y nombre, en este equipo. `ext fav add|rm|ls`.
- Los valores por defecto no cambian: nada se pisa sin `--replace`, que deja respaldo.

## 13. En tu servidor (v0.4.0)

Skills, comandos, agentes y reglas, cifradas en tu espacio personal (SERVIDOR.md §19.4). Nunca a un grupo: serían código de otra persona. Los MCP y los plugins no van (los adaptadores aún no los leen).

| Orden | Qué hace |
|---|---|
| `ext push REF… \| --fav \| --kind \| --all` | sube lo que cambió; sin nada de eso, error de uso (nunca sube algo sin nombrar). Lo que se separó, o es más nuevo allí, se queda; `--replace` sube encima y la otra sigue como versión anterior (5) |
| `ext pull REF… \| --fav \| --all [--to HERR[:CUENTA]]` | lo baja, lo enseña y lo instala todo o nada. Lo que aquí es distinto **se conserva** sin `--replace`; con `--all` o `--fav`, lo más nuevo aquí no se toca nunca |
| `ext pull --list`, `ext remote ls` | lo que hay, con su estado: «Distinta aquí y en el servidor: no se toca salvo que la reemplaces» |
| `ext remote show REF[@N] [--file]` | leerla sin instalarla: se descifra en una carpeta temporal 0700 que se borra siempre |
| `ext remote rm REF@N…` | la borra de allí con todas sus versiones (`server_ext_rm`, de peligro; con `--accept`, cada una con su `@N`; si cambió, `ext_changed`) |

- La clave es herramienta + tipo + nombre, y se compara el contenido, no la fecha. `pull` instala solo la última versión; `@N` la exige, no elige otra.
- Lo que ejecuta código, un plugin y los secretos siguen las reglas de §6. Lo que se confía es el contenido descifrado, no lo que diga el índice.
- Con un copysse v0.3.1 en otro equipo: no ve ni toca las skills (espacio aparte).
