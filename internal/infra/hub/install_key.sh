# copysse: «no volver a pedir la contraseña» (server install-key), como
# ssh-copy-id: añade una llave pública a ~/.ssh/authorized_keys del usuario con
# el que se entra. Lee de stdin una línea, la que se añade entera (la llave,
# con o sin restrict,pty delante). Imprime key_added=0|1.
# Solo añade: no quita ni cambia las líneas que ya están, ni los permisos de
# la carpeta personal, ni los de ~/.ssh si ya existe. No sigue enlaces (25).
# Dos preparaciones a la vez no se pisan (el candado de setup_user.sh; 36).
set -u
set -f
umask 077

IFS= read -r line || exit 10
case $line in *[!A-Za-z0-9@.+/=,\ -]* | '' | *' ') exit 10 ;; esac
key=${line#restrict,pty }
case $key in ssh-* | ecdsa-* | sk-*) ;; *) exit 10 ;; esac
blob=${key#* }
blob=${blob%% *}
[ -n "$blob" ] && [ "$blob" != "$key" ] || exit 10

cd "$HOME" || exit 26
lockdir=.copysse-setup.lock
i=0
until mkdir "$lockdir" 2>/dev/null; do
	find . -maxdepth 1 -name "$lockdir" -type d -mmin +2 -exec rmdir {} \; 2>/dev/null
	i=$((i + 1))
	[ "$i" -le 20 ] || exit 36
	sleep 1
done
trap 'rmdir "$lockdir" 2>/dev/null' EXIT
trap 'exit 1' HUP INT TERM

[ -L .ssh ] && exit 25
[ -d .ssh ] || mkdir .ssh || exit 26
ak=.ssh/authorized_keys
[ -L "$ak" ] && exit 25
[ ! -e "$ak" ] || [ -f "$ak" ] || exit 26

added=0
if ! [ -e "$ak" ] || ! awk -v b="$blob" '/^[ \t]*#/ { next } { for (i = 1; i <= NF; i++) if ($i == b) f = 1 } END { exit !f }' "$ak"; then
	# Una última línea sin salto se quedaría pegada a la nueva.
	if [ -s "$ak" ] && [ -n "$(tail -c 1 "$ak")" ]; then
		printf '\n' >>"$ak" || exit 26
	fi
	printf '%s\n' "$line" >>"$ak" || exit 26
	added=1
fi
printf '@@copysse-hub-1@@\nkey_added=%s\n' "$added"
