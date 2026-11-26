# copysse: la parte de `server setup` que hace el propio usuario dedicado
# (setup.sh la ejecuta con runuser, setpriv o su; docs/SERVIDOR.md §14):
# su carpeta 0700, ~/.ssh 0700, authorized_keys 0600 con la llave limitada
# (restrict,pty: sin reenvíos ni ~/.ssh/rc) y el almacén 0700.
# Lee de stdin tres líneas: la carpeta personal, el almacén (relativo a ella)
# y la llave pública. Imprime key_added=0|1.
# No es root: un enlace simbólico solo llevaría a lo que el usuario ya puede
# tocar. Aun así no sigue ninguno (código 25), para que la llave y el almacén
# queden donde se espera. Dos preparaciones a la vez no se pisan la llave:
# van con un candado (36 si sigue ocupado) y un temporal propio ($$).
set -u
set -f
umask 077

IFS= read -r home || exit 10
IFS= read -r hub || exit 10
IFS= read -r key || exit 10
case $home in /?*) ;; *) exit 10 ;; esac
case $hub in '' | /* | -* | *..* | . | ./* | */. | */./*) exit 10 ;; esac
case $hub in *[!A-Za-z0-9_./-]*) exit 10 ;; esac
case $key in *[!A-Za-z0-9@.+/=\ -]* | '' | *' ') exit 10 ;; esac
blob=${key#* }
blob=${blob%% *}
[ -n "$blob" ] || exit 10
line="restrict,pty $key"

# private deja la carpeta en 0700 exacto: chmod 700 conserva el setgid de
# una carpeta (adduser -D lo pone en algunas), y se quita.
private() { chmod u=rwx,go=,ug-s "$1" || exit 26; }

# lock: mkdir es atómico. Un candado de más de 2 minutos es de una
# preparación que ya no sigue (setup.sh la corta antes) y se quita.
lockdir=.copysse-setup.lock
lock() {
	i=0
	until mkdir "$lockdir" 2>/dev/null; do
		find . -maxdepth 1 -name "$lockdir" -type d -mmin +2 -exec rmdir {} \; 2>/dev/null
		i=$((i + 1))
		[ "$i" -le 20 ] || exit 36
		sleep 1
	done
	trap '[ -z "$tmp" ] || rm -f "$tmp"; rmdir "$lockdir" 2>/dev/null' EXIT
	trap 'exit 1' HUP INT TERM
}

[ -L "$home" ] && exit 25
cd "$home" || exit 26
private .
tmp=
lock
[ -L .ssh ] && exit 25
[ -d .ssh ] || mkdir .ssh || exit 26
private .ssh

# La llave va una sola vez y limitada: las líneas con la misma llave (sin
# restrict, de versiones anteriores, o con otro comentario) se quitan, porque
# sshd usaría la primera.
ak=.ssh/authorized_keys
[ -L "$ak" ] && exit 25
[ -e "$ak" ] || : >"$ak" || exit 26
[ -f "$ak" ] || exit 26
chmod 600 "$ak" || exit 26
count() { awk -v b="$blob" '{ for (i = 1; i <= NF; i++) if ($i == b) { n++; next } } END { print n + 0 }' "$ak"; }
n=$(count) || exit 26
added=0
[ "$n" = 0 ] && added=1
if [ "$n" != 1 ] || ! grep -qxF -- "$line" "$ak"; then
	tmp=$ak.tmp.$$
	rm -f "$tmp"
	{ awk -v b="$blob" '{ for (i = 1; i <= NF; i++) if ($i == b) next; print }' "$ak" && printf '%s\n' "$line"; } >"$tmp" ||
		exit 26
	mv -f "$tmp" "$ak" || exit 26
fi

p=.
for c in $(printf '%s\n' "$hub" | tr '/' ' '); do
	p=$p/$c
	[ -L "$p" ] && exit 25
	[ -d "$p" ] || mkdir "$p" || exit 26
done
private "$p"

printf 'key_added=%s\n' "$added"
