# Auditoría de seguridad: fase 1 del servidor propio

Fecha: 2026-11-25. Commit auditado: `15c0bc4`. La auditoría fue independiente: primero se revisó el código y solo después se comparó con `docs/SERVIDOR.md`.
**Estado: PENDIENTE DE CORREGIR.** No subir `15c0bc4` a una release hasta cerrar A1, M1 y M2.

No hay hallazgos críticos. La criptografía y la defensa frente a un servidor malicioso están bien (ver «Bien hecho»).

## ALTA

**A1. Carrera (TOCTOU) en `setup.sh`: el usuario copysse se hace root.**
- **Dónde:** `internal/infra/hub/setup.sh:76-90`. La comprobación `[ -L ]` se hace antes de que root ejecute `chown` y `chmod` sin `-R` (que siguen los enlaces) y `printf >>`.
- **Ataque:** mientras el administrador repite `server setup`, el usuario copysse alterna `~/.copysse-hub` (o `.ssh` o `authorized_keys`) entre «no existe» y un enlace a `/etc/sudoers.d`. Root acaba entregándole esa carpeta. Con `--hub-dir a/b`, si `~/a` ya es un enlace, ni siquiera hace falta la carrera.
- **Prueba:** demostrado con podman, al intento 29.
- **Corrección:** root solo hace `useradd`, `usermod` y `gpasswd`. Lo que va dentro del home lo crea el propio usuario (`runuser -u USER --`) con la llave por stdin. Después hay que comprobar el tipo y el dueño. Añadir a `make test-ssh` una prueba con este mismo atacante.

## MEDIA

**M1. `server setup --user X` sobre una cuenta que ya existe la «repara» de forma destructiva.**
- **Dónde:** `setup.sh:50-90`, y `ValidUnixUser` (`domain/hub.go:128-136`), que acepta `root`.
- **Efecto:** sobre esa cuenta ejecuta `usermod -p '*'`, `gpasswd -d` de los grupos sudo, wheel y admin, añade la llave a `/root/.ssh` y hace chmod y chown del home.
- **Corrección:**
  - rechazar root, cualquier uid menor que `UID_MIN`, el propio admin y las cuentas con contraseña o en grupos de administración;
  - marcar las cuentas que crea copysse (por ejemplo, GECOS «copysse»);
  - sobre una cuenta ajena, solo informar, salvo con `--adopt`, que pide confirmación de peligro.

**M2. ssh hereda los reenvíos de `~/.ssh/config` (ForwardAgent, LocalForward, RemoteForward, X11), y `ControlPersist=60` los mantiene vivos.**
- **Dónde:** `internal/infra/remote/ssh.go:84-97`.
- **Corrección:**
  - pasar `-a -x -o ClearAllForwardings=yes -o ForwardAgent=no -o PermitLocalCommand=no`;
  - usar `ControlMaster=no` en la conexión de administrador;
  - variables de entorno con lista blanca;
  - añadir `ConnectTimeout=10` y `ServerAlive*`: con un servidor caído, la app se queda en «Comprobando…».

## BAJA

- **B1.** Fetch acepta hasta 4 GiB por objeto sin compararlo con el `Size` del índice (`frames.go:62-65`, `client.go:39`). Exigir el tamaño esperado y poner un tope total.
- **B2.** Carrera al romper un candado abandonado (`hub.sh:63-72`). Apartar el candado con `mv lock lock.stale.$$` antes de borrarlo.
- **B3.** El rollback y el «un solo uso» solo se garantizan frente a un servidor honesto. Documentarlo en `SERVIDOR.md` §2.5 y §13.3, y recomendar TTL cortos y la llave de acceso.
- **B4.** En Windows, `projectDest` permite salir de la raíz con `\` (`hub_objects.go:109-112`). Rechazar `\`, `:`, `..` y rutas absolutas, y comprobar con `filepath.Rel`.
- **B5.** No se comparan el modo ni la herramienta del índice con los de la carga (`hub_account_pull.go:106-147`). Exigir que coincidan, y meter el id de la entrega y `ExpiresAt` dentro de la capa interna.
- **B6.** `ValidHubDir` (`domain/hub.go:75-93`) se puede rodear con `//tmp/x`, `/./tmp/x`, `/private/tmp/x` o `~/.`, que es el home: purge haría `rm -rf $HOME`. Aplicar `path.Clean` antes, rechazar `.` y el home, y hacer `chmod || die`.
- **B7.** Faltan grupos equivalentes a root: docker, lxd, incus, libvirt y disk, además de doas.
- **B8.** Frases de paso:
  - rechazar una frase de entrega igual a la del espacio;
  - usar scrypt 2^20 para `key.age`;
  - exigir una fortaleza mínima, más allá de la longitud.

## Informativas que se van a hacer

- Derivar la llave del HMAC con HKDF sobre los bytes de la identidad, no sobre el texto bech32.
- Poner `restrict,pty` en `authorized_keys`.
- Borrar los paquetes descifrados del temporal también cuando hay un error o llega una señal.
- Añadir una capacidad `hub` en el contrato de herramientas: hoy una cuenta de agy da un error en «Conversaciones en tu servidor».

## Pruebas rápidas (pedido del usuario, en la misma tarea)

- Coste de scrypt bajo **solo en tests**, mediante `export_test.go` o `TestMain`, nunca con un flag ni una variable de entorno. Añadir un test que confirme que producción sigue en 2^18/2^20.
- `make test` sin `-race` y con `-p 3`, para que tarde menos de 1 minuto. `make test-full` lleva `-race` y `test-ssh`, y CI usa `test-full`.
- Candado de las pruebas SSH configurable: unos 1 s en lugar de 15 s.

## Bien hecho (no tocar)

- **SSH:** `--` delante del destino, validación del destino (`-oProxyCommand` es imposible) y `-i` con una ruta absoluta. Comillas simples, datos solo por stdin/stdout, `BatchMode` con `--json` y nunca `StrictHostKeyChecking=no`.
- **Contraseña de sudo:** va solo por stdin a `sudo -S`, y después se borra el búfer.
- **Cifrado:** el destinatario sale de la identidad local, nunca de `space.json`.
- **Índice:** MAC con rev y espacio, y control de `MaxRev`.
- **Objetos:** atados por su sha, comprobado antes de descifrar, con `.part` O_EXCL 0600.
- **Entregas:** sha comprobado antes de descifrar, scrypt con MaxWorkFactor 20, `take` y `untake` atómicos, y caducidad comprobada contra `ExpiresAt`, que está autenticado.
- **Respuestas del servidor:** todas con tope de tamaño. Ninguna ruta local sale de datos sin validar.
- **Secretos locales:** se escriben con `secretwrite`, con MkdirTemp 0700 y umask 077.
- **ConfirmGate:** `-y` nunca acepta una confirmación de peligro.
- **Salida:** textos saneados, y `--json` y los errores sin secretos.
- **Purge:** solo borra si existe `hub.json`.
