package main

// handoffHelp es la ayuda de `copysse handoff` (docs/SERVIDOR.md §5 y §7).
const handoffHelp = `copysse handoff — pasar el trabajo a tu servidor y traerlo de vuelta (docs/SERVIDOR.md §5)

Uso:
  copysse handoff SERVIDOR [ID] [--project DIR] [-t H] [--account C] [--remote-account C]
                  [--auth auto|none|token] [--snapshot git|rsync] [--history]
                  [--with-file RUTA]... [--replace] [--install-copysse] [--dry-run] [-y]
                  [--accept IDS] [--json]
      Con la conversación cerrada aquí (sin ID, la más reciente del proyecto), revisa
      el servidor, hace una foto del proyecto (con git, un commit temporal sin
      historia con el estado de ahora, lo que no tiene commit y los archivos sin
      seguimiento, nunca los ignorados ni tu índice o tu rama; --history lleva
      también la historia de la rama; con rsync, el árbol entero salvo .git y lo
      ignorado), la manda con la conversación por la entrada estándar de un solo
      ssh y el agente sigue allí en tmux (socket «copysse»). Los archivos que suelen
      llevar secretos (.env, llaves, credenciales…) solo van con --with-file
      (peligro: --accept with_file), quedan allí con 0600 y no vuelven. Un
      repositorio con filtros de cifrado (git-crypt…) no se puede llevar; los
      archivos de git LFS sin cambios van como puntero. La vista previa (y --json, en
      preview.handoff.ignored) dice cuáles no viajan.
      --auth: auto (la sesión de allí; si no tiene, tu llave de acceso si hay una
      guardada; si no, ninguna), none o token. Mandar la llave es de peligro
      (--accept handoff_token): mientras dure, lo que ejecute el agente allí puede
      leerla. «Copiar mi sesión» no viaja nunca en un traspaso. Mientras dure, el
      código, la conversación y la llave están en claro en el servidor: tiene que
      ser de confianza.
      El agente corre como el usuario con el que entras y puede leer todo lo suyo. Si
      ese usuario no es uno dedicado («copysse server setup»; lo dice una marca en el
      servidor, no su nombre, y si no se sabe cuenta como no dedicado), la vista previa
      avisa (preview.handoff.shared_user y el aviso handoff_shared_user) y se confirma
      aparte, de forma normal (-y o --accept handoff_shared_user). Que pueda hacerse
      root sigue siendo un aviso de peligro.
      --replace reemplaza un traspaso del mismo proyecto que siga allí (peligro:
      --accept replace). Hace falta allí un copysse 0.3.1 o posterior (código 6 si
      no): --install-copysse sube este a ~/.local/bin si falta, es más antiguo o no se
      puede saber, y el sistema y la arquitectura coinciden (confirmación
      install_copysse). Uno que dice ser igual o más nuevo, pero no se comporta como
      tal (le faltan correcciones de seguridad), se cambia con --accept
      reinstall_copysse (peligro).
  copysse handoff status [SERVIDOR] [--project DIR | --all] [--json]
      Si el agente sigue en marcha, cuántos archivos cambió y la orden para verlo.
  copysse handoff back [SERVIDOR] [--id ID] [--project DIR] [--stop] [--keep-remote]
                  [--keep-auth] [-y] [--accept IDS] [--json]
      Trae los cambios y la conversación. Lo de aquí se conserva: antes queda en
      refs/copysse/antes-de-volver/ID/N (N, la vuelta), lo escrito en
      refs/copysse/escrito/ID/N (git diff --stat de una a otra lo enseña todo), la
      historia del servidor en la rama copysse/vuelta-ID y los cambios sin commit; si
      los dos lados tocaron lo mismo, quedan las marcas de conflicto (código 4). Si
      la conversación también cambió aquí, lo de aquí sigue como rama. Lo que trae el
      servidor y aquí está ignorado, es un .gitignore, suele llevar secretos, es un
      enlace o un submódulo no se escribe: queda en la rama copysse/vuelta-ID (con
      --snapshot rsync, en una carpeta de copysse fuera del proyecto). Solo vuelve
      la conversación del traspaso; si su memoria trae algo nuevo, se pregunta
      aparte (peligro: --accept memory; si no, vuelve todo lo demás). --stop
      cierra el agente si sigue en marcha cuando lleva un rato sin actividad.
      Después, el servidor queda sin carpeta, sin conversación y sin llave. Con
      --keep-remote se queda como está y el traspaso sigue en «handoff status»:
      otro «handoff back» trae lo nuevo (desde lo ya traído) y lo limpia.
      --keep-auth deja tu llave instalada en la cuenta de allí (peligro:
      --accept keep_auth); si esa limpieza se queda a medias, repetirla la deja
      también, sin volver a preguntar.

Códigos: 0 hecho, 2 uso, 3 falta confirmación, 4 conflictos, 5 sin conexión,
6 entorno del servidor incompleto, 7 traspaso ya en marcha o agente trabajando (si
además falta algo en el servidor, 6).
`
