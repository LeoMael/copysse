package main

// serverHelp es la ayuda de `copysse server` (docs/SERVIDOR.md).
const serverHelp = `copysse server — tu servidor SSH propio, opcional (docs/SERVIDOR.md)

Uso:
  copysse server setup ADMIN@HOST [--user copysse] [--name NOMBRE] [--key RUTA] [--adopt]
                       [--hub-dir RUTA] [--default] [--passphrase-stdin] [-y] [--accept IDS] [--json]
      Recomendado. Conecta UNA vez con un usuario con sudo y crea un usuario Unix
      dedicado (copysse por defecto): sin contraseña, sin sudo, con tu llave ssh y el
      almacén ~/.copysse-hub (0700). Después registra el servidor como copysse@HOST:
      push, pull y las cuentas nunca usan al administrador. Es idempotente.
      La orden como root se muestra antes y se acepta con --accept server_setup.
      La contraseña de sudo se pide en la terminal o, con --passphrase-stdin, es la
      primera línea de la entrada estándar (después, la frase de tu espacio). Nunca
      va en la línea de órdenes. Si no hay llave ssh, ofrece crear
      ~/.ssh/copysse_ed25519 (confirmación create_key).
      Una cuenta que ya existe solo se repara si la creó copysse. Una ajena no se
      toca; --adopt la usa igual (peligro: --accept adopt_user) si no tiene
      contraseña ni forma de hacerse root. root, las del sistema y la del propio
      administrador nunca valen.
  copysse server add NOMBRE DESTINO [--hub-dir RUTA] [--identity LLAVE] [--default]
                       [--passphrase-stdin] [--json]
      Registra un servidor ya preparado (DESTINO es usuario@host o un alias de
      ~/.ssh/config), crea el almacén si no existe y crea o abre tu espacio personal.
  copysse server ls    [--accounts] [--server S] [--json]
      --accounts muestra el registro de entregas de cuenta (sin secretos).
  copysse server rm    NOMBRE [--purge] [-y] [--accept purge] [--json]
  copysse server check [NOMBRE] [-y] [--json]
      Revisa ssh, sistema, órdenes, espacio libre, que el usuario NO tenga sudo y los
      permisos del almacén (ofrece chmod; -y lo acepta).

  copysse push [ID...] [--all] [--project DIR] [--server S] [-t H] [--account NOMBRE]
               [--with-memory] [--dry-run] [-y] [--accept IDS] [--json]
      Sube cifradas las conversaciones que cambiaron. Si el servidor también cambió,
      lo tuyo se guarda como copia aparte (nunca se pisa nada).
  copysse pull [ID...] [--list] [--from AUTOR] [--all] [--project DIR] [--cwd DIR]
               [--server S] [-t H] [--account NOMBRE] [--dry-run] [-y] [--accept IDS] [--json]

  copysse push --account [--share-account --account NOMBRE] [-t H] [--mode token|creds]
               [--ttl 24h] [--keep] [--passphrase-stdin] [--accept account_share[,...]] [--json]
  copysse pull --account [--delivery ID] [-t H] [--passphrase-stdin] [--accept account_share] [--json]
      Lleva la sesión de una cuenta por el servidor: doble cifrado (tu espacio y una
      frase de entrega que nunca se guarda), un solo uso y caducidad (1h–168h, 24h por
      defecto). --keep la deja para varios equipos (--accept keep_delivery). Nunca va a
      un grupo. --account sin valor activa esto; --account NOMBRE elige la cuenta.

Con --json se imprime un solo objeto {"v":1,...} y nunca se pregunta: las frases van
con --passphrase-stdin. Códigos de salida: 0 hecho, 1 error, 2 uso, 3 falta
confirmación (el JSON trae preview y confirm), 5 sin conexión, 6 entorno incompleto,
7 servidor ocupado, 8 integridad, 130 cancelado.
`
