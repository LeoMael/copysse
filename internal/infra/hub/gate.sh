# copysse: la puerta de un grupo (docs/SERVIDOR.md §14). Es la orden forzada
# de la llave de cada miembro en ~/.ssh/authorized_keys del usuario del grupo
# (copysse-<grupo>):
#   restrict,command="/bin/sh .copysse-gate/gate.sh GRUPO ALMACÉN" <llave> copysse:<miembro>
# sshd la ejecuta, desde la carpeta del usuario, en lugar de lo que pida el
# miembro, que llega en SSH_ORIGINAL_COMMAND; restrict ya quita la pty, todos
# los reenvíos (puertos, agente, X11) y ~/.ssh/rc. Lo mismo vale para sftp,
# scp o cualquier subsistema: también pasan por aquí.
#
# Solo deja pasar «hub ORDEN ARGUMENTOS» con las órdenes del almacén de ESTE
# grupo y cada argumento con su número y su forma; nunca borrar el almacén,
# ni las entregas de cuenta, ni otro espacio. Lo del miembro nunca se evalúa:
# solo se parte en palabras, sin comodines, después de comprobar que no trae
# más que minúsculas, dígitos, espacios, '.', '_' y '-'. Después ejecuta el
# hub.sh instalado junto a esta puerta (nunca uno que mande el miembro) con
# un entorno limpio, y hub.sh vuelve a validarlo todo (COPYSSE_GATE).
set -u
set -f
umask 077
# Las variables LC_* pueden llegar del miembro (AcceptEnv de muchos sshd):
# con C, los patrones casan byte a byte. La comprobación de lo que manda el
# miembro, además, no usa rangos.
LC_ALL=C
export LC_ALL
lower=abcdefghijklmnopqrstuvwxyz0123456789

team=${1:-}
hub=${2:-}
case $team in '' | *[!a-z0-9-]*) exit 10 ;; esac
[ ${#team} -le 24 ] || exit 10
# El almacén: la misma lista que setup.sh, setup_team.sh y hub.sh (nunca
# ~/.ssh ni la puerta).
case $hub in '' | /* | -* | *..* | . | ./* | */. | */./* | *[!A-Za-z0-9_./-]*) exit 10 ;; esac
case $hub in .ssh | .ssh/* | .copysse-gate | .copysse-gate/*) exit 10 ;; esac

cmd=${SSH_ORIGINAL_COMMAND-}
[ ${#cmd} -le 262144 ] || exit 10
case $cmd in '' | *[!$lower\ ._-]*) exit 10 ;; esac
IFS=' '
# shellcheck disable=SC2086 # partir en palabras es lo que se quiere (sin comodines: set -f)
set -- $cmd
[ $# -ge 2 ] && [ "$1" = hub ] || exit 10
op=$2
shift 2
case $op in
probe | spaces | fixperms) [ $# -eq 0 ] ;;
head | key | objects) [ $# -eq 1 ] && [ "$1" = "$team" ] ;;
fetch) [ $# -ge 2 ] && [ "$1" = "$team" ] ;;
init) [ $# -eq 4 ] && [ "$1" = "$team" ] && [ "$2" = team ] ;;
commit) [ $# -eq 5 ] && [ "$1" = "$team" ] && [ "$5" = frames ] ;;
*) false ;;
esac || exit 10

here=$(pwd -P) || exit 10
[ -f .copysse-gate/hub.sh ] && [ ! -L .copysse-gate/hub.sh ] || exit 10
exec /usr/bin/env -i HOME="$here" PATH=/usr/local/bin:/usr/bin:/bin LC_ALL=C COPYSSE_GATE="$team" \
	/bin/sh .copysse-gate/hub.sh "$op" "$hub" "$@"
