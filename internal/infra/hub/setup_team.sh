# copysse: la parte de `server setup --team` que hace el propio usuario del
# grupo, copysse-<grupo> (setup.sh la ejecuta con runuser, setpriv o su;
# docs/SERVIDOR.md §14). Como setup_user.sh, pero además instala la puerta en
# ~/.copysse-gate (gate.sh y hub.sh, que copysse pone delante de este script
# como las funciones gate_file y hub_file) y cada llave va limitada a ella:
#   restrict,command="/bin/sh .copysse-gate/gate.sh GRUPO ALMACÉN" <llave> copysse:<miembro>
# Lee de stdin seis líneas: la carpeta personal, el almacén (relativo a
# ella), el grupo, el miembro, la acción (add o rm) y, con add, la llave
# pública. Imprime key_added, removed, members y dropped.
# authorized_keys solo conserva las líneas de la puerta de este grupo:
# cualquier otra (una llave sin limitar) daría una shell a quien la tenga, y
# se quita (dropped). La línea del miembro se quita siempre (y también la
# misma llave con otro nombre); con add se añade la nueva al final.
# No es root y no sigue enlaces (código 25); dos preparaciones a la vez no se
# pisan: van con un candado (36) y un temporal propio ($$).
set -u
set -f
umask 077

IFS= read -r home || exit 10
IFS= read -r hub || exit 10
IFS= read -r team || exit 10
IFS= read -r member || exit 10
IFS= read -r action || exit 10
IFS= read -r key || key=
case $home in /?*) ;; *) exit 10 ;; esac
case $hub in '' | /* | -* | *..* | . | ./* | */. | */./* | *[!A-Za-z0-9_./-]*) exit 10 ;; esac
case $team in '' | *[!a-z0-9-]*) exit 10 ;; esac
case $member in '' | [!a-z0-9]* | *[!a-z0-9-]*) exit 10 ;; esac
blob=
case $action in
add)
	case $key in *[!A-Za-z0-9@.+/=\ -]* | '' | *' ') exit 10 ;; esac
	blob=${key#* }
	blob=${blob%% *}
	[ -n "$blob" ] || exit 10
	;;
rm) [ -z "$key" ] || exit 10 ;;
*) exit 10 ;;
esac
prefix="restrict,command=\"/bin/sh .copysse-gate/gate.sh $team $hub\""
line="$prefix $key copysse:$member"

private() { chmod u=rwx,go=,ug-s "$1" || exit 26; }

lockdir=.copysse-setup.lock
lock() {
	i=0
	until mkdir "$lockdir" 2>/dev/null; do
		find . -maxdepth 1 -name "$lockdir" -type d -mmin +2 -exec rmdir {} \; 2>/dev/null
		i=$((i + 1))
		[ "$i" -le 20 ] || exit 36
		sleep 1
	done
	trap '[ -z "$tmp" ] || rm -f "$tmp" "$tmp.n"; rmdir "$lockdir" 2>/dev/null' EXIT
	trap 'exit 1' HUP INT TERM
}

# install deja la puerta y el script del almacén en ~/.copysse-gate (0600,
# sin seguir enlaces y sin pisar a medias: temporal y mv).
install() {
	g=.copysse-gate
	[ -L "$g" ] && exit 25
	[ -d "$g" ] || mkdir "$g" || exit 26
	private "$g"
	for f in gate hub; do
		[ -L "$g/$f.sh" ] && exit 25
		t=$g/$f.sh.tmp.$$
		rm -f "$t"
		"${f}_file" >"$t" && chmod 600 "$t" && mv -f "$t" "$g/$f.sh" || exit 26
	done
}

# keys reescribe authorized_keys: deja las líneas de la puerta salvo la del
# miembro (y la misma llave con otro nombre) y, con add, añade la nueva.
keys() {
	ak=.ssh/authorized_keys
	tmp=$ak.tmp.$$
	rm -f "$tmp" "$tmp.n"
	awk -v p="$prefix " -v m="copysse:$member" -v b="$blob" -v l="$line" -v cf="$tmp.n" '
		/^[ \t]*(#|$)/ { next }
		index($0, p) != 1 { dropped++; next }
		$0 == l { same = 1 }
		$NF == m { if (l != $0) removed = 1; next }
		{ for (i = 1; i <= NF; i++) if (b != "" && $i == b) { next } }
		{ print; n++ }
		END { printf "%d %d %d %d\n", n, dropped, removed, same > cf }' "$ak" >"$tmp" || exit 26
	read -r n dropped removed same <"$tmp.n" || exit 26
	added=0
	if [ "$action" = add ]; then
		printf '%s\n' "$line" >>"$tmp" || exit 26
		n=$((n + 1))
		removed=0
		[ "$same" = 1 ] || added=1
	fi
	mv -f "$tmp" "$ak" || exit 26
	rm -f "$tmp.n"
}

[ -L "$home" ] && exit 25
cd "$home" || exit 26
private .
tmp=
lock
[ -L .ssh ] && exit 25
[ -d .ssh ] || mkdir .ssh || exit 26
private .ssh
[ -L .ssh/authorized_keys ] && exit 25
[ -e .ssh/authorized_keys ] || : >.ssh/authorized_keys || exit 26
[ -f .ssh/authorized_keys ] || exit 26
chmod 600 .ssh/authorized_keys || exit 26
install
keys

p=.
for c in $(printf '%s\n' "$hub" | tr '/' ' '); do
	p=$p/$c
	[ -L "$p" ] && exit 25
	[ -d "$p" ] || mkdir "$p" || exit 26
done
private "$p"

printf 'key_added=%s\nremoved=%s\nmembers=%s\ndropped=%s\n' "$added" "$removed" "$n" "$dropped"
