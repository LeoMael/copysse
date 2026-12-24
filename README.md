# copysse

copysse lleva **conversaciones, inicios de sesión, cuentas y extensiones** de agentes de programación (Claude Code, Codex, Antigravity CLI y OpenCode) de un equipo a otro. Tiene una CLI (`copysse`) y una app de escritorio (`copysse-desktop`). Todo lo que hace la app está también en la CLI.

- **Sin nube propia.** Va por un archivo, por SSH directo o, si quieres, por **tu propio servidor SSH**.
- **Varias cuentas a la vez.** La cuenta 2 de Claude Code se abre con `claude2`, la de Codex con `codex2`…
- **Con red.** Antes de cambiar nada enseña lo que va a hacer, y guarda un respaldo de lo que pisa.

No es un producto oficial de ninguna de esas herramientas: usa sus archivos locales, y su formato puede cambiar entre versiones. OpenCode y Antigravity admiten menos cosas que Claude Code y Codex.

## Instalar

Los instalables, cuando hay una versión publicada, están en la sección **Releases** del repositorio. Todos traen la app y la CLI:

| Sistema | Formatos |
|---|---|
| Linux (x86_64) | `.rpm`, `.deb`, AppImage o `.tar.gz` portable (necesita WebKitGTK 4.1 y GTK 3) |
| Windows (x86_64) | instalador `.exe` o `.zip` portable |
| macOS (Intel y Apple Silicon) | `.dmg` o `.zip` |

**Nada está firmado**, y las versiones de **Windows y macOS no se han probado en equipos reales**: solo se compilan y se comprueban en CI. Windows dirá «editor desconocido». En macOS, la primera vez, clic derecho → Abrir. Comprueba los `SHA256SUMS`.

Desde el código (con la versión de Go que pide `go.mod`):

```sh
make build            # la CLI, en ./copysse
make dist             # la CLI para Linux, Windows y macOS, en dist/
make package          # la app: lo que se genera y lo que hace falta, en docs/EMPAQUETADO.md
```

Después, una vez por equipo: `copysse setup` (enseña lo que falta y lo hace con una sola confirmación) y `copysse doctor` (lo revisa).

## Primeros pasos

**Llevar una conversación a otro equipo**

```sh
copysse session export --latest -o charla.copysse     # aquí, en la carpeta del proyecto
copysse session import charla.copysse --cwd ~/web     # en el otro equipo
```

**Ver y limpiar tus conversaciones**

```sh
copysse session list --all --sort size                # todas, con su estado y lo que ocupan
copysse session show ID                               # leer el chat
copysse session prune --older-than 90d --all          # a la papelera las que no usas (30 días)
copysse session trash list
```

**Tus skills**

```sh
copysse ext list                                      # skills, comandos, agentes y reglas de una cuenta
copysse ext copy --from claude --to codex --name skill:revisar
copysse ext inspect skills.copysse                    # qué trae un archivo y qué ejecuta, sin instalar
```

Si el archivo es para otra persona, añade `--share`: tapa lo que reconoce de tus instrucciones, la memoria y los datos de tu cuenta, y cuenta los posibles secretos (no los tapa). Lo que escribiste, la salida de los comandos y las rutas viajan tal cual.

**Llevar tu cuenta** (cifrada con una frase de paso)

```sh
copysse auth export -o cuenta.copysse-auth            # aquí
copysse auth import cuenta.copysse-auth               # allí
```

**Tener otra cuenta en este equipo**

```sh
copysse account add                                   # crea la siguiente: claude2
copysse account login 2
copysse account ls --json
copysse account usage --live                          # lo que le queda a cada cuenta (5 h y semana)
```

**Usar tu servidor** (opcional)

```sh
copysse server add vps usuario@servidor               # con tu llave o con contraseña
copysse space new trabajo --encrypted                 # un sitio con nombre, cifrado con tu frase
copysse push                                          # sube los chats de este proyecto
copysse pull                                          # los baja en otro equipo
copysse server summary                                # lo que hay en el servidor, de un vistazo
copysse server run ID --project .                     # sigue allí un chat ya guardado
copysse server sessions                               # lo que hay abierto allí
copysse ext push --fav                                # tus skills favoritas, cifradas (ext pull en otro equipo)
copysse handoff vps --install-copysse                 # el agente sigue en el servidor…
copysse handoff back                                  # …y lo traes de vuelta
```

Todo está en la [guía del servidor](docs/GUIA_SERVIDOR.md). La ayuda completa sale con `copysse help`, `copysse session help`, `copysse device help`, `copysse account help`, `copysse server help`, `copysse space help`, `copysse loose help`, `copysse team help`, `copysse handoff help`, `copysse auth help` y `copysse ext help`.

## Documentación

| Documento | Para qué |
|---|---|
| [GUIA_SERVIDOR.md](docs/GUIA_SERVIDOR.md) | Usar tu servidor: chats, grupos, skills, cuentas y pasar el trabajo |
| [NOTAS_v0.4.0.md](docs/NOTAS_v0.4.0.md) | Qué cambia en la 0.4.0 (la anterior: [0.3.1](docs/NOTAS_v0.3.1.md)) |
| [diagrama-arquitectura.html](docs/diagrama-arquitectura.html) | Diagrama interactivo (ábrelo en el navegador) |
| [EXTENSIONES.md](docs/EXTENSIONES.md) | Ver, pasar, borrar y llevar al servidor skills, commands, agents y reglas |
| [API_v0.4.0.md](docs/API_v0.4.0.md) | API y JSON de lo nuevo |
| [ARQUITECTURA.md](docs/ARQUITECTURA.md), [SERVIDOR.md](docs/SERVIDOR.md), [UX_DESKTOP.md](docs/UX_DESKTOP.md), [DESKTOP_BRIDGE.md](docs/DESKTOP_BRIDGE.md) | Diseño (normativos) |
| [AUDITORIA_v0.4.0.md](docs/AUDITORIA_v0.4.0.md) | La revisión de seguridad de la 0.4.0 (la anterior: [0.3.0](docs/AUDITORIA_v0.3.0.md)) |
| [EMPAQUETADO.md](docs/EMPAQUETADO.md) | Cómo se generan los instalables |
| [HOJA_DE_RUTA.md](docs/HOJA_DE_RUTA.md) | Estado y lo que viene |

## Pruebas

```sh
make test             # rápidas
make test-full        # con -race y las del servidor en un contenedor (podman)
```

## Licencia

[MIT](LICENSE).
