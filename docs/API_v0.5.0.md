# API y JSON de la v0.5.0: conectar fácil y workspaces (especificación para programar)

Estado: **aprobado** (2026-12-24; las preguntas de §7, cerradas con lo recomendado), sobre el diseño aprobado [DISENO_v0.5.0.md](DISENO_v0.5.0.md). El diseño manda en el **qué** (sus decisiones de §8 son firmes). Este documento fija el **cómo**: formatos, firmas, JSON, reparto de archivos y orden de integración. Ante una duda que este documento no resuelva, se pregunta antes de inventar.

Reglas de siempre: [ARQUITECTURA.md](ARQUITECTURA.md) §4 (funciones ≤ 50 líneas, archivos ≤ 350, complejidad ≤ 12, `cmd` fino, `compose` única raíz), sobre `{"v":1,"ok":…,"cmd":…,"data":…}` y códigos de [SERVIDOR.md](SERVIDOR.md) §7, puente según [DESKTOP_BRIDGE.md](DESKTOP_BRIDGE.md). Lo marcado **(nuevo)** no existe hoy; todo lo demás está en el código de `dev-0.5.0` (`c21a90f`).

## 0. Decisiones de este documento

Las toma la especificación porque el diseño no las fija. Si alguna no convence, se cambia aquí antes de programar.

| # | Decisión | Motivo |
|---|---|---|
| D1 | La contraseña llega al `askpass` por un **socket Unix** en una carpeta 0700, con token de un solo proceso y comprobación del uid del otro extremo | ssh cierra los descriptores heredados (`closefrom`): un pipe heredado no llega al askpass |
| D2 | La contraseña se **ofrece** solo para la operación que conecta (`server add`, `server use`, `install-key`) y se borra al terminar; lo demás va por la conexión maestra | «No se guarda» (§8.1); con `ControlMaster` basta una vez |
| D3 | `ControlPersist`: 60 s en la CLI (como hoy) y **30 min en la app** | «Una vez por sesión de la app» sin dejar maestros para siempre si la app muere |
| D4 | Un alias de `~/.ssh/config` se guarda **como alias** (`Target` = alias); `ssh -G` solo sirve para enseñarlo | ssh ya aplica `HostName`, `User`, `Port`, `IdentityFile` y `ProxyJump` del alias; copiarlos los dejaría desfasados |
| D5 | El último usado va en un archivo aparte (`servers-last.json`); `servers.json` sigue en `format: 1` y solo gana `port` (opcional) | `serverrepo` lee con `DisallowUnknownFields`: un campo nuevo arriba rompería una v0.4.x en el mismo equipo |
| D6 | `server add --passphrase-stdin` **sigue** creando o abriendo `personal` (camino de compatibilidad, permanente) | SSHorus y los scripts lo usan (SERVIDOR.md §9); y deja a A compilar y pasar sin B (§4.3) |
| D7 | Las skills de `personal` **siguen** en `personal-copysse-extensions`; las de un workspace nuevo van en el índice del propio workspace | Cero movimientos de datos; un v0.3.1 nunca toca workspaces nuevos (§3.7) |
| D8 | Un workspace sin cifrar visto por primera vez en este equipo pide `plain_space` antes de subir nada; uno que este equipo vio cifrado y el servidor dice sin cifrar es `integrity` | Un servidor hostil no puede convertir un workspace con frase en uno en claro para que le subas los chats |
| D9 | Lo suelto usa el mismo mecanismo que un workspace (`HEAD` + `index/<rev>.json` + candado + CAS) en `loose/` | «Mismo candado y mismas escrituras atómicas» (§6.1); el `loose/index.json` del diseño es el índice al que apunta `HEAD` |
| D10 | Cuentas en un workspace sin cifrar o sueltas: entrega **solo con frase** (id `dp-…`), con caducidad y un solo uso como hoy | «Cuentas nunca sin cifrar» (§8.3) y las reglas de SERVIDOR.md §13.3 |
| D11 | `HubTarget` gana `Workspace` y `Loose`; `Space` sigue significando «grupo o personal» | Cambio aditivo: B no toca `resolveFor` ni el código de grupos, que son de A o no cambian |
| D12 | `server forget` deja elegir si se borran las llaves de este equipo; recomendado **conservarlas** | Borrarlas sin otro equipo ni la frase pierde el workspace para siempre |

## 1. Bloque A: conexión (motor y CLI)

### 1.1 Dominio

`internal/domain/hub.go` (solo A lo edita):

```go
type Server struct {
	// … campos de hoy sin cambios (Name, Target, HubDir, Bin, Default, Identity, Team)
	// Port, si no es 0, va a ssh con -p (también delante de un alias: gana al Port de ~/.ssh/config).
	Port int `json:"port,omitempty"` // (nuevo) 1–65535
}
```

`Validate` comprueba además `Port` (0 o 1–65535). Un `servers.json` sin `port` sigue leyéndose en v0.4.x; uno con `port` no (límite aceptado: bajar de versión con un puerto propio).

`internal/domain/ssh.go` **(nuevo)**:

```go
// SSHHost es un alias de ~/.ssh/config, resuelto con ssh -G si se pudo.
type SSHHost struct {
	Alias     string   // tal cual en «Host» (sin comodines ni «!»)
	User      string   // "" si no se resolvió
	HostName  string
	Port      int      // 0 si no se resolvió
	Identity  []string // IdentityFile, rutas absolutas
	ProxyJump string   // "" = directo
	Resolved  bool     // false: hay «Match exec» o ssh -G falló; los campos salen del bloque Host
}

// LocalKey es una llave privada de ~/.ssh (nunca se lee más que su cabecera y su .pub).
type LocalKey struct {
	Path        string // privada, absoluta
	Name        string // nombre del archivo
	Type        string // ssh-ed25519, ecdsa-sha2-nistp256… ("" sin .pub)
	Fingerprint string // SHA256:… de la .pub ("" sin .pub)
	Dedicated   bool   // es ~/.ssh/copysse_ed25519
}

// ConnState es el estado de la conexión de este equipo con un servidor.
type ConnState string

const (
	ConnConnected ConnState = "connected" // hay conexión maestra viva (ssh -O check)
	ConnClosed    ConnState = "closed"    // no la hay: la próxima orden conecta (con llave) o pide contraseña
	ConnUnknown   ConnState = "unknown"   // Windows (sin multiplexado) o no se pudo mirar
)

// Confirmaciones del bloque A.
const (
	ConfirmInstallKey = "install_key" // normal: añadir la llave a authorized_keys del servidor
)
```

### 1.2 Puertos (`internal/app/ports_ssh.go`, nuevo)

```go
// Tipos de lo que ssh pide por askpass y se puede ofrecer.
const (
	PromptPassword      = "password"
	PromptKeyPassphrase = "key_passphrase"
)

// SSHPasswords deja una contraseña (o la frase de una llave) lista para la
// próxima conexión con s: ssh la pide por askpass (infra/askpass) y nunca
// pasa por argv ni por el entorno. release la borra (con ceros) y cierra el
// canal; hay que llamarlo siempre (defer). Sin multiplexado (Windows) solo
// vale para las órdenes ssh que se lancen antes de release.
type SSHPasswords interface {
	Offer(s domain.Server, kind string, secret []byte) (release func(), err error) // ErrAskpassUnsupported
}

// SSHConnections mira y cierra la conexión maestra de un servidor (sin red).
type SSHConnections interface {
	State(ctx context.Context, s domain.Server) domain.ConnState
	Disconnect(ctx context.Context, s domain.Server) (wasConnected bool, err error) // ssh -O exit
}

// SSHConfigHosts lista los alias de ~/.ssh/config (y sus Include).
type SSHConfigHosts interface {
	Hosts(ctx context.Context) ([]domain.SSHHost, error)
}

// SSHKeyLister lista las llaves privadas de ~/.ssh (lo implementa remote.Keys).
type SSHKeyLister interface {
	ListKeys(ctx context.Context) ([]domain.LocalKey, error)
}

// KeyInstaller añade una llave pública a ~/.ssh/authorized_keys del usuario
// del servidor (install_key.sh, por ExecShared). restricted antepone
// «restrict,pty». added=false si ya estaba.
type KeyInstaller interface {
	InstallKey(ctx context.Context, s domain.Server, public string, restricted bool) (added bool, err error)
}

// ServerMemory recuerda el último servidor usado (infra/serverrepo,
// servers-last.json). La app la descubre en el ServerRepo con un type
// assertion: los fakes de hoy no cambian.
type ServerMemory interface {
	LastUsed(ctx context.Context) (string, error) // "" si no hay
	SetLastUsed(ctx context.Context, name string) error
}
```

`ServersDeps` gana `Passwords SSHPasswords`, `Conns SSHConnections`, `Hosts SSHConfigHosts`, `KeyList SSHKeyLister` y `KeyInstall KeyInstaller`, todos opcionales (sin ellos, la orden que los necesita da `ErrMisconfig`). `Passphrases` gana el tipo `PassSSH = "ssh_password"` (nuevo; no pasa la regla de fortaleza, nunca se guarda).

### 1.3 Contraseña por `SSH_ASKPASS`

**Paquete `internal/infra/askpass` (nuevo).** Dos mitades:

- `Broker` (en el proceso que lanza ssh). `remote.SSH` lo usa cuando hay una oferta para ese servidor.
- `Main(args []string, getenv func(string) string) (code int, ok bool)` (el hijo que lanza ssh). La llaman **los dos** `main`: `cmd/copysse/main.go` y `desktop/main.go`, lo primero de todo, antes de `launcher.Main`. Solo actúa si `COPYSSE_ASKPASS` está fijada; además existe la orden oculta `copysse askpass PROMPT` (para pruebas), que no sale en la ayuda.

**Canal (D1).**
1. `Offer` crea `<base>/ap-XXXXXX/` (0700; `<base>` = la carpeta de `controlDir()`, o `sys.StateDir()` si no hay) y escucha en `…/s` (socket Unix). Ruta de 100 caracteres como mucho, como `controlDir`. En Windows (AF_UNIX existe desde Windows 10 1803) la carpeta va en `%LOCALAPPDATA%\copysse\run\` con la ACL de solo este usuario (el `restrictDir` de `infra/secret`, que habrá que exportar).
2. Al ssh hijo se le añaden, con `sys.Cmd.Env` (no se heredan; `envAllow` no cambia): `SSH_ASKPASS=<os.Executable()>`, `SSH_ASKPASS_REQUIRE=force`, `COPYSSE_ASKPASS=<ruta del socket>` y `COPYSSE_ASKPASS_TOKEN=<32 bytes aleatorios en hex>`. **La contraseña nunca va en el entorno ni en argv.**
3. ssh ejecuta `copysse "<pregunta>"`. El hijo se conecta (5 s como mucho), manda una línea JSON `{"token":"…","prompt":"…"}` (pregunta ≤ 1 KiB) y lee `{"ok":true,"answer":"…"}` o `{"ok":false}`. Con `ok` escribe la respuesta y `\n` en stdout y sale con 0; si no, sale con 1 sin escribir nada.
4. El `Broker` exige: token igual (comparación en tiempo constante); el uid del otro extremo, el mismo (`SO_PEERCRED` en Linux, `getpeereid`/`LOCAL_PEERCRED` en macOS, con `golang.org/x/sys/unix`; en Windows, solo la ACL y el token); y como mucho **2 respuestas** por oferta (dos ssh a la vez pueden intentar ser maestro).
5. `release` cierra el socket, borra la carpeta y pone la contraseña a cero. La goroutine que acepta termina con él: nada queda vivo. `compose.SweepScratch` barre las `ap-*` de procesos muertos (regla nueva con el prefijo `ap-`).

**Qué se contesta.** El broker clasifica la pregunta y solo contesta lo ofrecido:

| Pregunta de ssh | Se contesta si |
|---|---|
| contraseña (`user@host's password:`, o la de teclado interactivo `(user@host) Password:`) | hay oferta `password` **y** la pregunta lleva el `usuario@host` del destino final (`ssh -G`). La de un salto intermedio (`ProxyJump`) se rechaza: nunca se le da la contraseña de otro |
| `Enter passphrase for key '…':` | hay oferta `key_passphrase` y la ruta es la `Identity` del servidor |
| huella nueva (`The authenticity of host … can't be established`) | la persona ya aceptó **esa** huella (`host_key`, P1): se contesta con la propia huella `SHA256:…`, que ssh compara; nunca «yes» |
| contraseña nueva o caducada, segundo factor, cualquier otra | nunca |

**Opciones de ssh con una oferta:** sin `BatchMode` (desactivaría askpass), `-o NumberOfPasswordPrompts=1` (una contraseña mala falla enseguida, no tres veces). Con una oferta `key_passphrase`, además `-o KbdInteractiveAuthentication=no -o PasswordAuthentication=no`: así cualquier pregunta es local y un servidor no puede imitar la de la frase de la llave.

**Huella nueva (P1).** Sin aceptarla, el broker no contesta, apunta la huella y la orden termina con `ErrHostKeyUnknown` (`app.HostKeyUnknown{Host, KeyType, Fingerprint}`). En la app y en la terminal con `--password-stdin` se pide la confirmación **de peligro** `host_key` con la huella y, si se acepta, se repite ofreciéndola. En la terminal sin `--password-stdin` pregunta el propio ssh, como siempre. Con `--json` nunca se pregunta: código 5 `host_key_unknown` con `data.host_key`, y se repite con `--host-key SHA256:…`. Una huella **cambiada** no se acepta nunca desde copysse.

**Errores:**
- ssh sale con 255, `Permission denied` y el broker **contestó**: `ErrWrongPassword`.
- `Permission denied (…password…)` o `(…keyboard-interactive…)` **sin oferta** (o el broker vio una pregunta de contraseña sin poder contestarla): `ErrNeedsPassword`. Lo mismo con `BatchMode` (CLI `--json` sin `--password-stdin`, app sin oferta).
- ssh anterior a OpenSSH 8.4 (`ssh -V`, mirado una vez por proceso): `Offer` da `ErrAskpassUnsupported` («actualiza OpenSSH o usa una llave»). En Windows, OpenSSH 8.1 de serie no vale; 9.x sí (comprobarlo en E).
- Ninguno de los tres envuelve `ErrConnect`: `remote` devuelve uno u otro, nunca los dos.

**Con `ControlMaster` (`remote/masters.go`).** Solo autentica el ssh que crea el maestro; los demás no preguntan. Con D2 y D3 la contraseña se pide al conectar y vale mientras el maestro viva (60 s sin uso en la CLI, 30 min en la app; `compose.Options` gana `SSHPersist time.Duration`). Al morir el maestro, la siguiente orden da `needs_password` y la app pone el servidor en «Pide contraseña». El maestro hereda las variables de askpass, pero ya no autentica: que el socket ya no exista no importa. `remote.Masters` pasa a guardar por `Target` y `Port` (dos puertos del mismo host son dos maestros). `Graph.Close` sigue parando los maestros de la app.

**Windows (sin multiplexado).** Cada orden ssh conecta de nuevo: solo `server add`, `server use` e `install-key` llevan la contraseña. Después de entrar con contraseña, la app marca «No volver a pedir la contraseña» por defecto y lo explica. Si no se instala la llave, las órdenes dan `needs_password` (P2).

### 1.4 Alias de `~/.ssh/config` (`server ssh-hosts`)

Hoy `remote` **no ignora** `~/.ssh/config`: el destino puede ser un alias, y ssh aplica `HostName`, `User`, `Port`, `IdentityFile` y `ProxyJump`/`ProxyCommand`. Lo que anula por la línea de órdenes son los reenvíos y `LocalCommand` (`hardening`). Eso no cambia.

`remote.SSHConfig` **(nuevo, `internal/infra/remote/sshconfig.go`)** implementa `app.SSHConfigHosts`:
1. Lee `~/.ssh/config` y sus `Include` (comodines, relativas a `~/.ssh`; 16 archivos y 1 MiB en total como mucho; sin seguir enlaces fuera del HOME). Toma los nombres de `Host` sin `*`, `?` ni `!` que cumplan `domain.ValidSSHTarget`. Como mucho 200.
2. Si ningún archivo tiene `Match … exec`, resuelve cada uno con `ssh -G -- ALIAS` (por `withAllowedEnv`, 5 s cada uno, 4 a la vez) y toma `user`, `hostname`, `port`, `identityfile` y `proxyjump`. `ssh -G` no conecta, pero ejecuta los `Match exec`: con uno, no se resuelve nada (`resolved: false`) y los campos salen del propio bloque `Host`.
3. Nunca lee llaves.

**Al conectar con un alias** (D4) se guarda `Server{Name: <alias normalizado a [a-z0-9-]>, Target: <alias>}`, sin `Port` ni `Identity` salvo que se elijan aparte. Si el alias cambia en `~/.ssh/config`, copysse sigue al alias; si desaparece, `server check` lo dice (`ssh: Could not resolve hostname`).

### 1.5 Último usado, `--default` y `servers.json`

- `servers.json` no cambia de formato (D5). `<config>/servers-last.json` **(nuevo)**: `{"format":1,"name":"vps","at":"2026-12-21T10:00:00Z"}`, 0600, `secret.WriteFileAtomic`. Si nombra un servidor que ya no existe, se ignora.
- **Cuál se usa sin `--server`** (`pickServer` en `servers_resolve.go`): 1) el marcado `default` (fijado a mano); 2) el último usado; 3) el único; 4) si no, error de uso, como hoy. Para grupos (`resolveFor` con equipo) no cambia nada: el último usado solo cuenta entre los personales.
- `server add` ya **no** marca `default` solo (hoy lo hace con el primero). Marca el último usado.
- Lo que ya traiga `default: true` de la v0.4.x se respeta como fijado (P3).
- Lo marcan como último usado: `server add`, `server use` y cualquier orden del almacén que termine bien con un servidor nombrado. La app siempre nombra el servidor y abre en el último usado (`server ls` → `last_used`).

### 1.6 Órdenes y JSON

Todas con `--json` (un objeto, nunca pregunta). `--password-stdin` lee la contraseña de la primera línea de la entrada estándar (`secret.Passphrases`, tipo `PassSSH`).

**`copysse server add NOMBRE DESTINO [--port N] [--identity LLAVE | --password-stdin] [--default] [--hub-dir RUTA] [--bin RUTA] [--team EQUIPO] [--passphrase-stdin] [--json]`**. `DESTINO` es `usuario@host` o un alias. Comprueba que entra con una sonda (`hub probe`, una llamada, que deja el maestro abierto) y registra. **No crea nada en el servidor.** Con `--passphrase-stdin` (D6, compatibilidad), además crea o abre `personal` como en la v0.4.x (`space`, `created`). `--password-stdin` y `--passphrase-stdin` no van juntos (código 2).
```json
{"v":1,"ok":true,"cmd":"server add","data":{"name":"vps","target":"copysse@2.25.131.217","port":0,"identity":"/home/leo/.ssh/id_ed25519","default":false,"last_used":true,"auth":"key","connection":"connected","space":"","created":false}}
```
`auth`: `key` (con `--identity`), `password` (con `--password-stdin`) o `ssh` (lo que decida ssh: agente, alias, llaves por defecto). `space` y `created` siguen para SSHorus; van vacíos sin `--passphrase-stdin`.

**`copysse server keys [--json]`**
```json
{"v":1,"ok":true,"cmd":"server keys","data":{"dir":"/home/leo/.ssh","keys":[{"path":"/home/leo/.ssh/id_ed25519","name":"id_ed25519","type":"ssh-ed25519","fingerprint":"SHA256:3vP…","dedicated":false}]}}
```
Cuentan los archivos regulares de `~/.ssh` (sin bajar a subcarpetas, sin seguir enlaces) que tienen su `.pub` válida o empiezan por una cabecera de llave privada (`-----BEGIN OPENSSH PRIVATE KEY-----`, `RSA`, `EC`, `DSA`, `PRIVATE KEY`). De cada uno se leen **64 bytes** como mucho; de la `.pub`, su primera línea (el comentario no sale: puede llevar el correo).

**`copysse server ssh-hosts [--json]`**
```json
{"v":1,"ok":true,"cmd":"server ssh-hosts","data":{"hosts":[{"alias":"vps","user":"copysse","host":"2.25.131.217","port":22,"identity":["/home/leo/.ssh/copysse_ed25519"],"proxy_jump":"","resolved":true,"registered":"vps"}]}}
```
`registered`: el servidor de copysse cuyo `Target` es ese alias ("" si ninguno).

**`copysse server install-key NOMBRE [--key RUTA] [--password-stdin] [-y] [--accept install_key,create_key] [--json]`**. «No volver a pedir la contraseña», como `ssh-copy-id`:
1. Elige la llave: `--key` o `remote.Keys.FindKey` (la dedicada primero). Sin ninguna, crea `~/.ssh/copysse_ed25519` (confirmación normal `create_key`, la de hoy).
2. Confirmación normal `install_key`, que dice qué línea se añade y dónde.
3. Conecta (con la contraseña ofrecida o el maestro vivo) y ejecuta `install_key.sh` **(nuevo, `internal/infra/hub/`)**: `umask 077`; `~/.ssh` 0700 si la crea (si existe, no cambia sus permisos ni los del HOME, al revés que `setup_user.sh`); no sigue enlaces (código 25); candado `~/.copysse-setup.lock` como `setup_user.sh`; añade la línea si su blob no está (no quita ni cambia líneas ajenas); imprime `key_added=0|1`.
4. Línea: `restrict,pty <llave> copysse` si es la dedicada (copysse nunca necesita reenvíos); la llave tal cual, sin opciones, si es una tuya de siempre (no se le quitan los reenvíos a tu ssh normal).
5. Comprueba que entra **solo con la llave** (`-o PasswordAuthentication=no -o KbdInteractiveAuthentication=no`, sin maestro) y guarda `Identity` en el servidor.
```json
{"v":1,"ok":true,"cmd":"server install-key","data":{"server":"vps","key":"/home/leo/.ssh/copysse_ed25519","key_created":true,"key_added":true,"restricted":true,"verified":true}}
```

**`copysse server use NOMBRE [--password-stdin] [--no-connect] [--default | --no-default] [--json]`**. Lo marca como último usado y, salvo `--no-connect`, conecta (una sonda) para dejar el maestro abierto. `--default` lo fija; `--no-default` quita la marca a todos.
```json
{"v":1,"ok":true,"cmd":"server use","data":{"name":"vps","last_used":true,"default":false,"connection":"connected"}}
```
Aviso `default_pinned` si otro servidor sigue fijado (la CLI seguirá usándolo sin `--server`).

**`copysse server disconnect [NOMBRE] [--json]`** (sin nombre, el último usado). `ssh -O exit` sobre su `ControlPath` (cierra también el maestro de otro copysse del mismo usuario). No borra nada ni conecta.
```json
{"v":1,"ok":true,"cmd":"server disconnect","data":{"name":"vps","was_connected":true}}
```

**`copysse server forget NOMBRE [--keys keep|remove] [-y] [--json]`**. Desconecta, lo quita de `servers.json` y, según la elección `forget_keys` (`app.Chooser`; recomendada `keep`, D12; con `-y` o `--json` sin `--keys` se toma la recomendada y sale en `chosen`), borra o conserva las llaves y el estado de sus workspaces (`SpaceKeys.RemoveServer`). Confirmación normal `apply`. Nunca toca el servidor.
```json
{"v":1,"ok":true,"cmd":"server forget","data":{"name":"vps","disconnected":true,"keys":"kept","local_keys":2},"chosen":[{"choice":"forget_keys","option":"keep"}]}
```
**`server rm` no cambia** (scripts y SSHorus): borra siempre las llaves y, con `--purge`, el almacén. La app usa `forget`.

**`copysse server ls`** gana campos (los de hoy siguen):
```json
{"v":1,"ok":true,"cmd":"server ls","data":{"servers":[{"name":"vps","target":"vps","port":0,"default":false,"last_used":true,"connection":"connected","hub_dir":"~/.copysse-hub","identity":"","spaces":["personal"],"resolved":{"user":"copysse","host":"2.25.131.217","port":22}}]}}
```
`connection` sale de `ssh -O check` (local, sin red). `resolved` (con `ssh -G`, sin `Match exec`; si no, no va) sirve a SSHorus para casar el servidor con su perfil.

**`server setup`** ya no crea el espacio personal: `space_created` sale siempre `false` y una segunda línea de `--passphrase-stdin` (la frase del espacio) se ignora. Registra con `Add` sin `OpenPersonal`.

### 1.7 Errores, avisos y confirmaciones (A)

| Id | Tipo | Código |
|---|---|---|
| `needs_password` | error: hace falta contraseña (o la frase de la llave) y no se dio | 5 |
| `wrong_password` | error: se dio y ssh no entró | 5 |
| `askpass_unsupported` | error: el ssh de este equipo no admite `SSH_ASKPASS_REQUIRE` | 1 |
| `host_key_unknown` | error: huella nueva sin aceptar (`data.host_key`: `host`, `type`, `fingerprint`) | 5 |
| `host_key` | confirmación **de peligro** (app y terminal): aceptar la huella nueva | 3 |
| `install_key` | confirmación normal | 3 |
| `forget_keys` | elección (`chosen`) | — |
| `default_pinned` | aviso | 0 |

En `app/errors_ssh.go` **(nuevo)**: `ErrNeedsPassword`, `ErrWrongPassword` y `ErrAskpassUnsupported`.

### 1.8 Casos de uso (A)

En `app.Servers` (`servers.go` cambia `Add`; lo demás, en archivos nuevos `servers_connect.go`, `servers_install_key.go` y `servers_forget.go`):

```go
type ServerAddRequest struct {
	Server       domain.Server
	Password     bool // pedir PassSSH y ofrecerla (--password-stdin, la app)
	OpenPersonal bool // compatibilidad: crear o abrir «personal» (D6)
}
type ServerAddResult struct {
	Server   domain.Server
	Auth     string // key | password | ssh
	Conn     domain.ConnState
	LastUsed bool
	Space    string // solo con OpenPersonal
	Created  bool
}
func (s *Servers) Add(ctx context.Context, req ServerAddRequest) (*ServerAddResult, error)

type ServerUseRequest struct{ Name string; Password, NoConnect bool; Pin *bool }
type ServerUseResult struct{ Server domain.Server; Conn domain.ConnState; Pinned string /* otro fijado, si lo hay */ }
func (s *Servers) Use(ctx context.Context, req ServerUseRequest) (*ServerUseResult, error)
func (s *Servers) Disconnect(ctx context.Context, name string) (*ServerDisconnectResult, error) // {Name string; WasConnected bool}

type ServerForgetRequest struct{ Name, Keys string /* "" = elección */ }
type ServerForgetResult struct{ Name, Keys string; Disconnected bool; LocalKeys int }
func (s *Servers) Forget(ctx context.Context, req ServerForgetRequest, c Confirmer) (*ServerForgetResult, error)

type ServerInstallKeyRequest struct{ Name, KeyPath string; Password bool }
type ServerInstallKeyResult struct{ Server domain.Server; Key SSHKey; KeyCreated, KeyAdded, Restricted, Verified bool }
func (s *Servers) InstallKey(ctx context.Context, req ServerInstallKeyRequest, c Confirmer) (*ServerInstallKeyResult, error)

func (s *Servers) LocalKeys(ctx context.Context) ([]domain.LocalKey, error)
type SSHHostLine struct{ Host domain.SSHHost; Registered string }
func (s *Servers) SSHHosts(ctx context.Context) ([]SSHHostLine, error)
```
`ServerEntry` gana `LastUsed bool`, `Conn domain.ConnState` y `Resolved *domain.SSHHost`.

## 2. Bloque B: workspaces y lo suelto (motor y CLI)

### 2.1 En el servidor

```
~/.copysse-hub/
  hub.json                                {"format":1,…} (no cambia)
  spaces/personal/                        igual que hoy: space.json kind "personal", sin "encrypted" (= cifrado)
  spaces/personal-copysse-extensions/     igual que hoy: las skills de «personal» (D7); no sale como workspace
  spaces/<w>/   con frase                 space.json {"format":1,"kind":"workspace","name":"w","encrypted":true,"recipient":"age1…","created_at":…}
                                          key.age, HEAD, index/<rev>.age, objects/<sha256>.age, credenciales/, tmp/, lock/ (como personal)
  spaces/<w>/   sin cifrar                space.json {"format":1,"kind":"workspace","name":"w","encrypted":false,"created_at":…}  (sin recipient ni key.age)
                                          HEAD "<rev> <sha256 de index/<rev>.json>", index/<rev>.json (JSON plano),
                                          objects/<sha256>.copysse (el .copysse tal cual; el nombre es su sha256), credenciales/ (solo dp-), tmp/, lock/
  spaces/.rm.<unix>.<pid>/                un workspace a medio borrar (wsrm); clean lo barre a la hora
  loose/                                  lo suelto (D9): HEAD, index/<rev>.json, objects/<sha256>.age | <sha256>.copysse,
                                          credenciales/<caducidad>-<sha256>.age (cuentas sueltas), tmp/, lock/
```

- El índice plano es el mismo `domain.HubIndex` (sin el sobre `sealedIndex` ni MAC): `chats`, `exts`, `members`, `accounts` (solo entregas `dp-`).
- Un workspace con frase nuevo **lleva sus skills en su propio índice** (`exts`). Ningún copysse anterior lo abre nunca, así que no hay riesgo de que pierda el campo.
- Nombres: `[a-z0-9-]{1,32}` (`domain.ValidSpaceName`), salvo los reservados `personal-copysse-extensions` y cualquiera que empiece por `copysse-` (`domain.ValidWorkspaceName`, nuevo). `loose` no choca: vive fuera de `spaces/`.

### 2.2 `hub.sh`: qué cambia y compatibilidad

**Se sube en cada orden** (comprobado en `storeArgv`, `internal/infra/hub/client.go`: `sh -c <script> hub ORDEN CARPETA…`). Para el usuario personal no puede haber un `hub.sh` viejo en el servidor. La excepción son **los grupos**: su `hub.sh` se instala con la puerta (`gate.sh`) en `server setup --team` y se queda. Los grupos no cambian en la v0.5.0, así que un cliente v0.5.0 solo les manda las órdenes de hoy.

| Orden | Cambio |
|---|---|
| `wsls` (nueva) | Una línea por espacio: `ws NOMBRE KIND ENC CREADO REV OBJETOS KIB CREDS` (`ENC` 1/0 de `space.json` con `case`, sin `sed`; `REV` de `HEAD` o 0; `CREDS` = entregas sin caducar por su nombre). Y una de lo suelto: `loose REV OBJETOS KIB CREDS` (o nada). Incluye `personal-copysse-extensions`; Go la suma a `personal` |
| `wsnew NOMBRE ENC DESTINATARIO CREADO` (nueva) | Como `init`, con `kind` `workspace`: `ENC=1` exige `age1…` y `key.age` por stdin; `ENC=0` exige `-` y nada por stdin. Crea `spaces/` y `hub.json` si faltan. 12 si existe; 10 si el nombre es reservado |
| `wsrm NOMBRE` (nueva) | Con el candado del espacio (15 s), `mv` a `spaces/.rm.<unix>.<pid>` y `rm -rf`. 11 si no existe; 10 con `personal-copysse-extensions` (se borra solo junto con `personal`: el cliente manda las dos) |
| `head`, `fetch`, `objects`, `commit` | Según el espacio: con frase, `.age` (como hoy); sin cifrar, índice `.json` y objetos `.copysse`; `@loose`, índice `.json` y objetos de los dos tipos. `fetch` acepta el sha solo (= `.age`, como hoy) o el nombre con extensión. `commit` acepta `index.age` o `index.json` (el que toque) y en `drop` `objects/<sha>.copysse` donde vale |
| `take`, `untake` | Aceptan `@loose` |
| `space()` | Acepta el literal `@loose` → `$dir/loose` (con `mkdir` del árbol en el primer `commit`). Bajo la puerta (`COPYSSE_GATE`), `@loose` y los espacios sin cifrar dan 10 (la puerta ya rechaza la `@` por su lista de caracteres) |
| `clean` | Además, `loose/credenciales` y `loose/tmp` caducados, y `spaces/.rm.*` de más de 1 h |
| `init`, `spaces`, `key`, `probe`, `fixperms`, `purge` | Sin cambios. `purge` sigue borrando todo, también lo suelto y los workspaces |

**Compatibilidad:**
- **v0.4.x en otro equipo**: solo usa `personal`, `personal-copysse-extensions` y sus grupos, que no cambian de formato. No lista ni abre workspaces nuevos (`Spaces` solo se usa para saber si existe uno). Su `hub.sh` (el que manda él) barre `spaces/*/credenciales` por el nombre, que tiene la misma forma en todos. Su `server rm --purge` borra también lo nuevo sin nombrarlo (límite aceptado).
- **v0.3.1**: igual que con la v0.4.x. Por D7 nunca ve skills en `personal`.
- **v0.5.0 contra un servidor de grupo con `hub.sh` viejo**: no le manda `wsls`, `wsnew`, `wsrm` ni `@loose`; no hace falta.

### 2.3 Dominio y puertos (B)

`internal/domain/workspace.go` **(nuevo)**:
```go
const (
	SpaceWorkspace = "workspace" // kind de space.json
	LooseSpace     = "@loose"    // el «espacio» de lo suelto en hub.sh y en HubTarget
)
func ValidWorkspaceName(s string) error

type WorkspaceInfo struct {
	Name, Kind string
	Encrypted  bool
	CreatedAt  time.Time
	Rev        int
	Objects    int
	Size       int64 // bytes (de KiB)
	Creds      int   // entregas sin caducar
}
type LooseInfo struct{ Rev, Objects, Creds int; Size int64 }

// WorkspaceMemo es lo que este equipo recuerda de los workspaces de un servidor
// (<config>/hub/<servidor>/workspaces.json, 0600).
type WorkspaceMemo struct {
	Format int                      `json:"format"`
	Last   string                   `json:"last,omitempty"` // último usado (o "@loose")
	Known  map[string]WorkspaceSeen `json:"known"`
}
type WorkspaceSeen struct {
	Encrypted bool      `json:"encrypted"`
	PlainOK   bool      `json:"plain_ok,omitempty"` // este equipo aceptó plain_space para él
	FirstSeen time.Time `json:"first_seen"`
}

const (
	ConfirmPlainSpace = "plain_space" // peligro: crear uno sin cifrar, o subir por primera vez desde este equipo a uno sin cifrar
	ConfirmSpaceRm    = "space_rm"    // peligro: borrar un workspace entero, para todos tus equipos
	ConfirmLoosePlain = "loose_plain" // peligro: subir algo suelto sin cifrar
	ConfirmLooseRm    = "loose_rm"    // peligro: borrar algo suelto del servidor
	WarnPlainUnverified = "plain_unverified" // aviso al bajar de un sitio sin cifrar: nada prueba quién lo dejó
)
```

`internal/domain/loose.go` **(nuevo)**:
```go
type LooseIndex struct {
	Format int                   `json:"format"`
	Rev    int                   `json:"rev"`
	Space  string                `json:"space"` // "@loose"
	Items  map[string]*LooseItem `json:"items"`
}
type LooseItem struct {
	ID        string     `json:"id"`   // "l-" + 12 hex
	Kind      string     `json:"kind"` // chat | skill | account
	Mode      string     `json:"mode"` // passphrase | plain
	Label     string     `json:"label"` // el nombre que se le puso ("" = «Chat cifrado»…)
	Object    string     `json:"object"` // <sha256>.age | <sha256>.copysse | <caducidad>-<sha256>.age
	Size      int64      `json:"size"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"` // cuentas
	// Solo con mode plain (con frase, todo esto va dentro del cifrado):
	Tool    ToolID      `json:"tool,omitempty"`
	Title   string      `json:"title,omitempty"`
	Project *HubProject `json:"project,omitempty"`
	By      string      `json:"by,omitempty"` // nombre@equipo
	ChatID  string      `json:"chat_id,omitempty"`
	ExtKey  string      `json:"ext,omitempty"` // TIPO:NOMBRE de la skill
}
```

`internal/domain/hub_delivery.go` (solo B lo edita): tercer prefijo `dp-` («solo frase»: sin llave de espacio, para los workspaces sin cifrar y lo suelto), `NewPassOnlyDeliveryID(rnd string) string` y `(*HubDelivery).PassOnly() bool`. Una `dp-` abierta como `d-` o `dn-`, o al revés, es `integrity`, como hoy entre `d-` y `dn-`.

`internal/app/ports_workspace.go` **(nuevo)**:
```go
// WorkspaceAdmin lista, crea y borra workspaces (infra/hub: wsls, wsnew, wsrm).
type WorkspaceAdmin interface {
	Workspaces(ctx context.Context, s domain.Server) ([]domain.WorkspaceInfo, *domain.LooseInfo, error)
	NewWorkspace(ctx context.Context, s domain.Server, w domain.WorkspaceInfo, recipient string, wrappedKey []byte) error // ErrHubExists
	RemoveWorkspace(ctx context.Context, s domain.Server, name string) error // ErrHubMissing
}

// WorkspaceMemory guarda WorkspaceMemo con candado (infra/hubstate).
type WorkspaceMemory interface {
	LoadMemo(ctx context.Context, server string) (domain.WorkspaceMemo, error)
	UpdateMemo(ctx context.Context, server string, change func(*domain.WorkspaceMemo)) error
}

// PassFiles cifra con una frase (age scrypt, factor de las cargas: 2^18, ~1 s; infra/secret).
type PassFiles interface {
	SealWithPass(src io.Reader, dst io.Writer, pass string) error
	OpenWithPass(src io.Reader, dst io.Writer, pass string) error // ErrWrongPassphrase
}
```
`HubObject` y `HubObjectInfo` ganan `Plain bool` (objeto `.copysse`); `HubUpload.Name` admite `<sha>.copysse`. `hubstate` guarda lo suelto en `.loose.state.json`: empieza por punto y no choca con ningún nombre de workspace.

### 2.4 Elegir dónde (`HubTarget`) y protección contra la degradación

```go
type HubTarget struct {
	Server    string
	Space     string // como hoy: "" o "personal" = personal; otro = grupo (en su servidor de grupo)
	Workspace string // (nuevo) workspace del servidor personal; "" = el último usado
	Loose     bool   // (nuevo) lo suelto
}
```
- `Hub.open` (`hub.go`): con `Space` de grupo, como hoy. Si no, `resolveFor(…, "")` (sin cambios) y el workspace es `Workspace`, o `WorkspaceMemo.Last`, o `personal` si este equipo tiene su llave, o error de uso «elige un workspace con `--space` o crea uno (`space new`)».
- `view` gana `plain bool`. Con `plain`, `encodeIndex`/`decodeIndex` pasan a ser JSON plano (`checkIndex` igual) y los objetos se suben tal cual (sha256 del `.copysse`). Va en archivos nuevos (`hub_plain.go`, `hub_plain_objects.go`): `hub_push.go` y `hub_pull.go` rondan las 280 líneas.
- **Degradación (D8)**: al abrir, se compara lo que dice `wsls` con `WorkspaceMemo.Known`. Si se vio cifrado y ahora sale sin cifrar, es `ErrIntegrity` con el código `space_downgrade`. Si es nuevo para este equipo y sin cifrar, la primera subida pide `plain_space` y se anota `PlainOK`. Bajar de uno sin cifrar avisa con `plain_unverified`.
- Un `--space` que no existe: `hub_missing`. Uno con frase sin llave aquí: `not_connected`, con el paso «Ábrelo con tu frase (`space open`)».

### 2.5 Lo suelto

- **Subir** (`Hub.LoosePush`): por cada cosa elegida, el paquete de hoy (`.copysse` de conversación, el de skills, o la entrega de cuenta), y después:
  - **con frase**: `PassFiles.SealWithPass` → `objects/<sha>.age`. Una frase para todo lo de esa subida, con la regla de fortaleza de `secret/strength.go`;
  - **libre**: tal cual → `objects/<sha>.copysse`, con la confirmación de peligro `loose_plain`;
  - el índice de lo suelto con lo visible (`LooseItem`), por `commit` con CAS sobre `@loose`.
- **Cuentas sueltas** (D10): siempre con frase (`--plain` con `--account` es error de uso); `LockDelivery` con un sello `dp-`. Van en `loose/credenciales/<caducidad>-<sha>.age`, con caducidad (`--ttl`) y un solo uso (`take`), y `--keep` con `keep_delivery`, como hoy.
- **Bajar** (`pull l-…`): baja el objeto, lo comprueba por sha256 y, si es `.age`, lo abre con la frase (`wrong_password` no: `wrong_passphrase`, código 8). Luego, el flujo de importar de siempre (`Sessions.ImportSessions`, `Extensions`, `Auth`) con sus confirmaciones (`runs_code` en skills, `account_share` en cuentas…).
- **Lo que no se puede proteger**: sin MAC, un servidor hostil puede cambiar el índice suelto, borrar cosas o servir un `.copysse` libre que no es el que subiste. Lo cifrado con frase no lo puede abrir ni cambiar sin que falle age.

### 2.6 Cuentas en workspaces

| Dónde | Cómo va la entrega |
|---|---|
| workspace con frase (también `personal`) | como hoy: `d-` (frase de entrega + llave del espacio) o `dn-` (solo la llave, con sus peligros) |
| workspace sin cifrar | `dp-`, solo frase de entrega (obligatoria; `--no-delivery-passphrase` es error de uso) |
| suelta | `dp-` en `loose/credenciales` |

### 2.7 Skills y la migración de `personal-copysse-extensions`

- Las skills de `personal` siguen en `personal-copysse-extensions`, con su llave y su índice (D7). `extSpaceOf(w string) string` (nuevo, `hub_ext.go`): `w == personal` → `domain.ExtSpace`; si no, `w`.
- `ext push|pull|remote ls|show|rm` ganan `--space W` y `--loose` (con `--passphrase-stdin` o `--plain`). Sin ninguno, el último usado.
- **Migración**: ninguna. No se mueve, copia ni borra nada; una v0.4.x en otro equipo sigue viendo las mismas skills. Juntarlas en el índice de `personal` queda para cuando se deje de admitir v0.3.1 (P5). `space ls` no enseña `personal-copysse-extensions`: suma su tamaño y sus objetos a `personal`. `space rm personal` borra las dos (y lo dice).

### 2.8 Migración de `personal`

- **No hace falta hacer nada.** Un equipo v0.4.x actualizado ya tiene `<config>/hub/<servidor>/personal.key`: `personal` sale como workspace con frase y abierto, y es el de por defecto mientras no se use otro. Sus `state.json`, sus entregas y sus skills siguen igual.
- **Un equipo nuevo** ve `personal` con candado y lo abre con `space open personal` (la frase de siempre).
- `space.json` de `personal` no se reescribe (`kind: personal`, sin `encrypted`, que quiere decir cifrado).

### 2.9 Órdenes y JSON (B)

**`copysse space ls [--server S] [--items] [--json]`**. Una llamada (`wsls`). Con `--items` además lee el índice de cada workspace legible (sin cifrar, o con frase y llave aquí) para contar conversaciones y skills.
```json
{"v":1,"ok":true,"cmd":"space ls","data":{"server":"vps","last":"personal","workspaces":[{"name":"personal","kind":"personal","encrypted":true,"open":true,"plain_ok":false,"created_at":"2026-11-25T18:02:11Z","rev":19,"objects":42,"size":81234567,"accounts":1,"chats":12,"skills":4},{"name":"notas","kind":"workspace","encrypted":false,"open":true,"plain_ok":false,"created_at":"2026-12-21T10:00:00Z","rev":3,"objects":5,"size":120345,"accounts":0}],"loose":{"rev":3,"items":3,"size":123456,"accounts":0}}}
```
`open`: sin cifrar, siempre; con frase, si hay llave aquí. `chats` y `skills` solo van con `--items` y si se pudo leer.

**`copysse space new NOMBRE (--encrypted | --plain) [--server S] [--passphrase-stdin] [-y] [--accept plain_space] [--json]`**. Con frase: pide una frase nueva (fortaleza; dos veces en la terminal), crea la identidad, `wsnew` y guarda la llave aquí. Sin cifrar: peligro `plain_space`, con el aviso del diseño (§6). Queda como último usado.
```json
{"v":1,"ok":true,"cmd":"space new","data":{"server":"vps","name":"notas","encrypted":false,"created":true}}
```

**`copysse space open NOMBRE [--server S] [--passphrase-stdin] [--json]`**. Baja `key.age`, pide la frase y guarda la llave (`SpaceKeys.SaveKey`). Con uno sin cifrar no hace nada (`opened:false`). Queda como último usado.
```json
{"v":1,"ok":true,"cmd":"space open","data":{"server":"vps","name":"personal","encrypted":true,"opened":true,"already":false}}
```

**`copysse space rm NOMBRE [--server S] [--dry-run] [--accept space_rm] [--json]`**. Peligro `space_rm`: dice cuántas conversaciones, skills y entregas hay (si se puede leer) y que se borra para todos tus equipos. Borra también la llave y el estado de aquí.
```json
{"v":1,"ok":true,"cmd":"space rm","data":{"server":"vps","name":"notas","removed":true,"freed":120345,"also":[],"local_key_removed":false}}
```

**`push` y `pull`** ganan `--space W` (no con `--team`) y `--loose`:
```
copysse push [ID...] [--space W] …                                        (como hoy, en un workspace)
copysse push [ID...] --loose (--passphrase-stdin | --plain) [--label NOMBRE] [-y] [--accept loose_plain]
copysse push --account --loose --passphrase-stdin [--ttl D] [--keep]    (--plain con --account: código 2)
copysse pull [ID...] [--space W] …                                        (como hoy)
copysse pull l-ID [--passphrase-stdin] [--cwd DIR] [-t H] [--account C] [-y] [--accept …]
```
`data` de `push` y `pull` gana `"space"` (el workspace; ya existía con el nombre) y `"encrypted"`. Con `--loose`:
```json
{"v":1,"ok":true,"cmd":"push","data":{"server":"vps","loose":[{"id":"l-3f9a0c1d2e4b","kind":"chat","mode":"passphrase","label":"Chat cifrado","size":812345}]}}
{"v":1,"ok":true,"cmd":"pull","data":{"loose_id":"l-3f9a0c1d2e4b","installed":[{"tool":"claude","id":"7f3c…","account":"default","resume":["claude","--resume","7f3c…"]}]},"warnings":[{"code":"plain_unverified","text":"…"}]}
```

**`copysse loose ls [--server S] [--json]`**
```json
{"v":1,"ok":true,"cmd":"loose ls","data":{"server":"vps","rev":3,"items":[{"id":"l-3f9a0c1d2e4b","kind":"chat","mode":"passphrase","label":"Chat cifrado","size":812345,"created_at":"…"},{"id":"l-77aa00bb11cc","kind":"chat","mode":"plain","label":"","size":5123,"created_at":"…","tool":"claude","title":"Arreglar el login","project":{"name":"copysse"},"by":"mael@fedora-pc"},{"id":"l-0c0c0c0c0c0c","kind":"account","mode":"passphrase","label":"Claude de casa","size":2048,"created_at":"…","expires_at":"…"}]}}
```

**`copysse loose rm ID... [--server S] [--dry-run] [--accept loose_rm] [--json]`**
```json
{"v":1,"ok":true,"cmd":"loose rm","data":{"server":"vps","removed":["l-77aa00bb11cc"],"freed":5123}}
```

**`copysse server summary [--server S] [--json]`** (nuevo, para el resumen de la app, §5 del diseño). Junta, por el mismo maestro: `space ls --items`, `team ls` (local), `server sessions` (solo contadores), el estado de `server check` y las cuentas. Lo que falle va en `errors` y lo demás llega igual.
```json
{"v":1,"ok":true,"cmd":"server summary","data":{"server":"vps","target":"vps","connection":"connected","workspaces":[…como space ls…],"loose":{"items":3,"size":123456},"teams":[{"team":"acme","server":"vps-acme"}],"sessions":{"handoffs":1,"open":2,"processes":0,"missing":""},"status":{"copysse":{"state":"current","version":"v0.5.0"},"user":{"name":"copysse","dedicated":true,"can_root":false}},"accounts":{"pending":1,"expired":null},"errors":{}}}
```
`accounts.pending` sale de los nombres de `credenciales/` (sin descifrar); `expired` y las consumidas, solo si el registro se puede leer (si no, `null`).

**`server show`** gana `--space W` y enseña cada workspace legible (lo que hoy hace con `personal`) y lo suelto. `stored[].space` ya existía.

### 2.10 Errores, avisos y confirmaciones (B)

| Id | Tipo | Código |
|---|---|---|
| `plain_space`, `space_rm`, `loose_plain`, `loose_rm` | confirmaciones **de peligro** (solo `--accept`; en la app, botón rojo) | 3 |
| `space_downgrade` | error: este equipo lo vio cifrado y el servidor lo da sin cifrar | 8 |
| `plain_unverified` | aviso al bajar de un sitio sin cifrar | 0 |
| `hub_missing`, `not_connected`, `exists`, `wrong_passphrase`, `usage` | los de hoy, con los textos nuevos | 1, 1, 1, 8, 2 |

Encajan en el `Confirmer` sin cambios: son `domain.Confirmation{ID, Text, Danger}` que el `ConfirmGate` deja pasar con `--accept` (y las normales con `-y`), y que el puente convierte en `op:confirm`. En `app/errors_workspace.go` **(nuevo)**: `ErrSpaceDowngrade` (envuelve `ErrIntegrity`, que va **antes** en la tabla de `jsonv1`: hay que poner su línea delante de la de `ErrIntegrity`; es la única excepción a «al final», §3.2).

### 2.11 Casos de uso (B)

```go
// app/workspaces.go (nuevo)
type WorkspacesDeps struct {
	Servers ServerRepo; Admin WorkspaceAdmin; Reader HubReader; Keys SpaceKeys; Memo WorkspaceMemory
	Cipher SpaceCipher; Pass PassCipher; Phrases Passphrases; Clock func() time.Time
}
func NewWorkspaces(d WorkspacesDeps) (*Workspaces, error)
func (w *Workspaces) List(ctx context.Context, req WorkspaceListRequest) (*WorkspaceListResult, error)  // {Server string; Items bool}
func (w *Workspaces) New(ctx context.Context, req WorkspaceNewRequest, c Confirmer) (*WorkspaceResult, error) // {Server, Name string; Encrypted bool}
func (w *Workspaces) Open(ctx context.Context, req WorkspaceOpenRequest) (*WorkspaceResult, error)       // {Server, Name string}
func (w *Workspaces) Remove(ctx context.Context, req WorkspaceRemoveRequest, c Confirmer) (*WorkspaceRemoveResult, error) // {Server, Name string; DryRun bool}

// app/hub_loose*.go (nuevos), en Hub; HubDeps gana Files PassFiles y Memo WorkspaceMemory
func (h *Hub) LoosePush(ctx context.Context, req LoosePushRequest, c Confirmer) (*LoosePushResult, error)
func (h *Hub) LoosePull(ctx context.Context, req LoosePullRequest, c Confirmer) (*LoosePullResult, error)
func (h *Hub) LooseList(ctx context.Context, server string) (*LooseListResult, error)
func (h *Hub) LooseRemove(ctx context.Context, req LooseRemoveRequest, c Confirmer) (*LooseRemoveResult, error)

// app/servers_summary.go (nuevo)
type ServerOverview struct{ /* Servers, Workspaces, Team, ServerSessions, Hub */ }
func (o *ServerOverview) Summary(ctx context.Context, server string) (*ServerSummary, error)
```
`compose.Graph` gana `Workspaces *app.Workspaces` y `Overview *app.ServerOverview`. `PushRequest`, `PullRequest`, `ExtPushRequest`, `ExtPullRequest`, `AccountPushRequest` y `AccountPullRequest` ya llevan `HubTarget`: basta con `Workspace` y `Loose`.

## 3. Programar A y B en paralelo

### 3.1 Archivos de cada bloque

| | Bloque A (conexión) | Bloque B (workspaces y lo suelto) |
|---|---|---|
| **Nuevos** | `internal/infra/askpass/*`; `internal/infra/remote/{sshconfig,control,keys_list}.go`; `internal/infra/hub/{install_key.sh,install_key.go}`; `internal/infra/serverrepo/last.go`; `internal/domain/ssh.go`; `internal/app/{ports_ssh,errors_ssh,servers_connect,servers_install_key,servers_forget}.go`; `internal/present/servers_connect.go`; `internal/present/jsonv1/servers_connect.go`; `cmd/copysse/server_connect.go`; sus `_test.go` | `internal/infra/hub/workspaces.go`; `internal/infra/hubstate/workspaces.go`; `internal/infra/secret/passfiles.go`; `internal/domain/{workspace,loose}.go`; `internal/app/{ports_workspace,errors_workspace,workspaces,hub_plain,hub_plain_objects,hub_loose,hub_loose_pull,servers_summary}.go`; `internal/present/{workspaces,loose,summary}.go`; `internal/present/jsonv1/{workspaces,loose,summary}.go`; `cmd/copysse/{space,loose,server_summary}.go`; `internal/compose/workspaces.go`; sus `_test.go` |
| **Solo suyos, modificados** | `internal/infra/remote/{ssh,masters,env,keys}.go`; `internal/domain/hub.go` (`Server.Port`); `internal/app/{servers,servers_resolve,servers_setup}.go`; `internal/app/ports_hub.go` (`PassSSH` no: va en `ports_ssh.go`; aquí nada); `internal/present/jsonv1/servers.go`; `internal/infra/serverrepo/repo.go` (solo si hace falta para `Port`) | `internal/infra/hub/{hub.sh,client.go,read.go,commit.go,objects.go,list_objects.go,upload_frames.go}`; `internal/domain/hub_delivery.go`; `internal/app/{hub,hub_index,hub_objects,hub_orphans,hub_push,hub_pull,hub_list,hub_ext,hub_ext_push,hub_ext_pull,hub_account,hub_account_pull,servers_show}.go`; `internal/app/ports_hub.go` (`HubObject.Plain`, `HubObjectInfo.Plain`, `HubTarget` en `hub.go`); `internal/present/jsonv1/hub.go`; `cmd/copysse/{hub,ext_hub}.go` |
| **Compartidos** | ver §3.2 | ver §3.2 |

`desktop/frontend/**` e `internal/desktop/**` no los toca ninguno de los dos (son de C), salvo la línea de `askpass.Main` en `desktop/main.go`, que es de A.

### 3.2 Archivos compartidos y la regla para no chocar

| Archivo | A | B |
|---|---|---|
| `cmd/copysse/main.go` | `askpass.Main` al principio de `main()` y la orden oculta `askpass` en `commands` | `"space"` y `"loose"` en `commands`, y su línea en `usage` |
| `cmd/copysse/server.go` | `serverActions`: `keys`, `ssh-hosts`, `install-key`, `use`, `disconnect`, `forget`; flags de `cmdServerAdd` | `serverActions`: `summary` (una línea, **la última** del mapa) |
| `internal/present/jsonv1/envelope.go` | líneas al **final** de `errorCodes`, bajo `// v0.5.0 A` | al final bajo `// v0.5.0 B`, salvo `ErrSpaceDowngrade`, justo delante de `{app.ErrIntegrity…}` |
| `internal/compose/hub.go` | primera línea de `wireHub` (`remote.SSH` con `SSHPersist` y las ofertas), `serversDeps` (`Passwords`, `Conns`, `Hosts`, `KeyList`, `KeyInstall`), `HubWith`; `SweepScratch` (regla `ap-`) | **una sola línea** antes del `return` final de `wireHub`: `if err == nil { err = g.wireWorkspaces(in, o) }`; todo lo demás en `compose/workspaces.go` |
| `internal/compose/compose.go` | `Options.SSHPersist` | campos `Workspaces` y `Overview` de `Graph` |
| `cmd/copysse/help_hub.go` | párrafo de `server` | párrafos de `space`, `loose`, `push --space/--loose` |
| `docs/` | nada hasta integrar | nada hasta integrar |

**Regla:**
1. Lo nuevo, en archivos nuevos y propios (tabla de §3.1).
2. En un archivo compartido, solo la edición de la tabla, en su sitio y sin reordenar, reformatear ni «arreglar» nada más.
3. Ningún bloque cambia la firma de algo que use el otro. A no toca `hub*.go` ni `HubTarget`; B no toca `servers*.go` (salvo `servers_show.go` y `servers_summary.go`), `servers_resolve.go` ni `remote/`.
4. Los dos usan `hub.Client` tal como está. La oferta de contraseña la pone `remote.SSH` por debajo, así que B no necesita nada de A.
5. Los documentos (`SERVIDOR.md` §20, `DESKTOP_BRIDGE.md`, `ARQUITECTURA.md` §2, `NOTAS_v0.5.0.md`) los escribe quien integra, al final.

### 3.3 El paso intermedio de A: tests que dan por hecho que `server add` crea `personal`

A cambia `Servers.Add` para que no cree nada, pero conserva el camino viejo detrás de `ServerAddRequest.OpenPersonal` (D6), con el código de hoy (`connectSpace` + `SaveKey`, sin cambios). Con eso:

| Test | Qué hace A |
|---|---|
| `internal/app/hub_flow_test.go` (`flowMachine.add`), `hub_flow_accounts_test.go` (`Add` con frase mala) | `ServerAddRequest{…, OpenPersonal: true}`; pasan igual |
| `internal/app/team_flow_test.go` | nada (servidor de grupo: no crea espacio) |
| `cmd/copysse/hub_test.go:84`, `internal/sshit/*` (`server add … --passphrase-stdin`) | nada: `--passphrase-stdin` activa `OpenPersonal` |
| `cmd/copysse/hub_test.go:81` (`server add vps leo@vps --json` sin frase espera código 2) | ahora conecta y termina con 0, `space:""`: se cambia lo que espera |
| `internal/app/servers_setup*_test.go` y `internal/desktop/server_use_test.go`, si comprueban `Registered.Created` o `space_created` en un servidor personal | esperan `false`; el puente sigue con `StartServerUse` hasta C |

Al integrar B, `OpenPersonal` pasa a llamar a `Workspaces.Open("personal")` o, si no existe, a `Workspaces.New("personal", encrypted)` (lo hace B al rebasar; es un cambio de 10 líneas en `servers.go`). El flag `--passphrase-stdin` de `server add` se queda.

### 3.4 Orden de integración

1. **A** sobre `dev-0.5.0`: `make lint-strict` y `make test` en verde.
2. **B** se rebasa sobre `dev-0.5.0` con A: resuelve las líneas de §3.2 y cambia `OpenPersonal` a `Workspaces`. `make test` y `make test-ssh` (el contenedor ya tiene workspaces y lo suelto).
3. **C** (app) sobre A+B.
4. **D** sobre A+B+C.
5. **E**: revisión de seguridad, `make test-full`, CI a mano en los tres sistemas, release.

Mientras A y B van en paralelo, cada uno solo ejecuta `make test` de sus paquetes (memoria: pruebas rápidas). La batería completa, una vez, en E.

## 4. Bloque C: la app

### 4.1 Puente (`internal/desktop`)

Archivos nuevos: `bindings_connect.go`, `bindings_workspaces.go`, `bindings_loose.go`, `dto_connect.go`, `dto_workspaces.go`, `mapping_connect.go`, `mapping_workspaces.go`. `deps_hub.go` gana `WorkspacesService`, `OverviewService` y los métodos nuevos de `ServersService` (`Use`, `Disconnect`, `Forget`, `InstallKey`, `LocalKeys`, `SSHHosts`) y de `HubService` (`LoosePush`, `LoosePull`, `LooseList`, `LooseRemove`). `Dialogs` gana `OpenFileIn(title, dir, pattern string) (string, error)` (Wails: `OpenDialogOptions.DefaultDirectory`; en `desktop/runtime.go`).

| Método | Devuelve / notas | CLI |
|---|---|---|
| `LocalSSHKeys()` | `LocalKey[]` | `server keys` |
| `SSHHosts()` | `SSHHost[]` | `server ssh-hosts` |
| `PickSSHKey()` | ruta o `""`: el diálogo de abrir, en `~/.ssh` | — |
| `Servers()` | `Server[]` con los campos nuevos | `server ls` |
| `SelectServer(name)` | marca el último usado, sin red | `server use --no-connect` |
| `ServerDisconnect(name)` | — | `server disconnect` |
| `StartServerConnect(req, password)` | op. Si `req.name` no está registrado, `server add`; si lo está, `server use`. `password` "" = sin contraseña. Si ssh pide la frase de la llave, llega `op:input` (`secret: true`) | `server add` / `server use` |
| `StartServerInstallKey(server, password)` | op: `op:confirm` normal `install_key` (y `create_key` si hay que crearla) | `server install-key` |
| `StartServerForget(name)` | op: `op:choose` `forget_keys` y `op:confirm` normal `apply` | `server forget` |
| `ServerSummary(server)` | `ServerSummary` | `server summary` |
| `Workspaces(server, items)` | `WorkspaceList` | `space ls` |
| `StartWorkspaceNew(server, name, encrypted, passphrase)` | op; sin cifrar: `op:confirm` **de peligro** `plain_space` | `space new` |
| `StartWorkspaceOpen(server, name, passphrase)` | op | `space open` |
| `StartWorkspaceRemove(server, name)` | op: **de peligro** `space_rm` | `space rm` |
| `LooseList(server)` | `LooseItem[]` | `loose ls` |
| `StartLoosePush(req, passphrase)` | op: `loose_plain` de peligro si es libre | `push --loose` |
| `StartLoosePull(req, passphrase)` | op | `pull l-…` |
| `StartLooseRemove(server, ids)` | op: **de peligro** `loose_rm` | `loose rm` |
| ~~`StartServerUse(req, spacePassphrase)`~~ | desaparece: es `StartServerConnect` | |

La contraseña y las frases entran como argumento suelto de `Start*` (como hoy las frases), se validan antes de lanzar nada (sin saltos de línea) y viven en la goroutine de la operación (`opPhrases` gana `password`). Ninguna sale en un evento, un error ni un registro. Error `needs_password` → el servidor pasa a «Pide contraseña» en la app (estado en memoria; `Servers()` no lo sabe).

**Cambios en los DTO de hoy:** `PushReq`, `PullReq`, `AccountPushReq`, `AccountPullReq`, `ExtPushReq`, `ExtPullReq`, `ExtRemoteRemoveReq` y `ChatRemoveReq` ganan `space: string` ("" = el último usado; con `team` no vale). `Server` gana `port`, `identity`, `lastUsed`, `connection` y `resolved?`. `ServerSetupReq` no cambia; `StartServerSetup(req, spacePassphrase)` pasa a `StartServerSetup(req)` (la frase sobra).

### 4.2 Tipos TS (`desktop/frontend/src/bridge/serverTypes.ts` y `workspaceTypes.ts`, nuevo)

```ts
export type ConnState = "connected" | "closed" | "unknown";
export interface Server { name: string; target: string; port: number; identity: string; hubDir: string; default: boolean;
  lastUsed: boolean; connection: ConnState; resolved?: { user: string; host: string; port: number }; spaces: string[]; team: string }
export interface LocalKey { path: string; name: string; type: string; fingerprint: string; dedicated: boolean }
export interface SSHHost { alias: string; user: string; host: string; port: number; identity: string[]; proxyJump: string;
  resolved: boolean; registered: string }
export interface ServerConnectReq { name: string; /** usuario@host o alias */ target: string; port: number;
  /** "" = la del alias o la que elija ssh */ identity: string }

export interface Workspace { name: string; kind: "personal" | "workspace"; encrypted: boolean; open: boolean; plainOk: boolean;
  lastUsed: boolean; createdAt: string; objects: number; size: number; accounts: number; chats?: number; skills?: number }
export interface WorkspaceList { server: string; last: string; workspaces: Workspace[]; loose: { items: number; size: number } | null }
export type LooseKind = "chat" | "skill" | "account";
export interface LooseItem { id: string; kind: LooseKind; mode: "passphrase" | "plain"; label: string; size: number; createdAt: string;
  expiresAt?: string; tool?: string; title?: string; project?: string; by?: string }
export interface LoosePushReq { server: string; kind: LooseKind; plain: boolean; label: string;
  tool: string; account: string; ids: string[]; /** skills */ refs?: ExtRef[]; /** cuenta */ mode?: AuthExportMode; ttlHours?: number; keep?: boolean }
export interface LoosePullReq { server: string; id: string; tool: string; account: string; cwd: string }
export interface ServerSummary { server: string; connection: ConnState; workspaces: Workspace[]; loose: { items: number; size: number } | null;
  teams: { team: string; server: string }[]; sessions: { handoffs: number; open: number; processes: number; missing: string };
  status: { copysseState: string; user: string; dedicated: boolean; canRoot: boolean }; accounts: { pending: number; expired: number | null };
  errors: Record<string, string> }
```

### 4.3 Pantallas

| Pantalla | Qué | Archivos |
|---|---|---|
| **Conectar un servidor** (nueva; sustituye «Usar un usuario que ya tengo») | 1. Dónde: `host` y puerto; encima, los alias de `~/.ssh/config` como botones («vps · copysse@2.25.131.217»), que rellenan todo. 2. Usuario. 3. Cómo entrar: **Contraseña** (campo de contraseña) o **Llave** (lista de `LocalSSHKeys` y «Elegir otra…» con `PickSSHKey`). 4. Nombre (por defecto, el alias o el host). Un botón, «Conectar». Al terminar: el resumen. Si entró con contraseña, ofrece «No volver a pedir la contraseña» (`StartServerInstallKey`, recomendado; en Windows, marcado y explicado) | `screens/server/connect/{ConnectScreen,ConnectWhere,ConnectAuth,KeyPicker,ConnectName,InstallKeyOffer}.tsx`, `useConnect.ts` |
| **Preparar un usuario dedicado** (la de hoy, ahora opción avanzada) | sin el apartado 4 («Frase de tu espacio») | `screens/server/setup/ServerSetupForm.tsx` (quitar el apartado 4 y `PassphrasePair`), `useServerSetup.ts` (sin `StartServerUse` ni frase), `SetupExplainer.tsx` |
| **Selector de servidores** arriba en Servidor | nombre, `usuario@host` y estado (Conectado · Sin conexión · Pide contraseña); «Conectar otro», «Desconectar» y «Olvidar…». Abre en el último usado (`lastUsed`); elegir uno llama a `SelectServer` | `components/server/ServerPicker.tsx` (nuevo), `screens/server/ServerScreen.tsx` (sustituye el `Segmented` y `defaultServer`) |
| **Resumen** (pestaña nueva, la primera) | workspaces (candado y «Abrir con tu frase»), grupos, sesiones, estado y cuentas, con `ServerSummary` | `screens/server/summary/ServerSummary.tsx` |
| **Workspaces** (pestaña nueva) | lista; «Crear» (nombre y **Con frase / Sin cifrar**; sin cifrar, el aviso del diseño en rojo); «Abrir con tu frase»; «Borrar» (peligro). Lo suelto, en su propia sección con «Bajar» y «Borrar» | `screens/server/workspaces/{WorkspaceList,NewWorkspaceDialog,OpenWorkspaceDialog,RemoveWorkspaceDialog,LooseSection}.tsx` |
| **Llevar** | tras «Mi servidor», **Dónde**: workspace (por defecto el último usado) o **Suelto** (con frase o libre, con nombre opcional). Cuenta: en uno sin cifrar o suelta, la frase de entrega obligatoria (la casilla «sin frase» desaparece) | `components/flow/WorkspacePicker.tsx` (nuevo), `screens/send/destItems.ts` (textos), `screens/sendChats/SendChatsServer.tsx`, `screens/send/skills/*`, `screens/sendAccount/ServerDelivery.tsx` |
| **Traer** | **De dónde**: workspace o Suelto; lo suelto cifrado pide su frase al bajarlo | `screens/receive/ReceiveFromServer.tsx`, `screens/receive/chats/ReceiveChats.tsx`, `screens/receive/skills/PickRemote.tsx`, `screens/receiveAccount/ServerReceive.tsx` |
| Conversaciones y Skills del Servidor | «Dónde» con workspaces y grupos | `lib/destinations.ts`, `screens/server/chats/useDestinations.ts`, `DestinationPicker.tsx` |
| Sin servidor | «Conectar un servidor» como acción principal | `screens/server/NoServer.tsx` |

Consultas: `hooks/serverQueries.ts` gana `useWorkspaces`, `useServerSummary`, `useLooseList`, `useLocalKeys` y `useSSHHosts`; `defaultServer` pasa a `lastUsedServer` (el último usado; si no hay, el fijado, y si no, el primero: P3). Simulación: `bridge/mock/*` y `bridge/wails.ts` con los métodos nuevos. Vitest de cada pantalla nueva. Ningún componente pasa de 200 líneas.

## 5. Bloque D

### 5.1 «Usar en el servidor» (`server run`)

**`copysse server run ID[@N] [--server S] [--space W] [--project DIR | --no-project] [-t H] [--remote-account C] [--auth auto|none|token|login] [--replace] [--install-copysse] [--dry-run] [-y] [--accept IDS] [--json]`** (DISENO_v0.4.0.md §8). Arranca allí, en tmux, una conversación ya subida:
1. Este equipo baja el objeto del workspace (o el suelto `l-…` con su frase), lo comprueba y lo descifra en una carpeta temporal (`infra/scratch`). El servidor sigue sin la llave del workspace.
2. Lo manda por el mismo camino que un traspaso (`Handoff`: `handoff accept` allí, copysse ≥ v0.3.1), con el proyecto:
   - `--project DIR` (por defecto `.`): la foto de siempre, si su remoto git es el de la conversación (`project.remote`); si no lo es, error de uso que lo dice;
   - `--no-project`: una carpeta de trabajo vacía con el nombre del proyecto; al volver queda aquí en `~/copysse-work/<nombre>`, y otra vez va con ella.
3. `--auth login` (nuevo, recomendado en la app): no se manda nada y el agente arranca sin sesión, así que pide iniciarla con su enlace en la terminal enganchada. `token`: la llave de acceso, con la confirmación de peligro de hoy (`handoff_token`). `creds` no vale (dos equipos con la misma sesión se la cierran).
4. Confirmación **normal** `server_run`: «mientras trabaja, la conversación y el código están en claro en el servidor». Más `handoff_shared_user` si el usuario no es dedicado, como hoy.
5. El registro del traspaso gana `Origin *domain.HandoffOrigin {Server, Space, Chat, Rev}` **(nuevo, `domain/handoff.go`)**. `handoff back` de uno con origen instala aquí como hoy y además **sube la versión nueva a su workspace** (un `push` normal): «al terminar se guarda y se limpia». Si no se puede subir, es un aviso (`origin_not_saved`): el trabajo ya está aquí. Algo suelto no vuelve a lo suelto.
```json
{"v":1,"ok":true,"cmd":"server run","data":{"id":"h-20261221-1830-9f2e","server":"vps","space":"personal","chat":"claude:7f3c…","rev":5,"tmux":"copysse-claude-copysse-4be2a1","workdir":"~/copysse-work/copysse-4be2a1","auth":"login","attach":["ssh","-t","--","vps","tmux","-L","copysse","attach","-t","copysse-claude-copysse-4be2a1"]}}
```
Archivos: `internal/app/handoff_run.go` (nuevo; reutiliza `Handoff.plan`, `send`, `record` y `Hub` para bajar), `cmd/copysse/server_run.go`, `internal/present/jsonv1/handoff.go` (añadir), puente `StartServerRun(req, frase)` (la frase, solo para algo suelto) y un botón «Usar en el servidor» en la fila de una conversación guardada (`screens/server/chats/StoredChatRow.tsx`). Las skills en el servidor **no** entran en la 0.5.0.

### 5.2 Emparejar un equipo y código de recuperación

**Emparejar** (DISENO_v0.4.0.md §6, adaptado a workspaces con frase):
- `copysse space pair W [--server S] [--json]` en un equipo que ya tiene la llave. Genera un código de un solo uso (60 bits: `XXXX-XXXX-XXXX`, base32 de Crockford, de `crypto/rand`), envuelve la identidad de `W` con él (`PassCipher.LockKey`, scrypt 2^20, lo mismo que `key.age`) y la deja en `spaces/W/pair/<caducidad>-<sha256>.age` (10 min, con el reloj del servidor, que es el que la borra; una sola pendiente por workspace: la nueva sustituye a la anterior). Enseña el código.
- `copysse space open W --code [--passphrase-stdin]` en el equipo nuevo: toma la pendiente con un `mv` (un solo uso, como `take`), la abre con el código y guarda la llave. Si el código está mal, la devuelve (`pairback`) mientras no caduque.
- `hub.sh`: `pairput W SHA SEGUNDOS` (dice cuándo caduca), `pairtake W` (da su nombre y sus bytes: el equipo nuevo no lo sabe) y `pairback W NOMBRE` (nuevas); `clean` borra las caducadas, también las ya tomadas; nunca bajo la puerta.
- **Por qué sin PAKE**: con 60 bits y scrypt 2^20, probar códigos sin conexión contra el archivo es inviable. Es la misma primitiva que `key.age` y no hace falta criptografía propia (P4).
- JSON: `space pair` → `{"server","name","expires_at"}`. **El código no va en el JSON** (los JSON nunca llevan secretos). En la terminal se escribe en la propia terminal; con `--json`, solo con `--code-file RUTA` (0600, `secret.WriteNew`, nunca pisa). En la app llega una sola vez en `op:done` (`secretCode`), que no entra en la caché de consultas ni en los registros: es la **única excepción** a «ningún secreto cruza el puente» y la revisa E.

**Código de recuperación** al crear: `space new W --encrypted --recovery-code [--recovery-file RUTA]`. Es una frase generada (26 caracteres base32, 130 bits) que envuelve la llave en vez de una frase escrita. Se escribe una vez en la terminal, o solo en el archivo con `--json`. La app lo guarda en un archivo elegido con `SaveFile` (`StartWorkspaceNewRecovery`): no cruza el puente. Después se usa como cualquier frase (`space open`).

### 5.3 SSHorus, fase 4 (SERVIDOR.md §9 y §11)

**Lado copysse** (en este repositorio):
- `copysse version --json` (nuevo; hoy solo hay texto): `{"v":1,"ok":true,"cmd":"version","data":{"version":"v0.5.0","features":["handoff","server_run","workspaces","askpass","loose"]}}`.
- `server ls --json` con `resolved` (§1.6) para casar con el perfil de SSHorus por `(host, port, user)`.
- `handoff`, `server run` y `server sessions` siguen dando `tmux` (nombre `^copysse-[a-z0-9-]{1,48}$`, socket `-L copysse`) además de `attach`: SSHorus usa su propia conexión ssh y solo necesita el socket y el nombre.
- El flujo en dos fases de siempre: sin `-y`, código 3 con `preview` y `confirm`; SSHorus lo enseña y repite con `-y --accept …`. Las frases y contraseñas, solo por stdin (`--passphrase-stdin`, `--password-stdin`).

**Lado SSHorus** (`/home/mael/LEO/Projects/SSHorus`; solo leído, no se toca desde aquí):
1. **Enganchar una sesión externa** en `src-tauri/src/terminal/tmux.rs`: hoy `SOCKET = "sshorus"`, `PREFIX = "sshorus-"` y `valid_name` exige su prefijo. Hace falta un modo «externo» que acepte **solo** el socket `copysse` y nombres `^copysse-[a-z0-9-]{1,48}$`, y que se limite a engancharse (`attach -t =NOMBRE`): sin `new-session -A` (no crea nada) y sin `server_options` de SSHorus (no se cambia la configuración del tmux de copysse).
2. **Hablar con copysse**: un módulo que busca el binario (PATH, `~/.local/bin/copysse` o un ajuste), lo ejecuta con `--json` y un tiempo límite, comprueba `v == 1` y `version --json` (`features`), y pasa los secretos solo por stdin.
3. **Casar servidores**: `server ls --json` (`target`, `port`, `resolved`) contra sus perfiles, con la misma clave que `storage/ssh_config/import.rs::same_key(host, port, user)`. Si no casa, «Conectar con copysse» (`server add NOMBRE usuario@host --password-stdin` o con la llave del perfil).
4. **Botones**: «Pasar este proyecto al servidor» (`handoff`) en una pestaña local de un asistente; «Traer de vuelta» (`handoff back`) y «Abrir» (enganche externo) en la pestaña del servidor; y, nuevo en la 0.5.0, «Usar en el servidor» (`server run`) desde la lista de `server show --json`.
5. **Pruebas** con un `copysse` falso que devuelve los JSON de este documento, también el código 3 con confirmaciones de peligro, que se enseñan antes de `--accept`.

## 6. Bloque E: lo que tiene que cubrir la revisión de seguridad

Revisado el 2026-12-24 contra el código ([SERVIDOR.md](SERVIDOR.md) §20.5). Sin marcar, lo que necesita un equipo real.

**askpass**
- [x] La contraseña nunca está en argv, en el entorno, en `--json`, en errores, en `present` ni en registros (`grep` de una contraseña de prueba en la salida, en `/proc/<ssh>/environ` y en `/proc/<askpass>/cmdline`).
- [x] Socket en una carpeta 0700 (ACL en Windows); uid del otro extremo comprobado (Linux y macOS); token comparado en tiempo constante; dos respuestas como mucho; la carpeta y la goroutine desaparecen con `release`, también al cancelar y con SIGKILL (barrido al arrancar).
- [x] Solo se contesta una pregunta de contraseña que nombra el `usuario@host` del destino final: con `ProxyJump`, el salto no recibe la contraseña del destino.
- [x] Con una oferta de frase de llave, `KbdInteractiveAuthentication=no` y `PasswordAuthentication=no`: un servidor no puede imitar la pregunta de la frase.
- [x] Contraseña caducada y segundo factor nunca se contestan. Una huella nueva solo se contesta con la huella exacta que aceptó la persona; una cambiada, nunca.
- [x] `NumberOfPasswordPrompts=1`; `BatchMode` solo se quita cuando hay oferta.
- [ ] `SSH_ASKPASS_REQUIRE` en OpenSSH de Windows (8.1 de serie, 9.x) y de macOS; sin él, `askpass_unsupported`, nunca la contraseña por otro camino. **Comprobado en Linux y por versión; falta en equipos reales.**
- [x] `askpass.Main` no hace nada sin `COPYSSE_ASKPASS`; ningún otro programa del usuario puede usar el socket para leer la contraseña.
- [x] Los maestros de la app (30 min) se cierran en `Graph.Close` y con `server disconnect`; no queda ningún `ssh` vivo tras cerrar la app normalmente.

**`install-key`**
- [x] No sigue enlaces; no cambia los permisos del HOME; solo añade su línea; candado con `setup`.
- [x] `restrict,pty` en la dedicada; tu llave de siempre, sin opciones; el comentario siempre `copysse` (nada del usuario viaja).
- [x] Comprueba que entra **solo con la llave** antes de guardar `Identity`.

**Alias de `~/.ssh/config`**
- [x] Al listar, `ssh -G` no corre con `Match exec` (al conectar, ssh los ejecuta igual); `Include` acotados y sin salir del HOME; nada de llaves leído.
- [x] Un alias no puede ser una opción (`domain.ValidSSHTarget`, `--` delante); `hardening` sigue ganando a lo que pida el alias (reenvíos, `LocalCommand`).
- [x] `server keys` lee 64 bytes de cada privada y la `.pub`; el comentario no sale.

**Workspaces sin cifrar**
- [x] El aviso de `plain_space` dice lo que el diseño pide (quien entre en la cuenta o el proveedor del VPS lee chats, código, rutas y memoria).
- [x] Degradación: uno visto cifrado que llega sin cifrar es `space_downgrade`; uno sin cifrar nuevo para este equipo pide `plain_space` antes de la primera subida.
- [x] Ninguna cuenta sin cifrar: `dp-` siempre con frase; `--no-delivery-passphrase` solo en workspaces con frase.
- [x] Bajar de uno sin cifrar avisa `plain_unverified`; las skills de allí pasan por `runs_code`, con el texto «nada prueba quién la dejó».
- [x] `hub.sh`: los nombres `.copysse` se validan igual que los `.age`; nada sale de la carpeta del espacio; la puerta de un grupo rechaza `@loose` y los espacios sin cifrar.

**Lo suelto**
- [x] De lo cifrado, en el índice solo van `label`, tipo, fecha y tamaño; título, proyecto, autor y herramienta van dentro (`grep` en `loose/`).
- [x] Frase de cada cosa con la regla de fortaleza; scrypt 2^18; una frase mala no revela nada.
- [x] `loose_plain` y `loose_rm`, de peligro; las cuentas sueltas caducan, son de un solo uso y nunca son libres.

**Emparejar y recuperación (D)**
- [x] El código: 60 bits de `crypto/rand`, 10 min, un solo uso, nunca en un JSON; la única excepción del puente (`op:done.secretCode`) no se guarda ni se registra.
- [x] El código de recuperación nunca cruza el puente y se escribe con `WriteNew` (0600, sin pisar).

## 7. Preguntas cerradas (2026-12-24)

Lo que el diseño aprobado no decidía. Se tomó la recomendación en las cinco.

| # | Pregunta | Decisión |
|---|---|---|
| P1 | **Huella nueva al conectar.** «Conectar como cualquier cliente ssh» choca con «copysse nunca acepta la huella por ti» (SERVIDOR.md §10): con un VPS nuevo hay que abrir antes una terminal | En la terminal y en la app, el askpass **enseña** la huella (`SHA256:…`, saneada) y pide una confirmación **de peligro** `host_key`; es la persona quien acepta, nunca copysse. Con `--json`, nunca: código 5 `host_key_unknown` con la huella en `data`, y se repite con `--host-key SHA256:…` (tiene que coincidir exacta). Una huella **cambiada** nunca se acepta desde copysse |
| P2 | **Windows con contraseña y sin llave instalada**: sin multiplexado, cada orden vuelve a conectar | No guardar la contraseña ni en memoria. En Windows, «No volver a pedir la contraseña» va marcado y explicado; si se desmarca, cada operación que conecta pide la contraseña con `op:input` y las lecturas de fondo enseñan «Pide contraseña» |
| P3 | **`default: true` que dejó la v0.4.x** (lo puso sola en el primer servidor): ¿fijado a mano o no? No se puede distinguir | Tratarlo como fijado (los scripts y SSHorus no cambian de servidor sin avisar). `server use` de otro da el aviso `default_pinned` con cómo quitarlo; la app siempre usa el último usado, así que allí no se nota |
| P4 | **Emparejar con PAKE** (DISENO_v0.4.0.md §6) o con un código largo | Código largo (60 bits) y scrypt, sin PAKE en la 0.5.0: no hay PAKE en la biblioteca estándar, añadir una dependencia y un protocolo propio exige la revisión aparte que pedía el diseño. Si se quiere un código de 6 cifras, PAKE (CPace) en una versión posterior |
| P5 | **¿Se sigue admitiendo un copysse v0.3.1 en otro equipo?** Es la única razón para no juntar las skills de `personal` en su índice | Sí en la 0.5.0 (D7: nada se mueve). Juntarlas cuando se deje de admitir v0.3.1, con una migración que copie, compruebe y solo después borre |
