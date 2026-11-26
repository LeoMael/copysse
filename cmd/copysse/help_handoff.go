package main

// handoffHelp es la ayuda de `copysse handoff` (docs/SERVIDOR.md §5 y §7).
const handoffHelp = `copysse handoff — pasar el trabajo a tu servidor y traerlo de vuelta (docs/SERVIDOR.md §5)

Uso:
  copysse handoff SERVIDOR [ID] [--project DIR] [-t H] [--account C] [--remote-account C]
                  [--auth auto|none|token] [--snapshot git|rsync] [--with-file RUTA]...
                  [--replace] [--install-copysse] [--dry-run] [-y] [--accept IDS] [--json]
      Con la conversación cerrada aquí (sin ID, la más reciente del proyecto), revisa
      el servidor, hace una foto del proyecto (con git, un commit temporal con lo que
      no tiene commit y los archivos sin seguimiento, nunca los ignorados ni tu índice
      o tu rama; con rsync, el árbol entero salvo .git), la manda con la conversación
      por la entrada estándar de un solo ssh y el agente sigue allí en tmux
      (socket «copysse»). Los archivos con secretos (.env…) solo van con --with-file
      (peligro: --accept with_file) y quedan allí con 0600.
      --auth: auto (la sesión de allí; si no tiene, tu llave de acceso si hay una
      guardada; si no, ninguna), none o token. «Copiar mi sesión» no viaja nunca en
      un traspaso. Mientras dure, el código, la conversación y la llave están en claro
      en el servidor: tiene que ser de confianza.
      --replace reemplaza un traspaso del mismo proyecto que siga allí (peligro:
      --accept replace). --install-copysse sube este copysse a ~/.local/bin si el
      servidor no lo tiene y es del mismo sistema y arquitectura.
  copysse handoff status [SERVIDOR] [--project DIR | --all] [--json]
      Si el agente sigue en marcha, cuántos archivos cambió y la orden para verlo.
  copysse handoff back [SERVIDOR] [--id ID] [--project DIR] [--stop] [--keep-remote]
                  [--keep-auth] [-y] [--json]
      Trae los cambios y la conversación. Lo de aquí se conserva: antes queda en
      refs/copysse/antes-de-volver/ID, la historia del servidor en la rama
      copysse/vuelta-ID y los cambios sin commit; si los dos lados tocaron lo mismo,
      quedan las marcas de conflicto (código 4). Si la conversación también cambió
      aquí, lo de aquí sigue como rama. --stop cierra el agente si sigue en marcha
      cuando lleva un rato sin actividad. Después, el servidor queda sin carpeta,
      sin conversación y sin llave, salvo --keep-remote o --keep-auth.

Códigos: 0 hecho, 2 uso, 3 falta confirmación, 4 conflictos, 5 sin conexión,
6 entorno del servidor incompleto, 7 traspaso ya en marcha o agente trabajando.
`
