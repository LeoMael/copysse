# Revisión final v0.4.0 (dev-0.4.0) — lo posterior a la segunda revisión

Árbol de las 11:33 (internal/ y cmd/ idénticos al repositorio a las 11:49). El repositorio no se tocó.

## Veredicto
**Nada bloquea publicar la v0.4.0.** 0 altos. 1 medio (F1) que conviene corregir antes: son ~4 líneas. Lo demás, bajo.

## F1. Media. El barrido al arrancar borra carpetas del usuario que solo se parecen a las de copysse
internal/compose/hub.go:137 (prefijos) + internal/infra/scratch/scratch.go:130 (sin candado: basta 1 h sin cambios).
- Escenario: `mkdir /tmp/copysse-ext-mi-copia` con archivos propios; una hora después, cualquier orden (hasta `copysse version`) o abrir la app la borra entera y sin decirlo. v0.3.1 solo barría copysse-hub-*; ahora también copysse-ext-, copysse-import- y copysse-ignorados-. Lo mismo para una carpeta de un copysse v0.3.1/00b641d VIVO que espere más de 1 h una respuesta (su operación falla; sin pérdida), y para lo que esté en un disco sin flock.
- PoC (TMPDIR propio, fechas de hace 2 h): `copysse version` borró copysse-ext-mi-copia/, copysse-import-viejo/ y copysse-hub-notas/. El enlace y el archivo suelto con esos prefijos no se tocaron.
- Corrección: sin candado, exigir la forma de os.MkdirTemp (prefijo + solo cifras, permisos 0700; y «copysse-ext-import-» como prefijo propio) y subir el plazo a 24 h para los prefijos nuevos. Prueba: carpeta con nombre no numérico no se barre.

## Bajos (solo listado)
- F2 internal/infra/secretname/secretname.go:50: `.env.sh`, `.env.js`, `id_rsa.py` y `secrets.sh` ya no cuentan por su nombre y el buscador no ve `password = "x"`, `DB_PASS=x`, `PASSWORD=x`, `secret:'x'`, `Bearer eyJ…` ni `postgres://u:p@h` (PoC TestRevSecrets: 6 casos salen sin aviso; antes los paraba el nombre). No es regresión frente a v0.3.1 (no miraba nada). Corrección: `.env*` e `id_*` nunca son «documentación», y mirar `(pass|secret|token)… =` con valor entre comillas en archivos de nombre sensible.
- F3 internal/infra/secretscan/examples.go:21: `x{8,}` o `[-_]your[-_]` en cualquier punto de un token con forma lo da por ejemplo, y los rellenos aceptan letras sin límite (`API_TOKEN=example-kjhgfdsapoiuytrewq`). PoC. Exigir que el relleno sea la mayor parte del token y acotar el largo.
- F4 internal/app/servers_version.go:40: una compilación de después de una previa (`v0.4.0-rc2-3-gabc`, `-rc2-dirty`, `-RC2`, `-rc20261201`) frente a `rc1` es unknown, no newer: se sube encima con confirmación normal. PoC TestRevVer. N9 cerrado para previas exactas.
- F5 device: con nombre de red de fábrica («fedora»), quien venga de v0.3.1 sin grupo deja de reconocer como suyo lo declarado «fedora» (solo se usa en grupos; con grupo consta en Known y entra de alias). Solo estético. Sin PoC.
- F6 internal/infra/sys/proctree_unix.go:48: mata por pid; entre que exec recoge el proceso y deja de atender a ctx hay microsegundos en que el pid podría reutilizarse. `os.Process.Kill` (pidfd) para la raíz. Sin PoC.
- F7 internal/desktop/api.go:44: Shutdown espera sin tope; una operación protegida colgada (disco de red) deja la app sin cerrarse ante SIGTERM. Sin PoC.
- F8 pruebas: TestSignalsCleanTemp falla en cadena si la batería se lanza con nohup (SIGHUP ignorado) y su limpieza llama dos veces a Wait (DATA RACE solo en la prueba y solo si falla); con un TMPDIR largo (> ~100) fallan TestHandoffSharedUser, TestTmux* y TestAuthRevokeHelpAndUsage. No es del producto.
- F9 ext export con uso incorrecto (--with-files de algo no elegido) sale con código 1 sin --json, no 2.
- F10 «Presentación de marca Copysse IA.png» está en la raíz sin seguir: cuidado con `git add -A`.

## Lo mirado y bien
- scratch: candado por carpeta, 8 procesos creando/leyendo/barriendo a la vez 8 s con SIGKILL repetidos: ninguna carpeta viva perdida, 0 restos. Otro usuario, enlaces y archivos: no se tocan. Crear frente a barrer: cerrado (reintento con Holds).
- ssh -O stop: probado con sshd real: una orden larga por el maestro acaba bien, las nuevas reconectan, 40/40 con stop concurrente. Solo sockets de ControlDir; el ControlMaster del usuario y attach (ControlPath=none) no se tocan.
- Cancelar: solo descendientes del programa (ni grupo ni sesión), ssh con KeepChildren; parar por pid comprueba inicio, herramienta y que no sea de un traspaso. El servidor tmux se queda fuera al cambiar de padre.
- Hipótesis descartada: signal.NotifyContext con lista vacía no puede darse (Go solo da por ignoradas SIGHUP y SIGINT).
- Lectura con 4 lectores y buffer reutilizado: 60 conversaciones con líneas de 0 B a 3 MB, CRLF, blancas y sin salto final: nada cruzado. wholeLines/addStream correctos (lo que se recorta durante la lectura es error, no un paquete malo).
- hub.Commit y Pack esperan a sus gorutinas; Graph.Close acotado a 10 s + 2 s; answerLimit, recarga y pánicos, bien.
- N1 cerrado (100×2 MB: 25,3 s → 5,6 s). N2 y N7 cerrados: ~40 variantes (clave escapada, tabuladores, anclas, etiquetas, duplicadas, CR/LS, comilla sola, flujo, carpeta con ZWJ/punto/mayúsculas): ninguna evasión; los falsos positivos desaparecen. N3 cerrado (export dice «NO está completo»; --with-files por archivo o skill, con confirmación de peligro y código 3 sin --accept). N4 cerrado para equipos nuevos. N5, N6 y N8 cerrados (lectura del código y pruebas del repositorio); de N10, cerrados ESRCH, fechas entre discos, traspaso ilegible y `seen`; devolver una «dañada» desde la app no lo comprobé. N9: ver F4.
- ext pull: runs_code y ext_plugin son Danger (lectura del código y pruebas del repositorio).
- HubState.Update/MergeSync: 6 procesos × 60 escrituras con borrados: 246/246 bases y MaxRev correctos. No se baja nunca MaxRev. Con v0.3.1 a la vez sigue habiendo la carrera de siempre (no coge el candado).

## Batería
go vet 0 (y GOOS=windows, darwin; -tags desktop; -tags sshit), archcheck -strict 0, gofmt 0. go test -p 2 ./cmd/... ./internal/...: 48 ok, 0 fallos. -race: scratch, lockfile, sys, remote, hub, handoff, hubstate, trash, extstore, extkit, bundle, fsx, device, secretscan, tools, desktop, compose, app, domain y cmd/copysse (×3), ok (la primera pasada falló solo por mi TMPDIR largo y nohup, F8). sshit: 20 pruebas ok, 0 saltadas, con binarios v0.3.1 y 7a6048d (143 s). Temporales antes/después: TMPDIR 0/0, /tmp copysse-* y cps-* 2/2, contenedores 9/9, ssh 0/0.
No probado: Windows/macOS de verdad, ventana de Wails, vitest, NFS.
