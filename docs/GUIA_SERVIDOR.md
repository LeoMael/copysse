# Guía: copysse con tu propio servidor

El servidor es **opcional**: sin él, copysse sigue funcionando con archivos y con SSH directo. Es una máquina tuya a la que entras por SSH (un VPS, un NAS, el ordenador de casa). No hay nube de copysse ni cuentas de copysse.

Con él puedes:
1. **guardar conversaciones**, cifradas si quieres, y seguirlas en otro equipo o en el propio servidor;
2. **compartirlas con un grupo**, cada persona con su cuenta;
3. **pasar el trabajo**: el agente sigue en el servidor y después lo traes de vuelta;
4. **llevar la sesión de una cuenta** de un equipo a otro;
5. **guardar tus skills** y ponerlas en cualquier equipo o cuenta;
6. **ver lo que hay abierto allí** y cómo está el servidor.

En la app, casi todo está en el menú **Servidor** (pestañas Resumen, Workspaces, Sesiones, Conversaciones, Skills, Cuentas, Estado y Grupos); subir y bajar, también en **Llevar** y **Traer**.

En los ejemplos, `vps` es el nombre que le das al servidor, `ana@servidor` un usuario tuyo en él y `admin@servidor` quien lo administra. Todas las órdenes admiten `--json`. El diseño está en [SERVIDOR.md](SERVIDOR.md).

## 1. Qué necesita el servidor

| Para | Hace falta |
|---|---|
| Todo | Linux o macOS con SSH y tu llave o tu contraseña (copysse no la guarda). Una shell de la familia `sh` (sh, bash, zsh o fish; no csh). Para la contraseña, OpenSSH 8.4 o posterior en tu equipo |
| Guardar conversaciones | Las órdenes básicas (`sh`, `mkdir`, `mv`, `rm`, `cat`, `tar`, `df`, `date`, `ls`, `chmod`, `find`, `wc`) y 100 MiB libres. **No hace falta instalar copysse allí** |
| Crear el usuario dedicado o el de un grupo | Linux, OpenSSH 7.2 o posterior y, **una sola vez**, un administrador (root o alguien con sudo) |
| Pasar el trabajo | Además: `tmux` ≥ 2.0, `copysse` **0.3.1 o posterior** (se puede subir o actualizar con `--install-copysse`), la herramienta (`claude` o `codex`) instalada para ese usuario y 1 GiB libre. Con la foto de git (lo normal), git ≥ 2.20 allí y **≥ 2.40 en tu equipo** |

`copysse server check vps` lo revisa todo y dice qué falta, con qué usuario entra copysse y si el copysse de allí es más antiguo que el tuyo. copysse no instala tmux, ni la herramienta, ni lo que necesite tu proyecto (Node, Go…).

## 2. Conectar

### ¿Un usuario que ya tienes o uno dedicado?

| | Usuario que ya tienes (`server add`) | Usuario dedicado (`server setup`) |
|---|---|---|
| Administrador | no | sí, una vez |
| Qué cambia en el servidor | solo se crea la carpeta `~/.copysse-hub` | un usuario nuevo, `copysse`, sin contraseña y sin sudo |
| Para guardar conversaciones | bien: van cifradas y allí no se ejecuta nada | bien |
| Para pasar el trabajo | se puede, con un aviso: **el agente podrá leer todo lo de ese usuario** (llaves, otros proyectos…) | recomendado: no tiene nada más |

Si ese usuario puede hacerse root (sudo, docker…), copysse lo marca como **peligro**: un agente que corra allí podría usarlo.

### Con un usuario que ya tienes

```sh
copysse server add vps ana@servidor            # o un alias de ~/.ssh/config (copysse server ssh-hosts los enseña)
copysse server install-key vps                 # opcional: no volver a pedir la contraseña
```

- Entra con tu llave ssh o con contraseña. La contraseña **no se guarda**: sirve para esa conexión, que sigue abierta un rato (en la app, 30 minutos sin uso; en Windows no se puede, así que instala la llave).
- La primera vez te enseña la **huella** del servidor. Compárala con la que te da tu proveedor y acéptala; si un día cambia, copysse no entra.
- `install-key` añade una llave de este equipo a ese usuario, como `ssh-copy-id`.
- Conectar no crea nada en el servidor.

En la app: **Servidor → Conectar un servidor**.

Los servidores que conectas quedan en una lista y se usa **el último usado**. `server use NOMBRE` cambia de servidor (`--default` lo deja fijo), `server disconnect` cierra la conexión y `server forget` lo quita de este equipo sin tocar nada allí.

Si vas a pasar el trabajo y el servidor cierra los procesos al desconectarte (`KillUserProcesses` de systemd), quien lo administre tiene que dejarlos vivir con `loginctl enable-linger ana`. `server setup` ya lo hace con el usuario dedicado.

### Con un usuario dedicado

```sh
copysse server setup admin@servidor --name vps
```

Enseña la orden exacta que ejecutará como root y la confirmas (en un script, `--accept server_setup`). Crea `copysse`, le pone tu llave, comprueba que no pueda hacerse root y lo registra como `copysse@servidor`. El administrador no se vuelve a usar. Es repetible. En la app: **Servidor → Preparar mi servidor → Crear el usuario de copysse (necesita administrador)**.

### Workspaces

Un **workspace** es un sitio con nombre donde van tus conversaciones, skills y cuentas. Puedes tener varios; se usa el último que usaste o el que digas con `--space`.

```sh
copysse space new trabajo --encrypted          # con frase: el servidor solo guarda datos cifrados
copysse space new casa --encrypted --recovery-code --recovery-file ~/casa.txt   # la frase la genera copysse
copysse space new notas --plain                # sin cifrar: lo lee quien entre en esa cuenta o administre el servidor
copysse space ls
```

- **La frase no se guarda en ningún sitio** y hace falta en cada equipo nuevo. Al menos 12 caracteres, 8 distintos, y mezclar letras con números, símbolos o espacios. **Si la pierdes y ningún equipo lo tiene abierto, lo guardado no se puede abrir.** Con un código de recuperación es igual: guarda el archivo fuera de este equipo.
- Si ya usabas copysse, lo tuyo está en **«personal»**, con la frase de siempre.

En otro equipo, conecta con el mismo servidor y el mismo usuario y abre el workspace con su frase (`copysse space open trabajo`) o con un código:

```sh
copysse space pair trabajo                     # en el equipo que ya lo tiene abierto: un código, 10 minutos, vale una vez
copysse space open trabajo --code              # en el nuevo
```

`space rm` lo borra entero del servidor, para todos tus equipos. En la app, todo esto está en **Servidor → Workspaces**.

### Lo suelto

Para subir algo sin meterlo en un workspace, cada cosa con su propia frase (o sin cifrar, con `--plain`):

```sh
copysse push ID --loose --label "para el portátil"
copysse loose ls
copysse pull l-…                               # pide su frase
```

Del que lleva frase, en el servidor solo se ven qué es, el nombre que le pones, la fecha y el tamaño. Una cuenta suelta lleva siempre frase.

## 3. Conversaciones

Con Claude Code y Codex. Con Antigravity es experimental (solo se reanuda con la misma cuenta).

### Subir

```sh
copysse push                   # las de este proyecto que cambiaron
copysse push --all             # las de todos los proyectos
copysse push ID                # solo esa
copysse push --dry-run         # ver qué subiría
```

Si en el servidor también cambió (la seguiste en otro equipo), lo de aquí se guarda como **copia aparte**. Nunca se pisa nada. Se guardan las 5 últimas versiones de cada una.

### Bajar

```sh
copysse pull                   # las de este proyecto
copysse pull ID --cwd ~/web    # esa, en esa carpeta (reescribe las rutas)
copysse pull --account 2       # en otra cuenta de este equipo
```

Al terminar da la orden para continuarla.

### Ver qué hay

```sh
copysse server show                    # todo: lo que trabaja allí y lo guardado, en cada espacio
copysse server show --team EQUIPO      # solo un grupo
copysse server show --versions ID      # las versiones guardadas de una
copysse server chat show ID            # leerla sin instalarla (ID@N, otra versión)
copysse pull --list --all --remote     # solo lo que está de verdad en el servidor
copysse pull --list --all --local      # solo lo que falta subir
```

`server show` solo lee y tiene dos bloques, más las cuentas y las skills subidas:
- **Trabajando allí**: los traspasos de este equipo, también los que trajiste y se quedaron allí.
- **Guardado allí**: las conversaciones de cada workspace y de cada grupo, con fecha, autor, versión, tamaño y estado respecto a este equipo. Si un bloque no se puede leer, lo dice y enseña los demás.

En la app: lo que trabaja allí, en **Servidor → Sesiones**; lo guardado, en **Servidor → Conversaciones**, **Skills** y **Cuentas**, con Ver, Traer, Versiones y Borrar del servidor.

`pull --list` sin filtro mezcla lo que está en el servidor con lo que solo está aquí («Solo aquí»), y sin `--all` mira solo el proyecto actual. Es fácil buscar ahí algo que no se subió: usa `--remote`.

`ID` vale entero o, en `server show` y `server chat rm`, por su principio (8 letras o más) o como `HERRAMIENTA:ID`. Cada conversación dice cuántas versiones guarda («3 versiones»); el «n.º» de `--versions` solo las identifica y no empieza en 1.

### Borrar del servidor

En dos pasos: mirar y borrar **lo que se vio**.

```sh
copysse server chat rm ID --dry-run                                   # qué se borra, cuánto se libera y su referencia
copysse server chat rm HERRAMIENTA:ID@N --accept server_chat_rm       # borrarla, con esa referencia
```

(con `--team EQUIPO`, en un grupo)

- Borra del servidor la conversación **con todas sus versiones**. Es irreversible, y por eso `-y` no basta y `--accept` pide la referencia con su `@N`. Si entretanto otro equipo subió algo nuevo, no se borra nada.
- **Lo de tus equipos no se toca.** La de este equipo pasa a «Solo aquí».
- **Un `copysse push` sin ids la vuelve a subir** mientras siga en este equipo, y lo mismo hace cualquier otro equipo tuyo que la tenga. Si no la quieres allí, sube con ids o bórrala también en tus equipos.
- Avisa si no está en este equipo (puede ser la única copia), si el servidor tiene partes que aquí faltan o si no se pudo comparar.
- El título, el proyecto, el autor y los tamaños de lo borrado siguen en el servidor, cifrados, hasta 10 revisiones más.
- No borra una que tenga un traspaso de este equipo. En un grupo, solo borra lo que subiste tú **desde este equipo**; quien ya la bajó la conserva.

Para borrar **todo** el almacén: `copysse server rm vps --purge`.

## 4. Grupos

Cada grupo vive en su propio usuario del servidor (`copysse-EQUIPO`). Cada persona entra con su llave, que solo le deja usar el almacén de ese grupo: sin shell y sin reenvíos.

**Quien administra el servidor:**

```sh
copysse server setup admin@servidor --team acme                   # prepara el grupo y pone tu llave
copysse team init acme --accept team_share                        # lo crea: pide la frase del grupo
copysse server setup admin@servidor --team acme --member bea --member-key bea.pub   # añade a alguien
```

**Cada persona:**

```sh
copysse server key --dedicated                        # su llave PÚBLICA: se la pasa al administrador
copysse server add vps-acme copysse-acme@servidor --team acme --identity ~/.ssh/copysse_ed25519
copysse team join acme --accept team_share            # con la frase del grupo
```

`team_share` es tu consentimiento: **las personas del grupo leerán las conversaciones completas**, con las salidas de comandos y los archivos que leyó el agente.

```sh
copysse push ID --team acme        # enseña lo que verá el grupo y los posibles secretos (el tipo, nunca el valor)
copysse pull --list --team acme
copysse pull ID --team acme        # la de otra persona se sigue como rama tuya: la suya no cambia
```

- copysse **tapa lo que reconoce**: las instrucciones del agente, la memoria y los datos de tu cuenta que la herramienta añade a los registros, y las lecturas y ediciones de CLAUDE.md, AGENTS.md y MEMORY.md. Queda «[omitido al compartir]». Las líneas que no se pueden leer se quitan.
- **Viaja tal cual** lo que escribas o pegues, la salida de los comandos (también un `cat CLAUDE.md`) y de las búsquedas, lo que el agente cite, las órdenes de los hooks, las rutas (con tu usuario) y un `SKILL.md` que el agente lea.
- Los posibles secretos **no se tapan** (salvo en títulos y primeros mensajes): se cuentan y se avisa. Revísalos.
- Sin ids, lo que nunca compartiste necesita `--accept team_new`.
- Quitar a alguien: `copysse server setup admin@servidor --team acme --remove-member bea`. Deja de entrar, pero conserva lo que bajó y la frase.
- Salir tú: `copysse server rm vps-acme`.
- El autor de cada conversación es **declarado**, no una firma.

### Para alguien fuera del grupo

`copysse session export ID --share -o para-bea.copysse` crea un archivo con las mismas tapas y los mismos límites. Nunca lleva la memoria ni los checkpoints, ni el nombre de tu equipo en su cabecera (al abrirlo sale «otro equipo»). Léelo antes si lleva algo delicado. En la app: **Llevar → Conversaciones → Archivo → Es para otra persona**.

## 5. Pasar el trabajo

El agente sigue tu conversación en el servidor, en tmux, mientras tu equipo descansa.

### Llevarlo

1. Cierra la conversación aquí cuando termine su respuesta.
2. En la carpeta del proyecto:

```sh
copysse handoff vps --dry-run             # revisa y enseña todo, sin pasar nada
copysse handoff vps --install-copysse     # sube copysse allí si falta o es antiguo
```

Viaja el estado de ahora del proyecto (también lo que no tiene commit y los archivos sin seguimiento) y la conversación. No toca tu rama ni tu índice.

| Opción | Para |
|---|---|
| `--auth auto` / `none` / `token` | Con qué cuenta trabaja allí. `auto`: la sesión que haya allí; si no, tu **llave de acceso** si la tienes guardada; si no, ninguna, e inicias sesión tú allí |
| `--with-file RUTA` | Llevar un archivo que no viaja solo (`.env`, llaves, credenciales…). Peligro: `--accept with_file`. No vuelve |
| `--history` | Llevar también la historia de la rama (por defecto, solo el estado de ahora) |
| `--snapshot rsync` | El árbol entero, para carpetas sin git |
| `--replace` | Reemplazar un traspaso del mismo proyecto que siga allí. Peligro: `--accept replace` |

Confirmaciones, con `-y` o `--accept`:
- `handoff`, siempre (normal);
- **`handoff_shared_user`**, si el usuario del servidor no es dedicado o no se sabe (normal). Un script con `--accept handoff` y sin `-y` tiene que añadirla;
- `handoff_token`, si viaja tu llave (peligro: solo con `--accept`).

Para crear la llave de acceso de una cuenta de Claude Code: `copysse auth token setup --account 2`. «Copiar mi sesión» no viaja nunca en un traspaso.

### Una conversación que ya está guardada en el servidor

```sh
copysse server run ID --project .              # con su proyecto, que tienes en este equipo
copysse server run ID --no-project --auth login   # sin proyecto; inicias sesión tú allí
```

Tu equipo la baja, la abre y arranca allí el agente (el servidor no recibe la llave del workspace). Desde ese momento es un traspaso como los demás: se mira, se entra y se trae igual. Al traerla, la versión nueva se guarda también en su workspace; sin proyecto, lo que haya hecho queda en `~/copysse-work`. En la app: **Servidor → Conversaciones → Usar en el servidor**.

### Mirarlo

```sh
copysse handoff status       # si sigue en marcha, cuántos archivos cambió y la orden para verlo
```

Da la orden `ssh … tmux … attach` para entrar. Los de cualquier equipo tuyo, con `copysse server sessions` (§9). Para salir sin pararlo, `Ctrl-b` y `d`. No sigas la conversación aquí mientras tanto: si lo haces, lo de aquí quedará como rama.

### Traerlo de vuelta

```sh
copysse handoff back                # si el agente ya terminó
copysse handoff back --stop         # ciérralo si sigue abierto (solo Claude Code)
```

- Los cambios llegan **sin commit**, sin mover tu rama. Lo de aquí se guarda antes en `refs/copysse/antes-de-volver/ID/N`.
- Si los dos lados tocaron lo mismo, quedan **marcas de conflicto** (código de salida 4). Con rsync, la versión del servidor queda al lado como `archivo.servidor`.
- Lo que aquí está ignorado, los `.gitignore`, los enlaces y lo que suele llevar secretos **no se escribe**: se queda en la rama `copysse/vuelta-ID` (los secretos, en `refs/copysse/sensibles/ID`) o, con rsync, en una carpeta aparte. El resultado los nombra.
- Si la memoria del proyecto trae algo nuevo, lo pregunta aparte (peligro: `--accept memory`). Si dices que no, vuelve todo lo demás.
- Después, el servidor queda **limpio**: sin carpeta, sin conversación y sin llave. Con `--keep-remote` se queda, y el siguiente `handoff back` trae lo nuevo y limpia.

## 6. Llevar la sesión de una cuenta

```sh
copysse push --account --accept account_share     # deja la sesión de la cuenta principal
copysse pull --account --accept account_share     # en el otro equipo
```

Va cifrada dos veces: con tu workspace y con una **frase de entrega** que no se guarda. Sirve **una sola vez** y caduca a las 24 h (`--ttl`, de 1h a 168h). Con «Copiar mi sesión» hay que aceptar además `creds_shared`, porque al renovarse la sesión uno de los dos equipos puede quedarse fuera. La llave de acceso (`--mode token`) no tiene ese problema. Nunca va a un grupo.

```sh
copysse server account ls          # lo que dejaste y quién lo usó
copysse server account rm ID       # quitar una entrega (no toca ninguna cuenta)
```

### Sin la frase de entrega

La frase está **encendida por defecto**: déjala si puedes. Sin ella, quien entre en uno de tus equipos conectados (o robe la llave de tu workspace) y llegue al servidor puede usar la cuenta mientras no caduque, o dejar otra en su lugar.

```sh
copysse push --account --no-delivery-passphrase --accept account_share,no_delivery_passphrase
copysse pull --account --delivery dn-ID --no-delivery-passphrase --accept account_share,unverified_delivery
```

Al traerla hay que decir **cuál** (su id empieza por `dn-`; lo da `server account ls`) y aceptar `unverified_delivery`: nada prueba quién la dejó, así que comprueba que es la que subiste tú. copysse nunca elige una así por su cuenta. Con «Copiar mi sesión», añade `creds_shared` en las dos.

## 7. Skills

Skills, comandos, agentes y reglas. Van a un workspace o sueltas, nunca a un grupo.

```sh
copysse ext fav add skill:revisar                   # marcar favoritas (en este equipo)
copysse ext push skill:revisar --from claude        # subir una; --fav, las favoritas; --all, todas
copysse ext pull --list                             # qué hay y cómo está respecto a este equipo
copysse ext remote show skill:revisar               # leerla sin instalarla
copysse ext pull skill:revisar --to claude:2        # ponerla en una cuenta
copysse ext remote rm skill:revisar@N --accept server_ext_rm
```

- **No se pisa nada:** lo distinto se conserva; `--replace` lo cambia, con respaldo.
- **Lo que ejecuta código se enseña y se confirma** como peligro (`--accept runs_code`); `-y` no basta.
- Una carpeta que es también un **plugin** puede ejecutar código al abrir una sesión, sin usar la skill: no se instala sin `--allow-plugin` y `--accept ext_plugin`.
- Lo que lleva posibles secretos no se sube sin `--with-secrets` (peligro). El buscador reconoce patrones: no es una garantía.
- Los MCP y los plugins no van al servidor.

## 8. Seguridad

- **Lo guardado** (conversaciones, skills y cuentas) va cifrado antes de salir de tu equipo. El servidor solo ve nombres sin sentido, tamaños y horas. Un servidor malicioso no puede leerlo ni cambiarlo sin que se note, pero sí **esconderlo, no borrar** lo que le pides o dar una versión antigua a un equipo nuevo.
- **Mientras dura un traspaso**, el código, la conversación y la llave están **en claro** allí, y cualquier programa que ejecute el agente (pruebas, dependencias) puede leer la llave. Usa un servidor de confianza y un usuario dedicado, y tráelo de vuelta al terminar.
- **Compartir no es anonimizar:** se tapa lo que copysse reconoce, no lo que se dijo en el chat. Lo que compartiste con un grupo con una versión anterior a la 0.3.0 pudo llevar más de lo prometido (ediciones de CLAUDE.md o AGENTS.md, habilidades, identificadores de organización).
- **Actualiza copysse en todos los equipos**, y en los de todo el grupo. Dos compilaciones anteriores a la 0.3.0 pueden pisarse una versión entre sí.
- **En un grupo**, quien tiene la frase lo lee todo. Un miembro puede vaciar el índice del grupo; lo que ya bajaste sigue en tu equipo.
- **SSH**: se usa el del sistema, con su `known_hosts`, sin reenvíos aunque tu configuración los pida, y con un entorno limpio (nunca pasan tus variables con tokens o contraseñas).
- **`-y` no acepta lo peligroso**: hay que nombrarlo con `--accept`. Tampoco una tubería.
- **Cuenta sin frase de entrega:** más cómoda y menos segura (§6).
- **Actualiza el copysse del servidor** con `server check --install-copysse`: pasar el trabajo exige la 0.3.1 o posterior allí.

## 9. Lo que hay abierto en el servidor

```sh
copysse server sessions [--all]                 # traspasos de cualquier equipo, conversaciones abiertas y agentes sueltos
copysse server session attach h-…               # entrar en un traspaso (--print: solo la orden)
copysse server session stop ID                  # parar
copysse server session rm ID                    # a la papelera de allí (30 días)
```

- Se ve solo lo del usuario con el que entra copysse, también los `claude` y `codex` que no arrancó copysse.
- Parar un traspaso de este equipo es una confirmación normal. Uno de otro equipo, o un agente suelto, es peligro (`--accept server_stop`) y se nombra con la referencia que da `server sessions` (`HERRAMIENTA:PID@INICIO`): si ya no es el mismo, no se para nada. Se le pide que termine; nunca se mata.
- No se borra lo abierto ni lo traspasado, y ante la duda no se para ni se borra nada.

Hace falta un copysse de la v0.4.0 allí. Para instalarlo o ponerlo al día: `copysse server check vps --install-copysse` (en la app, **Servidor → Estado → Actualizar**).

## 10. Problemas frecuentes

| Qué pasa | Qué hacer |
|---|---|
| Código 5, `host_key_unknown` | El servidor es nuevo para este equipo: comprueba la huella y repite con `--host-key SHA256:…`. Si dice que **ha cambiado**, averigua por qué antes de tocar `known_hosts` |
| Código 5, `needs_password` | Se cerró la conexión y no hay llave: `copysse server use vps`, o `copysse server install-key vps` para no volver a escribirla |
| `space_downgrade` (código 8) | Un workspace que tenía frase sale ahora sin cifrar: alguien lo cambió en el servidor. No subas nada y mira quién más entra allí |
| «no hay ningún código pendiente en el servidor» | Duran 10 minutos y valen una vez: genera otro |
| Código 5, sin permiso | Tu llave no está autorizada para ese usuario, o hay que decir cuál: `server add … --identity LLAVE`. Con `--json` no se puede pedir la frase de la llave: cárgala antes con `ssh-add` (la app sí la pide) |
| «frase de paso incorrecta» al abrir un workspace | Hace falta la misma frase que en tu primer equipo, o un código (`copysse space pair` allí) |
| Subí algo y no lo encuentro | `copysse server show`. Si no está, `copysse pull --list --all --local` dice lo que falta subir |
| La borré del servidor y ha vuelto | Un `push` sin ids la volvió a subir desde un equipo que la tiene (§3) |
| `server chat rm` dice que está traspasada | Tráela antes: `copysse handoff back --id …`. Vale también para las que trajiste con `--keep-remote` |
| `server chat rm` dice «no es solo tuya» | En un grupo, bórrala desde el equipo que la subió |
| `server chat rm` pide «qué versión de cada conversación» | Con `--accept`, usa la referencia con `@N` que da `--dry-run` |
| «no se sabe si se borró» | Se perdió la respuesta o se canceló a medias: espera un momento y míralo con `copysse server show` |
| «la conversación cambió en el servidor mientras tanto» | Otro equipo la subió o la borró a la vez. No se hizo nada: vuelve a mirar y repite |
| Código 3 | Falta confirmar, o es una confirmación de peligro que `-y` no acepta. Con `--json`, `confirm` dice qué ids aceptar con `--accept` |
| Código 6 | Al servidor le falta algo: `copysse server check vps`. Si el copysse de allí es antiguo, `--install-copysse` |
| «le faltan correcciones» al pasar el trabajo | El copysse del servidor es anterior a la 0.3.1: `copysse handoff vps --install-copysse`. Si dice ser más nuevo y no lo es, además `--accept reinstall_copysse` |
| `pull --account` pide «cuál se instala» | Hay una entrega sin frase pendiente: míralas con `copysse server account ls` y di cuál con `--delivery` |
| `process_changed` | El proceso que querías parar ya no es el mismo. Vuelve a mirar con `server sessions` |
| «otra orden está usando la papelera» (código 7) | Espera a que acabe la otra y repite |
| Código 7 | Otra subida en marcha, un traspaso del mismo proyecto o el agente trabajando. Espera o usa `--stop` / `--replace` |
| Código 8 | Integridad: el índice o un objeto no es el que debía. No sigas y mira quién más toca ese servidor. En un grupo con el índice roto: `copysse team repair EQUIPO --accept team_repair` (cada persona vuelve a subir lo suyo) |
| PELIGRO: el usuario puede hacerse root | Usa uno dedicado (`server setup`) o quítale sudo y los grupos de administración |
| «adóptala…» al hacer `server setup` | Ese usuario ya existe y no lo creó copysse. Úsalo tal cual con `server add`, o mira `--adopt` en `copysse server help` |
| «la conversación está abierta» al pasar el trabajo o al traerlo | Ciérrala y repite |
| Un repositorio con git-crypt o similar no se puede pasar | Es a propósito: los secretos viajarían en claro |
| `copysse` o `claude` no se encuentran allí | Se buscan con la shell de login de ese usuario. Instálalos con él |
