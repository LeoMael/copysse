# Extensiones: skills, agents, commands, reglas, MCP, plugins

Documento normativo, complemento de `ARQUITECTURA.md` (mismas reglas medibles de §4).
Fecha: 2026-11-18. Se basa en tres informes de campo (Claude Code, Codex 0.167.0 y agy 1.5.8) hechos sobre archivos reales y documentación oficial.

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
| `machine` | Lo comparten todas las cuentas del equipo | agy `~/.gemini/config/*` (todo); Codex `~/.agents/skills` |
| `project` | Vive en el repositorio, vale para cualquier cuenta que lo abra | `<proy>/.claude/skills`, `<proy>/.agents/skills`, `.mcp.json` |

Consecuencias:
- agy **no es por cuenta** en extensiones: sus skills, MCP y plugins son por equipo. La vista lo dice ("compartido por todas las cuentas") y no ofrece "pasar de cuenta a cuenta" dentro de agy, solo de/hacia otra herramienta o equipo: `Extensions.Transfer` devuelve un error si origen y destino son de la misma herramienta y todo lo elegido es de alcance `machine` (si hay mezcla, omite lo compartido con un aviso) y `Extensions.Matrix` lo mismo al comparar solo cuentas de una herramienta con extensiones solo de equipo. Los avisos de «compartido por todas las cuentas» (`WarnShared`, `WarnMachineScope`) solo salen para lo que de verdad se instala o reemplaza, no para lo que se omite, se conserva o no se admite.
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
    RunsCode    bool   // ejecuta código al usarse (hooks, MCP stdio, scripts)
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
- `RunsCode` (MCP stdio, hooks, scripts de skills, plugins): la vista previa muestra el comando y se pide `domain.ConfirmRunsCode` antes de instalar.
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
internal/app/ext_bundle.go           Export/Import con paquete (manifest.kind = extensions)
internal/infra/extkit/               utilidades de §8
internal/infra/mcpjson/              JSON de MCP común a Claude y agy (mcpServers)
internal/tools/claude/ext_*.go       catálogo, lectura, escritura (skills, commands, agents, rules; después MCP, plugins, hooks)
internal/tools/codex/ext_*.go        ídem; TOML de MCP en ext_mcp_toml*.go
internal/tools/agy/ext_*.go          ídem; ámbito machine
internal/present/ext*.go             tablas, matriz y plan de extensiones (único formateador)
internal/app/contracttest/ext.go     contrato común: catálogo, lectura/instalación round-trip, mutantes
cmd/copysse/ext*.go                  copysse ext list|diff|copy|export|import (fino)
internal/desktop/ext*.go             puente para la app (fase 4)
```

Todos los archivos cumplen §4 de `ARQUITECTURA.md` (≤ 50 líneas por función, ≤ 350 por archivo, ≤ 12 de complejidad).

## 10. Fases

1. **Cimientos y archivos sin secretos.** `domain`, puertos, `extkit`, `present`, casos de uso, contratos. Adaptadores de las tres herramientas para **skills, commands, agents y reglas** (catálogo, lectura, instalación). CLI `ext list|diff|copy|export|import`. Corregir `--copy skills` para excluir `synced/` y `.trash/`.
2. **MCP.** `MergeJSONKey` y `AppendBlock` en `fsx`; `mcpjson`; TOML de Codex; secretos (`${VAR}`, `--with-secrets`, cifrado); conectores de claude.ai como informativos.
3. **Plugins y hooks.** Plugins por referencia + `NativeExtensionInstaller`; marketplaces; `claude→agy` delegado en `agy plugin import claude`; hooks Claude→Claude.
4. **App de escritorio.** Pantalla de extensiones por cuenta con la matriz y "Pasar a…", sobre `internal/desktop`.

Cada fase termina con tests verdes, `make lint-strict` sin nuevos incumplimientos y revisión de arquitectura antes de pasar a la siguiente.

## 11. Decisiones tomadas (2026-11-18)

- Destino por defecto de una skill en Codex: `$CODEX_HOME/skills` (aislado por cuenta; sigue activo aunque esté marcado como obsoleto), con aviso y opción `--codex-agents-dir` para escribir en `~/.agents/skills` (documentado pero compartido).
- Las extensiones de agy son por equipo: no se modela "cuenta de agy" para ellas. `AGY_ACCOUNT` aparece en el binario pero no está documentado: queda fuera hasta verificarlo en un entorno aislado.
- Plugins: solo por referencia y con la CLI nativa; nunca copiar `cache/` salvo una futura opción explícita de copia offline en la misma plataforma.
- Skills synced y conectores de claude.ai: informativos, no copiables.
