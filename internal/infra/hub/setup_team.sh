# copysse: la parte de `server setup --team` que hace el propio usuario del
# grupo, copysse-<grupo> (setup.sh la ejecuta con runuser, setpriv o su;
# docs/SERVIDOR.md §14). Como setup_user.sh, pero además instala la puerta en
# ~/.copysse-gate (gate.sh y hub.sh, que copysse pone delante de este script
# como las funciones gate_file y hub_file) y cada llave va limitada a ella:
#   restrict,command="/bin/sh .copysse-gate/gate.sh GRUPO ALMACÉN" <llave> copysse:<miembro>
# Lee de stdin siete líneas: la carpeta personal, el almacén (relativo a
# ella), el grupo, el miembro, la acción (add, rm o ls), la llave pública
# (solo con add) y el tope del almacén: «set:BYTES» lo pone, «default:BYTES»
# lo pone si aún no hay ninguno y «keep» no lo toca (0 = sin tope; hub.sh lo
# lee en ~/.copysse-gate/max_store). Imprime key_added, removed, replaced,
# members, dropped, keys2 y max_store.
# authorized_keys solo conserva las líneas de la puerta de este grupo:
# cualquier otra (una llave sin limitar) daría una shell a quien la tenga, y
# se quita (dropped). La línea del miembro se quita siempre (y también la
# misma llave con otro nombre); con add se añade la nueva al final, y si
# tenía otra llave, replaced=1 (root corta entonces sus sesiones). sshd lee
# también ~/.ssh/authorized_keys2 si AuthorizedKeysFile no se cambió (Debian,
# Ubuntu): se aparta en cada preparación (keys2=1).
# ls (sin miembro ni llave) no cambia nada: imprime una línea member=… por
# cada llave de la puerta, others (las demás líneas), keys2 (si existe
# authorized_keys2), max_store y, al final, end=1.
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
IFS= read -r key || exit 10
IFS= read -r maxstore || exit 10
case $home in /?*) ;; *) exit 10 ;; esac
# El almacén: la misma lista que setup.sh, gate.sh y hub.sh.
case $hub in '' | /* | -* | *..* | . | ./* | */. | */./* | *[!A-Za-z0-9_./-]*) exit 10 ;; esac
case $hub in .ssh | .ssh/* | .copysse-gate | .copysse-gate/*) exit 10 ;; esac
case $team in '' | *[!a-z0-9-]*) exit 10 ;; esac
if [ "$action" = ls ]; then
	[ -z "$member" ] && [ -z "$key" ] && [ "$maxstore" = keep ] || exit 10
else
	case $member in '' | [!a-z0-9]* | *[!a-z0-9-]*) exit 10 ;; esac
fi
case $maxstore in
keep) ;;
set:* | default:*) case ${maxstore#*:} in '' | *[!0-9]*) exit 10 ;; esac ;;
*) exit 10 ;;
esac
blob=
case $action in
add)
	case $key in *[!A-Za-z0-9@.+/=\ -]* | '' | *' ') exit 10 ;; esac
	blob=${key#* }
	blob=${blob%% *}
	[ -n "$blob" ] || exit 10
	;;
rm) [ -z "$key" ] || exit 10 ;;
ls) ;;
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
	[ -L "$g/max_store" ] && exit 25
	case $maxstore in
	set:*) writemax "${maxstore#set:}" ;;
	default:*) [ -f "$g/max_store" ] || writemax "${maxstore#default:}" ;;
	esac
}

# writemax deja el tope del almacén (bytes) en ~/.copysse-gate/max_store.
writemax() {
	t=$g/max_store.tmp.$$
	rm -f "$t"
	printf '%s\n' "$1" >"$t" && chmod 600 "$t" && mv -f "$t" "$g/max_store" || exit 26
}

# readmax es el tope que hay ahora («-» si no hay ninguno).
readmax() {
	m=.copysse-gate/max_store
	v=
	[ -f "$m" ] && [ ! -L "$m" ] && read -r v <"$m"
	case $v in '' | *[!0-9]*) v=- ;; esac
	printf '%s' "$v"
}

# keys2 aparta ~/.ssh/authorized_keys2 (sin seguir enlaces: mv mueve el
# enlace, no lo que nombra). Si no se puede, 25: con ese archivo, una llave
# sin limitar daría una shell.
keys2() {
	k2=.ssh/authorized_keys2
	moved=0
	[ -e "$k2" ] || [ -L "$k2" ] || return 0
	aside=.ssh/authorized_keys2.apartado-por-copysse.$(date +%s).$$
	{ [ ! -e "$aside" ] && [ ! -L "$aside" ]; } || exit 25
	mv "$k2" "$aside" 2>/dev/null || exit 25
	{ [ ! -e "$k2" ] && [ ! -L "$k2" ]; } || exit 25
	moved=1
}

# listkeys es la acción ls: lo que hay en authorized_keys, sin cambiar nada.
listkeys() {
	for p in .ssh .ssh/authorized_keys .copysse-gate; do
		[ -L "$p" ] && exit 25
	done
	if [ -f .ssh/authorized_keys ]; then
		awk -v p="$prefix " '
			/^[ \t]*(#|$)/ { next }
			index($0, p) == 1 && $NF ~ /^copysse:[a-z0-9][a-z0-9-]*$/ { print "member=" substr($NF, 9); next }
			{ others++ }
			END { printf "others=%d\n", others }' .ssh/authorized_keys || exit 26
	else
		echo others=0
	fi
	k=0
	{ [ -e .ssh/authorized_keys2 ] || [ -L .ssh/authorized_keys2 ]; } && k=1
	printf 'keys2=%s\nmax_store=%s\nend=1\n' "$k" "$(readmax)"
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
	replaced=0
	if [ "$action" = add ]; then
		printf '%s\n' "$line" >>"$tmp" || exit 26
		n=$((n + 1))
		replaced=$removed
		removed=0
		[ "$same" = 1 ] || added=1
	fi
	mv -f "$tmp" "$ak" || exit 26
	rm -f "$tmp.n"
}

[ -L "$home" ] && exit 25
cd "$home" || exit 26
if [ "$action" = ls ]; then
	listkeys
	exit 0
fi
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
keys2
install
keys

p=.
for c in $(printf '%s\n' "$hub" | tr '/' ' '); do
	p=$p/$c
	[ -L "$p" ] && exit 25
	[ -d "$p" ] || mkdir "$p" || exit 26
done
private "$p"

printf 'key_added=%s\nremoved=%s\nreplaced=%s\nmembers=%s\ndropped=%s\nkeys2=%s\nmax_store=%s\n' \
	"$added" "$removed" "$replaced" "$n" "$dropped" "$moved" "$(readmax)"
