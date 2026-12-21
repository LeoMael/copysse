# Diseño v0.5.0: conectar fácil y workspaces con o sin frase

Estado: **aprobado** (2026-12-21); las preguntas de §8, respondidas el mismo día. Se programa en la rama `dev-0.5.0`, por bloques (§9). Sigue a [DISENO_v0.4.0.md](DISENO_v0.4.0.md) §8 («Usar en el servidor»), que sigue en la v0.5.0.

## 1. Lo que pidió el usuario (2026-12-21)

1. **Conectar al servidor es solo conectar**, como cualquier cliente ssh: usuario y contraseña, o usuario y llave. Sin frase ni código.
2. Con la llave, el selector se abre **donde están las llaves** (`~/.ssh`), sin tener que buscarlas.
3. **Varios servidores** en copysse: conectar, cambiar y desconectar fácil. Recordar el **último conectado**.
4. Ya dentro, **ver lo que hay**: sesiones, grupos, cuentas, workspaces…
5. **Workspaces propios**, y en cada uno decidir: **con frase** (cifrado) o **sin frase = sin cifrar**, «solo guardar y ya».
6. Los workspaces **se ven** al conectar, para entrar al mismo desde otro PC.
7. Subir y bajar «como si nada»: elegir workspace y listo, sin frase por cada cosa.
8. Todo puede ir **dentro de un workspace o fuera**. Fuera, cada cosa va **con su frase** o **libre** (sin cifrar).

## 2. Qué cambia respecto a hoy

| Qué | Hoy (v0.4.1) | v0.5.0 |
|---|---|---|
| Conectar | Usuario y llave; **frase del espacio obligatoria** (`ServerSetupForm.tsx`, paso 4) | Usuario y **contraseña o llave**. **Sin frase** |
| Elegir la llave | Ruta escrita a mano | Lista de las llaves de `~/.ssh` y «Elegir otra…» abierto en `~/.ssh` |
| Servidores en `~/.ssh/config` | No se usan | Se ofrecen para conectar con un clic |
| Varios servidores | Sí, con `--default` fijo | Selector arriba en Servidor; se abre en el **último usado** |
| Espacios | Fijos: `personal`, `personal-copysse-extensions` y uno por grupo, todos cifrados | **Workspaces** que creas tú, cada uno **con frase** o **sin cifrar** |
| Frase | Al conectar | Solo al abrir un workspace **con frase**, una vez por equipo |

## 3. Conectar

**Pantalla «Conectar un servidor»:**
- **Dónde:** `host` (y puerto). Si `~/.ssh/config` tiene alias (`ssh -G alias` para resolverlos), salen arriba como accesos directos: «vps · copysse@2.25.131.217».
- **Usuario.**
- **Cómo entrar:**
  - **Contraseña.** Al entrar bien, copysse ofrece **«No volver a pedir la contraseña»**: instala una llave tuya en el servidor (como `ssh-copy-id`; crea `~/.ssh/copysse_ed25519` si no hay ninguna). Recomendado.
  - **Llave.** Lista de las llaves privadas de `~/.ssh` (las que tienen su `.pub` o cabecera de llave privada; nunca se lee más que la cabecera) y «Elegir otra…» con el selector de archivos abierto en `~/.ssh`.
- **Nombre** para el servidor (por defecto, el alias o el host).
- Un botón: **«Conectar»**. Comprueba que entra y lleva al resumen (§5). No crea nada en el servidor.

**Contraseña, detalles técnicos:**
- Viaja a `ssh` con `SSH_ASKPASS` apuntando al propio copysse (orden oculta `askpass`) y `SSH_ASKPASS_REQUIRE=force`. La contraseña le llega por un canal privado (pipe heredado o socket en una carpeta 0700), **nunca** en argv ni en el entorno.
- En Linux y macOS, la conexión multiplexada (`ControlMaster`, ya existe en `remote/masters.go`) hace que se pida **una vez por sesión de la app**. En Windows no hay multiplexado: cada orden ssh la pediría otra vez, por eso allí se insiste en «No volver a pedir la contraseña». Comprobar `SSH_ASKPASS_REQUIRE` en OpenSSH de Windows.
- **No se guarda** (decidido): solo se ofrece instalar la llave.

## 4. Varios servidores

- **Selector** arriba en la pantalla Servidor: nombre, `usuario@host` y estado (conectado, sin conexión, pide contraseña).
- **Último usado:** al abrir la app (y en la CLI cuando no se da `--server`), se usa el último al que te conectaste. Sustituye a `--default` fijo (que se mantiene si lo marcas a mano).
- **Desconectar:** cierra la conexión (y su multiplexado) y lo deja en la lista. No borra nada aquí ni allí.
- **Olvidar:** lo quita de copysse. Pregunta si borrar también la llave de este equipo guardada para sus workspaces con frase.

## 5. Ya dentro: el resumen

Sin pedir frase, se ve:
- **Workspaces** (§6): nombre, con frase o sin cifrar, cuántas cosas y tamaño.
- **Grupos** a los que perteneces.
- **Sesiones abiertas** (traspasos, `claude`/`codex` de ese usuario) y **estado** (dedicado o no, puede hacerse root, copysse instalado), como en la v0.4.0.
- **Cuentas subidas**: cuántas y si caducaron.

Lo que está en un workspace con frase sale con un candado y **«Abrir con tu frase»**: se pide una vez por equipo y la llave queda guardada en este PC.

## 6. Workspaces

- **Crear:** nombre y **con frase / sin cifrar**. Se elige al crear y no cambia (pasar de uno a otro sería subir todo de nuevo a otro workspace).
- **Con frase:** como el espacio de hoy. El servidor solo ve nombres opacos, tamaños y horas. Desde otro PC: conectar, ver el workspace, escribir la frase una vez (o, más adelante, el código de emparejamiento).
- **Sin cifrar:** los paquetes quedan tal cual en el servidor. Desde otro PC: conectar y ya. Al crearlo, un aviso claro: quien entre a esa cuenta del servidor (o el proveedor del VPS) puede leer los chats, que llevan código, rutas, la memoria del proyecto y lo que pegaste.
- **Qué va dentro:** chats y skills, en cualquiera de los dos.
- **Cuentas (decidido): nunca sin cifrar**, ni dentro ni fuera de un workspace. En un workspace sin cifrar, o fuera, subir una cuenta pide su frase de entrega, como hoy; da acceso completo a tu Claude o Codex.
- **Subir y bajar:** elegir el workspace (por defecto, el último usado) y listo.
- **Lo que ya existe:** `personal` pasa a ser un workspace con frase más; `personal-copysse-extensions` deja de ser aparte: las skills, como todo, van en el workspace que elijas o fuera (§6.1). La migración se decide en la implementación. Los grupos siguen con frase.
- **En el servidor:** `spaces/<nombre>/space.json` lleva `"encrypted": true|false`. Sin cifrar: `objects/<sha256>.copysse` e índice en JSON plano, con el mismo candado, el mismo `HEAD` atómico y las mismas versiones. Los nombres de los workspaces ya se ven en el servidor hoy (son carpetas).

### 6.1 Fuera de un workspace

Cualquier cosa (chat, skill, cuenta) puede subirse **suelta**, sin workspace. Cada una elige al subirla:
- **Con su frase:** cifrada solo con esa frase (age scrypt, como los archivos `.copysse` de hoy). Tarda alrededor de un segundo al subir y al abrir; es el precio de una frase por cosa. Para bajarla en otro PC, esa frase.
- **Libre:** sin cifrar. Se baja en cualquier PC conectado, sin nada más. Las cuentas no pueden ir libres (§6).

**Qué se ve de las sueltas:** de las libres, todo (título, proyecto, herramienta). De las cifradas, solo el nombre que le pongas al subirla (opcional; si no, «Chat cifrado») con el tipo, la fecha y el tamaño: el título real y el proyecto van dentro del cifrado.

**En el servidor:** `loose/index.json` (lo visible de cada una, sin secretos) y `loose/objects/<sha256>.age` o `.copysse`, con el mismo candado y las mismas escrituras atómicas que un workspace.

## 7. CLI primero

| Orden | Qué hace |
|---|---|
| `server add NOMBRE usuario@host [--identity LLAVE \| --password-stdin]` | Conecta. Ya no crea ni pide espacio |
| `server keys [--json]` | Lista las llaves de `~/.ssh` |
| `server ssh-hosts [--json]` | Alias de `~/.ssh/config`, resueltos |
| `server install-key NOMBRE [--password-stdin]` | «No volver a pedir la contraseña» |
| `server use NOMBRE` | Lo marca como el último usado |
| `server disconnect [NOMBRE]` | Cierra la conexión, lo deja en la lista |
| `server forget NOMBRE` | Lo quita de copysse |
| `space ls [--server S] [--json]` | Workspaces del servidor, con candado o sin cifrar |
| `space new NOMBRE --encrypted \| --plain` | Crea uno (`--plain` es confirmación de peligro: `plain_space`) |
| `space open NOMBRE [--passphrase-stdin]` | Guarda en este PC la llave de uno con frase |
| `space rm NOMBRE` | Lo borra (confirmación de peligro) |
| `push` / `pull ... --space NOMBRE` | Subir y bajar en un workspace |
| `push ... --loose (--passphrase-stdin \| --plain) [--label NOMBRE]` | Subir suelto, con su frase o libre (`--plain` con cuenta: error) |
| `loose ls [--json]` / `pull ID [--passphrase-stdin]` / `loose rm ID` | Ver, bajar y borrar lo suelto |

Todas con `--json` y la app solo usa estas órdenes por el puente.

## 8. Decisiones del usuario (2026-12-21)

1. **Contraseña:** no se guarda; se ofrece instalar la llave.
2. **Desconectar y olvidar:** las dos opciones (§4).
3. **Cuentas:** nunca sin cifrar.
4. **Dónde va cada cosa:** todo puede ir en un workspace o fuera; fuera, con su frase o libre (§6.1).

## 9. Orden

| Bloque | Contenido |
|---|---|
| 0.5.0 A | Motor y CLI: conectar con contraseña (`askpass`), `install-key`, llaves y alias de `~/.ssh`, último usado, desconectar y olvidar |
| 0.5.0 B | Motor y CLI: workspaces con frase y sin cifrar (`hub.sh`, `space …`, `--space`), lo suelto (`--loose`, `loose …`), migración de `personal` |
| 0.5.0 C | App: pantalla Conectar, selector de servidores, resumen y workspaces |
| 0.5.0 D | «Usar en el servidor» ([DISENO_v0.4.0.md](DISENO_v0.4.0.md) §8), emparejamiento con código, fase 4 con SSHorus |
| 0.5.0 E | Revisión de seguridad (askpass, workspaces sin cifrar, lo suelto), CI en los tres sistemas, release e instalación |
