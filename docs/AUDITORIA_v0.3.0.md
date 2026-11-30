# Revisión de seguridad: v0.3.0

Fecha: 2026-11-30. Es un resumen; el diseño resultante está en [SERVIDOR.md](SERVIDOR.md) §4.3 y §18.

**Qué se revisó:** lo añadido después de la fase 3 (`server show`, `server chat rm`, `pull --list --remote` y `--local`, `session export --share`, `account ls --json`, usuario que ya existe), sobre los cambios sin commit encima de `e3184de`.

**Cómo:** revisión independiente, sin tocar el repositorio ni un servidor real: lectura del código y pruebas de concepto con binarios de verdad, dos carpetas personales y un ssh falso, también contra un binario anterior. De los registros locales de Claude Code y Codex se miraron solo nombres de claves, tipos y recuentos, nunca valores.

**Resultado:** ningún hallazgo alto, 5 medios (H1-H5; H5, medio-bajo) y 8 bajos (B1-B8). Todos atendidos: B5 se documentó como límite y los demás están corregidos.

## Primera revisión

| Id | Hallazgo | Cómo quedó |
|---|---|---|
| H1 · media | Una conversación borrada y vuelta a subir numeraba desde 1. Un solo copysse anterior al campo `born` (lo quita al escribir el índice) bastaba para que otro equipo subiera encima o borrara sin aviso | **Corregido.** La línea nueva numera desde `head.Rev + 1` y la base guarda el objeto de su versión (`SyncBase.Object`, `HubChat.Continues`); `born` solo decide cuando no hay otra cosa. `TestMixedVersions`, `TestMixedRemoveWarns`, `TestLegacyState`, `TestContinues`. Queda: dos compilaciones anteriores, entre sí |
| H2 · media (grupos) | Un `born` enorme puesto por un miembro hacía que otro perdiera su base en cada lectura: una rama nueva en cada `pull` y cada `push` | **Corregido.** `born` negativo o mayor que la `rev` del índice se ignora; además, los números de versión tienen que crecer y no pasarse de la `rev` (con margen), y los tamaños no pueden ser negativos. `TestHostileBorn` |
| H3 · media | `--share` y los grupos no tapaban todo lo que decía la vista previa: ediciones y lecturas de CLAUDE.md, AGENTS.md y MEMORY.md, cuerpos de habilidades, identificadores de organización, instrucciones de Codex dentro de los turnos y las compactaciones, y las líneas ilegibles | **Corregido** en los dos adaptadores; las líneas ilegibles se quitan (`hidden.invalid`) y el texto ya no promete de más: dice «lo que reconoce» y qué viaja tal cual. `TestShareLeaks`, `TestShareKeepsConversation`, `TestShareSidecar`, `TestIsPersonalPath`, `TestFilterRecords`. Lo ya compartido no cambia |
| H4 · media | La prueba nueva del contenedor fallaba y cortaba las siguientes (grupo, traspaso y quitar el servidor) | **Corregido** (`a.dir()` en `content_test.go`). En el contenedor pasan 16 de 16 subpruebas |
| H5 · media-baja | `server chat rm --accept` no estaba atado a la vista previa: en dos órdenes, borraba también lo subido en medio | **Corregido.** Con `--accept`, cada id lleva su versión (`ID@REV`, `preview.stored[].ref`); si cambió, `chat_changed`. Sin `@REV`, código 2. `TestServerChatRemovePinned`, `TestServerChatRemoveConfirmBinds` |
| B1 · baja | Un secreto en el título se tapaba en el manifiesto, pero viajaba en los registros de título | **Corregido.** También en los registros de título de Claude Code y en el índice y los eventos de Codex; en un grupo, además en el índice del espacio. `TestShareTitles`, `TestTeamTitleHealed` |
| B2 · baja | El manifiesto llevaba el nombre del equipo y la carpeta personal | **Corregido.** Va sin ellos con `--share` y en los grupos (`Manifest.Anonymous`); al importar sale «otro equipo» y la carpeta personal se deduce por la forma de la ruta. La carpeta del proyecto sí viaja, y se dice |
| B3 · baja | El recuento de secretos posterior comparaba totales, no tipos | **Corregido** (`domain.SecretsGrew`). `TestSecretsGrew` |
| B4 · baja | Si se perdía la respuesta al borrar, decía «no se pudo conectar» y ya estaba borrado | **Corregido.** Se relee el índice y dice que se borró o que no se sabe (R1). `TestServerChatRemoveLost`. Si se borró pero no se pudo anotar aquí, `state_not_saved` |
| B5 · baja | El título, el proyecto, el autor y los tamaños de lo borrado siguen, cifrados, en los índices anteriores (10) | **Documentado** como límite (SERVIDOR.md §18.3) |
| B6 · baja | `account ls --json` y `session export --json` con una opción mala no daban JSON ni el código 2 | **Corregido**, también en las órdenes del servidor (`optionErr`). `TestHubBadOptionsJSON` |
| B7 · baja | Lo que no se pudo comparar contaba como «no está en este equipo» | **Corregido.** Aviso propio, `not_compared`, y `unknown` tras borrar; si falla una cuenta, no se da por mirada. `TestServerChatRemoveUnknown` |
| B8 · baja | Marcas de relleno en la documentación | **Corregido** |

**Lo que la revisión dio por bueno:** la confirmación de peligro (ni `-y` ni `--json` la saltan); borrar contra subir a la vez, 29 vueltas sin perder lo local ni dejar objetos sueltos; los rechazos por traspaso y por no ser tuya; el índice retrocedido o sin MAC; los caracteres de control en los títulos; que ni la memoria, ni los checkpoints, ni ninguna credencial salen; y la marca de usuario dedicado.

**Sin comprobar en esa revisión:** la app en marcha, un grupo con un miembro hostil de verdad por la puerta, Windows y macOS.

## Segunda revisión

Fecha: 2026-11-30. Sobre lo corregido en la primera, todavía sin commit.

**Cómo:** independiente, sin tocar el repositorio ni el VPS: lectura, pruebas de concepto con binarios de verdad (el nuevo, `e3184de` y uno anterior) y un ssh falso, y los filtros sobre los registros locales reales (251.613 líneas de Claude Code y 9.341 de Codex; solo rutas de claves y recuentos). `sshit` pasó 16 de 16.

**Resultado:** ningún bloqueante, ni hallazgos altos ni medios. H1-H5 y B1-B4, B6 y B7 se dieron por cerrados (B5 y B8, de documentación, no se revisaron). 6 bajos nuevos, R1-R6, todos atendidos:

| Id | Hallazgo | Cómo quedó |
|---|---|---|
| R1 · baja | Si se cortaba el ssh con el borrado ya entregado, decía «no se borró nada»: el servidor aún podía estar esperando el candado y borrarlo después | **Corregido.** Dice que no se sabe: al volver a mirar seguían allí, pero aún podría borrarse; «vuelve a mirar en un momento». `TestServerChatRemoveLost` |
| R2 · baja | En la app, cancelar con el borrado a medias decía solo «Cancelado.», aunque ya se hubiera borrado | **Corregido.** `ErrRemovalUnknown` no cuenta como cancelación (ni como tiempo agotado) en la app: muestra «no se sabe si se borró». La CLI sigue dando 130. `TestServerChatRemoveCanceled`, `TestStartChatRemoveUnknown` |
| R3 · baja | Al fallar una subida, decía que lo demás seguía en «Solo aquí»; parte sale en «Guardadas allí» | **Corregido.** «sigue en este equipo» (`HubChatsScreen.test.tsx`) |
| R4 · baja | Un mensaje del usuario entre dos recordatorios se tapaba entero | **Corregido** cuando cada recordatorio tiene exactamente un cierre. Ante la duda se sigue tapando de más: falla hacia lo privado. `TestShareReminders` |
| R5 · baja | No se tapaba el email tras una línea en blanco o en la misma línea, ni los parches de Codex con comillas en la ruta, con `Move to` o con un «*** End Patch» dentro del contenido | **Corregido**, también con los saltos escapados dos veces. `TestShareReminders`, `TestSharePatches` |
| R6 · baja | Un copysse antiguo importa los paquetes de `--share` y de un grupo, pero sin `--cwd` no traduce la carpeta personal | **Documentado** en [NOTAS_v0.3.1.md](NOTAS_v0.3.1.md): quien los reciba, con `--cwd` |

De paso, la app y la ayuda corta de la CLI ya no dicen que `--share` tapa «lo tuyo», sino lo que copysse reconoce, y la ficha de un paquete sin nombre de equipo dice «otro equipo».

**Anterior a estos cambios y sin corregir:** si se pierde la respuesta de un `push` que llegó a hacerse, la conversación sale como separada y la siguiente subida crea una rama de más (no se pierde nada; HOJA_DE_RUTA.md). Y `ID@REV` fija el número, no el objeto: solo un copysse de desarrollo que numere desde 1 podría repetirlo tras un borrado.

**Sin comprobar:** la ventana real de Wails, un miembro hostil de verdad por la puerta de un grupo, Windows y macOS, y reanudar de verdad con `claude` o `codex` una conversación tapada.
