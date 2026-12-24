package main

// spaceHelp es la ayuda de `copysse space`.
const spaceHelp = `copysse space — tus workspaces en el servidor

Un workspace es un sitio con nombre donde van tus conversaciones, skills y cuentas. Con
frase, el servidor solo guarda datos cifrados y cada equipo lo abre una vez con ella; sin
cifrar no pide nada, pero lo lee cualquiera que entre en esa cuenta del servidor. push,
pull, ext push y ext pull usan el último usado, o el que digas con --space.

Uso:
  copysse space ls   [--items] [--server S] [--json]
      Los que hay, cómo van y cuáles están abiertos aquí. --items cuenta lo de dentro.
  copysse space new  NOMBRE (--encrypted | --plain) [--server S] [--passphrase-stdin]
                     [--accept plain_space] [--json]
      Lo crea y pasa a ser el que se usa. --encrypted pide una frase nueva: sin ella no se
      abre en otro equipo ni se puede recuperar. --plain es de peligro (--accept
      plain_space). El nombre: minúsculas, dígitos y «-», 32 como mucho.
  copysse space open NOMBRE [--server S] [--passphrase-stdin] [--json]
      Lo abre en este equipo con su frase y pasa a ser el que se usa. «personal» es el
      de quien ya usaba copysse antes de la v0.5.0.
  copysse space rm   NOMBRE [--dry-run] [--accept space_rm] [--server S] [--json]
      Lo borra ENTERO del servidor, para todos tus equipos (peligro). Lo que ya bajaste
      se queda como está.

Si un workspace que este equipo vio con frase sale ahora sin cifrar, no se usa
(space_downgrade): alguien pudo cambiarlo en el servidor.
Mismos códigos de salida que «copysse server help».
`

// looseHelp es la ayuda de `copysse loose`.
const looseHelp = `copysse loose — lo suelto: cosas subidas fuera de un workspace

Cada cosa va por su lado, con su propia frase o sin cifrar. De lo que lleva frase, en el
servidor solo se ve qué es, su nombre (--label), su fecha y su tamaño.

Uso:
  copysse push [ID...] --loose [--plain] [--label NOMBRE] [--passphrase-stdin]
               [-y] [--accept loose_plain] [--json]
  copysse push --account --loose [--ttl 24h] [--keep] [--label NOMBRE] [--passphrase-stdin]
               [--accept account_share] [--json]
  copysse ext push TIPO:NOMBRE... --loose [--plain] [--label NOMBRE] [--passphrase-stdin] ...
      Sin --plain se pide una frase, la misma para todo lo de esa subida; no se guarda.
      Una cuenta lleva siempre frase, caduca y se instala una sola vez.
  copysse pull l-ID [--cwd DIR] [-t H] [--account NOMBRE] [--replace] [--allow-plugin]
               [--passphrase-stdin] [--dry-run] [-y] [--accept IDS] [--json]
      Baja una, la abre con su frase y la instala, sea lo que sea.
  copysse loose ls [--server S] [--json]
  copysse loose rm ID... [--dry-run] [--accept loose_rm] [--server S] [--json]
      Las borra del servidor (peligro).

Mismos códigos de salida que «copysse server help».
`
