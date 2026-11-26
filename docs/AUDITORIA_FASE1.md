# Auditoría de seguridad: fase 1 del servidor propio

Fecha: 2026-11-25. Commit auditado: `15c0bc4`. La auditoría fue independiente: primero se revisó el código y solo después se comparó con `docs/SERVIDOR.md`.
**Estado (2026-11-26): A1, M1, M2 y B1-B8 CORREGIDOS**, con una revisión independiente de las correcciones. Las reservas de severidad baja R1-R10 de la revisión, también corregidas.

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

## Revisión de las correcciones (2026-11-26)

Las correcciones las revisó un agente independiente que solo leyó el código y ejecutó pruebas locales. `make test-full` (con `-race` y las 12 pruebas SSH, entre ellas `setup_race` y `setup_accounts`) pasa entero en 1 min 41 s.

| Hallazgo | Estado |
|---|---|
| A1 | Cerrado. Root ya no escribe, crea, cambia permisos ni cambia de dueño nada dentro del home. Lo de dentro lo hace `setup_user.sh` como el usuario, y root solo comprueba, sin seguir enlaces. |
| M1 | Cerrado, con las reservas R2 y R3. |
| M2 | Cerrado, con la reserva funcional R6. |
| B1, B2, B5, HKDF, `restrict,pty`, capacidad `hub` | Cerrados. |
| B3 | Documentado en `SERVIDOR.md` §2.5 y §13.3. |
| B4 | Cerrado, con la reserva funcional R7. |
| B6 | Cerrado, con la reserva R10. |
| B7 | Cerrado, con la reserva R4. |
| B8 | Cerrado, con la reserva R9. |
| Temporal | Cerrado, con la reserva R8. |

Los ganchos de prueba (`secret.CheapScryptForTests` y `compose.lockWait`) no se pueden activar en un binario de producción.

**Límite:** no se ha demostrado que `setup_race` falle con el `setup.sh` anterior, porque el contraste se bloqueó en el entorno. Que el script anterior era vulnerable lo demostró esta auditoría por su cuenta.

### Reservas de la revisión (todas de severidad baja, sin escalada): CORREGIDAS el 2026-11-26

Todas cerradas. `make test-full` pasa entero en 2 min 22 s, con la prueba SSH nueva `setup_limits`. El detalle está en `SERVIDOR.md` §10, §14 y §15. La decisión de R6 fue dejar pasar los perfiles y la configuración de AWS y gcloud, pero nunca un nombre con SECRET, TOKEN, PASSWORD o ACCESS_KEY, porque son también las llaves de Claude Code con Bedrock. R5 se contrastó con el script anterior, que perdió 35 llaves en 20 rondas.

- **R1.** `setup.sh` lee sin límite lo que escribe el proceso del usuario. Otro proceso del mismo uid puede llenarlo o colgarlo vía `/proc/<pid>/fd/1`, lo que es solo una denegación de servicio. Hay que limitar la lectura a unos bytes, pasar el código de salida por otro canal y aplicar un `timeout`.
- **R2.** Con `--adopt`, la marca GECOS se pone antes de terminar, y si algo falla después la cuenta queda marcada. Además, una cuenta marcada se salta `haspass` y `privileged`, y con el `chfn` de util-linux un usuario puede marcarse a sí mismo. Hay que marcar al final, y no saltarse las comprobaciones de contraseña ni de privilegios por la marca.
- **R3.** La comprobación de sudo no falla de forma segura: si `sudo -l -U` no puede evaluar las reglas (LDAP o SSSD caídos), la cuenta pasa por no privilegiada. Hay que usar `LC_ALL=C` y tratarla como privilegiada salvo una respuesta clara.
- **R4.** Si la cuenta sigue pudiendo hacerse root después de repararla (por su grupo primario o por una regla de sudoers o de doas que la nombra), solo se avisa. Debe ser un error. Faltan además `microk8s`, `kmem`, `shadow` y `staff`.
- **R5.** Dos `server setup` a la vez pueden perder una llave de `authorized_keys`, porque comparten el temporal. Hay que poner un candado y un temporal con `$$`.
- **R6.** La lista blanca de entorno rompe los ProxyCommand que dependen del entorno (AWS SSM, gcloud IAP, `https_proxy`…). Hay que añadir las variables de proxy y documentarlo.
- **R7.** Una subcarpeta rechazada aborta todo el `pull` del proyecto. Debe saltarse ese chat con un aviso.
- **R8.** Quedan paquetes en claro en el temporal con SIGKILL, SIGQUIT o SIGPIPE en la CLI, y con SIGTERM en la app de escritorio. Hay que barrer los `copysse-hub-*` antiguos al arrancar y capturar las señales también en la app.
- **R9.** La regla de fortaleza acepta frases de diccionario («password1234»). Hay que añadir una lista corta de frases prohibidas o exigir varias palabras. Aparte: scrypt 2^20 pide 1 GiB de RAM.
- **R10.** `--hub-dir .ssh` es válido, y después `purge` borraría `~/.ssh`. En un servidor macOS, la comprobación de `/tmp` distingue mayúsculas.
