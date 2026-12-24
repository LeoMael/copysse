package main

// serverHelp es la ayuda de `copysse server` (docs/SERVIDOR.md).
const serverHelp = `copysse server — tu servidor SSH propio, opcional (docs/SERVIDOR.md)

Uso:
  copysse server setup ADMIN@HOST [--user copysse] [--name NOMBRE] [--key RUTA] [--adopt]
                       [--hub-dir RUTA] [--default] [--passphrase-stdin] [-y] [--accept IDS] [--json]
      Recomendado si puedes entrar como administrador (si no, con un usuario que ya
      tienes: copysse server add). Conecta UNA vez con un usuario con sudo y crea un
      usuario Unix dedicado (copysse por defecto): sin contraseña, sin sudo, con tu llave ssh y el
      almacén ~/.copysse-hub (0700). Después registra el servidor como copysse@HOST:
      push, pull y las cuentas nunca usan al administrador. Es idempotente.
      La orden como root se muestra antes y se acepta con --accept server_setup.
      La contraseña de sudo se pide en la terminal o, con --passphrase-stdin, es la
      primera línea de la entrada estándar. Nunca va en la línea de órdenes. Si no hay llave ssh, ofrece crear
      ~/.ssh/copysse_ed25519 (confirmación create_key).
      Una cuenta que ya existe solo se repara si la creó copysse. Una ajena no se
      toca; --adopt la usa igual (peligro: --accept adopt_user) si no tiene
      contraseña ni forma de hacerse root. root, las del sistema y la del propio
      administrador nunca valen.
  copysse server setup ADMIN@HOST --team EQUIPO [--member NOMBRE] [--member-key RUTA.pub]
                       [--remove-member NOMBRE] [--max-store TAMAÑO] [--key RUTA] [--name NOMBRE]
                       [--accept server_setup] [--json]
      Prepara el usuario de un grupo, copysse-EQUIPO: cada miembro entra con su llave
      limitada a la puerta del grupo (solo el almacén de ese grupo: sin shell, pty ni
      reenvíos). Sin --member-key añade la llave de este equipo y registra el servidor;
      con --member-key, la de otra persona (que después hace «server add … --team»);
      --remove-member quita su llave, corta sus sesiones abiertas y, si este equipo
      tiene la llave del grupo, lo quita de la lista de miembros. Cambiar la llave de
      alguien también corta sus sesiones. --max-store es el tope del almacén del
      grupo (10G, 500M…; 0 = sin tope; por defecto el que tenga o 10G); además, cada
      subida deja 1 GiB libre en el disco. Nunca con --adopt.
  copysse server setup ADMIN@HOST --team EQUIPO --list-members [--json]
      Lista las llaves del grupo (los nombres que usa --remove-member) y su tope, sin
      cambiar nada: las lee el propio usuario del grupo.
  copysse server add NOMBRE DESTINO [--identity LLAVE | --password-stdin] [--port N] [--host-key SHA256:…]
                       [--hub-dir RUTA] [--team EQUIPO] [--default] [--passphrase-stdin] [--json]
      Conecta con un servidor y lo recuerda, como cualquier cliente ssh: DESTINO es
      usuario@host o un alias de ~/.ssh/config. No crea nada en él. En la terminal, si
      hace falta la contraseña la pide ssh; --password-stdin la lee de la entrada
      estándar (nunca se guarda ni va en la línea de órdenes). La huella de un servidor
      nuevo la aceptas tú: con --json, el error host_key_unknown la trae y se repite con
      --host-key. Con --team registra el usuario de ese grupo (copysse-EQUIPO@host):
      después, «copysse team join EQUIPO». Con --passphrase-stdin, además, crea o abre tu
      workspace «personal» con esa frase, como la v0.4.
  copysse server use   NOMBRE [--no-connect] [--default | --no-default] [--password-stdin]
                       [--host-key SHA256:…] [--json]
      Conecta con un servidor de la lista y lo deja como el último usado, que es el que
      se usa sin --server. --default lo fija (gana al último usado) y --no-default quita
      esa marca.
  copysse server disconnect [NOMBRE] [--json]
      Cierra la conexión y lo deja en la lista. No borra nada.
  copysse server forget NOMBRE [--keys keep|remove] [-y] [--json]
      Lo quita de este equipo sin tocar el servidor. Las llaves de sus workspaces se
      conservan aquí salvo que digas --keys remove.
  copysse server install-key NOMBRE [--key RUTA] [--password-stdin] [-y] [--accept IDS] [--json]
      «No volver a pedir la contraseña»: añade una llave de este equipo al usuario del
      servidor, como ssh-copy-id, y comprueba que se entra solo con ella. Sin ninguna
      llave, crea ~/.ssh/copysse_ed25519 (confirmaciones install_key y create_key).
  copysse server keys [--json]
      Las llaves ssh de ~/.ssh (de las privadas solo se lee la cabecera).
  copysse server ssh-hosts [--json]
      Los alias de ~/.ssh/config, con a dónde lleva cada uno. No conecta.
  copysse server ls    [--accounts] [--server S] [--json]
      --accounts muestra el registro de entregas de cuenta (lo mismo que server account ls).
  copysse server summary [--server S] [--json]
      El resumen: workspaces, lo suelto, cuentas subidas, lo que hay abierto allí, los
      grupos y el estado del servidor. Lo que no se pueda mirar va en errors.
  copysse server show  [--server S] [--space W | --team EQUIPO] [--versions ID] [--json]
      Lo que hay en el servidor, sin cambiar nada: «Trabajando allí» (los traspasos de
      este equipo, también los que se trajeron y se quedaron) y «Guardado allí» (las
      conversaciones subidas a cada workspace y a cada grupo, con su fecha, autor, tamaño
      y estado respecto a este equipo), las cuentas y las skills subidas y lo suelto. Lo que no se
      puede leer lo dice en su bloque. --versions enseña las versiones guardadas de una
      conversación.
  copysse server chat show ID[@N] [--server S] [--space W | --team EQUIPO] [--from N] [--limit N] [--json]
      Lee una conversación guardada en el servidor, por páginas, como session show (con
      @N, otra versión guardada; las da server show --versions). Se baja y se descifra en
      una carpeta temporal 0700 de este equipo que se borra siempre: no se instala nada.
  copysse server chat rm ID... [--server S] [--space W | --team EQUIPO] [--dry-run]
                       [-y] [--accept server_chat_rm] [--json]
      Borra esas conversaciones DEL SERVIDOR, con todas sus versiones; nunca las de
      este equipo, que pasan a «Solo aquí» y se pueden volver a subir. Es irreversible.
      ID vale entero, por su principio (8 letras o más) o como HERRAMIENTA:ID. Va en dos
      pasos: --dry-run (o sin --accept, código 3) enseña lo que se borra, con la
      referencia HERRAMIENTA:ID@VERSIÓN de cada una (preview.stored[].ref), y con esas
      referencias y --accept server_chat_rm (peligro) se borra. Si en medio otro equipo
      subió o borró alguna, no se borra nada (chat_changed); sin la versión, --accept no
      vale. No borra una que tenga un traspaso ni, en un grupo, la que no subiste desde
      este equipo. Quien ya la bajó la conserva.
  copysse server run ID[@N] [--server S] [--space W] [--project DIR | --no-project] [-t H]
                     [--account NOMBRE] [--remote-account C] [--auth auto|none|login|token]
                     [--replace] [--install-copysse] [--dry-run] [-y] [--accept IDS] [--json]
      Usa en el servidor una conversación guardada en él: arranca allí el agente, en tmux.
      Este equipo la baja y la abre (el servidor sigue sin la llave del workspace) y la
      manda con el proyecto de --project (por defecto la carpeta actual), que tiene que ser
      el suyo; con --no-project, trabaja en una carpeta propia que al volver queda en
      ~/copysse-work. ID vale como en chat show, o l-ID de algo suelto (con su frase).
      --auth login: no se manda ninguna cuenta y la inicias allí. Confirmación server_run;
      mandar la llave (token) es de peligro. Se ve, se para y se trae como un traspaso
      («copysse handoff status» y «handoff back»); al traerla, la versión nueva se guarda
      también en su workspace.
  copysse server sessions [--all] [--server S] [--json]
      Lo que hay abierto en el servidor con el usuario de copysse: los traspasos, los
      pasara el equipo que los pasara, las conversaciones abiertas (con --all, también
      las cerradas) y los claude o codex que no arrancó copysse. Solo lee. Se lo
      pregunta al copysse de allí: si falta o es antiguo, dice cómo ponerlo al día.
  copysse server session attach ID [--print] [--server S] [--json]
      Entra en la sesión de un traspaso (está en tmux). --print solo enseña la orden.
  copysse server session stop ID [--server S] [-y] [--accept server_stop] [--json]
      ID es un traspaso (h-…), una conversación abierta (su id o, si está en varias
      cuentas, HERRAMIENTA:CUENTA:ID) o un proceso. Un traspaso de
      este equipo se cierra como con «handoff back --stop» (-y). El de otro equipo o un
      agente que no arrancó copysse es de peligro (--accept server_stop), y entonces el
      proceso se nombra con su referencia HERRAMIENTA:PID@INICIO (la da server
      sessions): si ya no es el mismo, no se para nada (process_changed). Se le pide que
      termine; nunca se mata.
  copysse server session rm ID [--server S] [--dry-run] [-y] [--json]
      Manda una conversación del servidor a la papelera de allí (30 días). Ni las
      abiertas ni las traspasadas. ID, como en stop (HERRAMIENTA:CUENTA:ID).
  copysse server account ls [--space W] [--server S] [--json]
  copysse server account rm ID [--space W] [--server S] [--dry-run] [-y] [--json]
      Las cuentas subidas (entregas) y borrar una: su archivo cifrado y su línea del
      registro. La cuenta de cada equipo no se toca.
  copysse server rm    NOMBRE [--purge] [-y] [--accept purge] [--json]
      Lo quita y borra siempre las llaves de sus workspaces de este equipo (para
      conservarlas, server forget).
      Con el servidor de un grupo es salir del grupo en este equipo: se borran su
      registro y la llave del grupo (las conversaciones ya traídas se quedan) y tu
      llave ssh sigue en el servidor hasta que la quite el administrador. --purge
      no vale para un grupo.
  copysse server key   [--dedicated | --create | --key RUTA] [-y] [--json]
      Muestra la llave pública ssh que usaría copysse en este equipo (la misma que
      busca server setup: --key, ~/.ssh/copysse_ed25519 o la de ssh por defecto). Es
      la que un miembro pasa al administrador del grupo. --create crea
      ~/.ssh/copysse_ed25519 si no hay ninguna (confirmación create_key).
      --dedicated usa siempre ~/.ssh/copysse_ed25519, aunque haya otras (id_ed25519…),
      y la crea si falta (create_key).
  copysse server check [NOMBRE] [--install-copysse] [-y] [--json]
      Revisa ssh, sistema, órdenes, espacio libre, que el usuario NO tenga sudo, si el
      copysse de allí es más antiguo que el de aquí y los permisos del almacén (ofrece
      chmod; -y lo acepta). --install-copysse sube este copysse a ~/.local/bin del
      servidor si falta, es más antiguo o no se puede saber, y el sistema y la
      arquitectura coinciden (confirmación install_copysse). El de antes queda en
      copysse.prev y vuelve solo si el nuevo no arranca allí. Uno que dice ser igual o
      más nuevo, pero no se comporta como tal (le faltan correcciones de seguridad), se
      puede cambiar con --accept reinstall_copysse (peligro).

  copysse push [ID...] [--all] [--project DIR] [--space W | --team EQUIPO | --loose]
               [--server S] [-t H] [--account NOMBRE] [--with-memory] [--dry-run] [-y] [--accept IDS] [--json]
      Sube las conversaciones que cambiaron al workspace que digas o al último usado
      (mira «copysse space help»), cifradas si va con frase. --loose las sube sueltas,
      cada una por su lado (mira «copysse loose help»). La primera subida desde este
      equipo a un workspace sin cifrar pide --accept plain_space. Si el servidor también cambió,
      lo tuyo se guarda como copia aparte (nunca se pisa nada). Con --team van al
      grupo: antes verás cada una con su primer mensaje y sus posibles secretos (el
      tipo, nunca el valor). Las que aún no están en el grupo y no nombras por su ID
      necesitan --accept team_new, también si su id ya lo usa otra persona del
      grupo. copysse tapa en los registros lo que reconoce de tus instrucciones del
      agente (CLAUDE.md, AGENTS.md), la memoria y los datos de tu cuenta; las dos
      primeras solo van con --with-memory y --accept team_memory.
  copysse pull [ID...] [--list [--remote | --local]] [--from AUTOR] [--all] [--project DIR] [--cwd DIR]
               [--space W | --team EQUIPO] [--server S] [-t H] [--account NOMBRE] [--dry-run] [-y]
               [--accept IDS] [--json]
      De un workspace sin cifrar avisa (plain_unverified): nada prueba quién lo dejó.
      Con un id l-… baja algo suelto. --list no baja nada; con --remote enseña solo lo que está de verdad en el
      servidor y con --local solo lo que falta subir.
      Una conversación que no subió este equipo se sigue como rama tuya: pull da
      la orden de rama de la herramienta, no la de reanudar. --from filtra por el
      autor declarado: no es una firma ni autentica a nadie.

  copysse push --account [--share-account --account NOMBRE] [-t H] [--mode token|creds]
               [--ttl 24h] [--keep] [--no-delivery-passphrase] [--passphrase-stdin]
               [--accept account_share[,...]] [--json]
  copysse pull --account [--delivery ID] [--no-delivery-passphrase] [-t H] [--passphrase-stdin]
               [--accept account_share[,...]] [--json]
      Con --space W va a ese workspace. En uno sin cifrar, y con --loose, la única capa
      es la frase de entrega, que es obligatoria.
      Lleva la sesión de una cuenta por el servidor: doble cifrado (tu workspace y una
      frase de entrega que nunca se guarda), un solo uso y caducidad (1h–168h, 24h por
      defecto). --keep la deja para varios equipos (--accept keep_delivery). Nunca va a
      un grupo. --account sin valor activa esto; --account NOMBRE elige la cuenta.
      --no-delivery-passphrase la sube sin frase de entrega, cifrada solo con la llave
      de tu workspace (--accept no_delivery_passphrase; con --keep, también
      keep_no_passphrase). Para instalar una así, pull la pide por su id:
      --delivery ID --no-delivery-passphrase (--accept unverified_delivery: nada prueba
      quién la dejó). Una sin frase nunca se elige sola ni se acepta sin decirlo.

Con --json se imprime un solo objeto {"v":1,...} y nunca se pregunta: las frases van
con --passphrase-stdin. Códigos de salida: 0 hecho, 1 error, 2 uso, 3 falta
confirmación (el JSON trae preview y confirm), 5 sin conexión, 6 entorno incompleto,
7 servidor ocupado, 8 integridad, 130 cancelado.
`

// teamHelp es la ayuda de `copysse team` (docs/SERVIDOR.md §4 y §7).
const teamHelp = `copysse team — grupos en tu servidor: pasarse conversaciones entre personas

Cada grupo vive en su propio usuario del servidor (copysse-EQUIPO), que prepara el
administrador con «copysse server setup ADMIN@HOST --team EQUIPO»; los demás miembros lo
registran con «copysse server add NOMBRE copysse-EQUIPO@HOST --team EQUIPO». Quien tiene
la frase del grupo lee todo el grupo; el autor de cada subida es declarado, no una firma.

Uso:
  copysse team init EQUIPO [--server S] [--name TU_NOMBRE] [--passphrase-stdin]
                    [--accept team_share] [--json]
      Crea el grupo (frase nueva) y te une a él.
  copysse team join EQUIPO [--server S] [--name TU_NOMBRE] [--passphrase-stdin]
                    [--accept team_share] [--json]
      Te une a un grupo que ya existe con su frase.
  copysse team ls   [--server S] [--json]
  copysse team repair EQUIPO [--server S] --accept team_repair [--json]
      Si el índice del grupo no se puede leer (otro miembro confirmó uno roto),
      confirma uno vacío encima: cada miembro vuelve a subir sus conversaciones.

Las dos primeras piden una vez la confirmación de peligro team_share: las personas del
grupo podrán leer las conversaciones completas, incluidas las salidas de comandos y los
archivos que el agente leyó. Sin ella, «copysse push --team» no sube nada.
Una cuenta (push --account) nunca va a un grupo.

Mismos códigos de salida que «copysse server help».
`
