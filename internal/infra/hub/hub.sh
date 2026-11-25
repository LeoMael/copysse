# copysse: órdenes del almacén en el servidor (docs/SERVIDOR.md §2.5).
# Se ejecuta como: sh -c "<este script>" hub ORDEN CARPETA [ARGUMENTOS...]
# Solo POSIX: sh, mkdir, mv, rm, cat, tar, df, date, ls, chmod, find, wc,
# grep, head, tail, id y uname.
# Los datos van solo por stdin y stdout; los argumentos ya vienen validados
# y aquí se vuelven a validar. Nada se escribe fuera de CARPETA.
set -u
umask 077
MARK=@@copysse-hub-1@@

die() { exit "$1"; }
num() { case $1 in ''|*[!0-9]*) return 1 ;; esac; return 0; }
hex64() { case $1 in *[!0-9a-f]*) return 1 ;; esac; [ ${#1} -eq 64 ]; }
spacename() { case $1 in ''|*[!a-z0-9-]*) return 1 ;; esac; [ ${#1} -le 32 ]; }
objname() { case $1 in *.age) hex64 "${1%.age}" ;; *) return 1 ;; esac; }
credname() {
	case $1 in *-*.age) ;; *) return 1 ;; esac
	num "${1%%-*}" && objname "${1#*-}"
}

[ $# -ge 2 ] || die 10
op=$1
dir=$2
shift 2
case $dir in
"~/"*) dir=$HOME/${dir#"~/"} ;;
/*) ;;
*) dir=$HOME/$dir ;;
esac
now=$(date +%s)

# Borra antes de cada orden lo caducado: entregas de cuenta cuya caducidad
# (el número del nombre) ya pasó y subidas a medias de hace más de 1 h.
clean() {
	for c in "$dir"/spaces/*/credenciales/*; do
		[ -f "$c" ] || continue
		n=${c##*/}
		e=${n%%-*}
		num "$e" || continue
		[ "$e" -le "$now" ] && rm -f "$c"
	done
	for u in "$dir"/spaces/*/tmp/*; do
		[ -d "$u" ] || continue
		n=${u##*/}
		t=${n%%.*}
		num "$t" || continue
		[ $((now - t)) -gt 3600 ] && rm -rf "$u"
	done
	return 0
}
[ -d "$dir" ] && clean

space() {
	spacename "${1:-}" || die 10
	sd=$dir/spaces/$1
}

# Candado: mkdir es atómico. Uno de más de 120 s, o sin dueño durante 5 s,
# se da por abandonado (con el candado solo se hacen mv).
lock() {
	waited=0
	orphan=0
	while ! mkdir "$sd/lock" 2>/dev/null; do
		t=
		[ -f "$sd/lock/owner" ] && read -r _ _ t _ <"$sd/lock/owner"
		if num "${t:-}"; then
			orphan=0
			if [ $(($(date +%s) - t)) -gt 120 ]; then rm -rf "$sd/lock"; continue; fi
		else
			orphan=$((orphan + 1))
			if [ "$orphan" -gt 5 ]; then rm -rf "$sd/lock"; continue; fi
		fi
		[ "$waited" -ge "$lockwait" ] && return 1
		sleep 1
		waited=$((waited + 1))
	done
	printf '%s %s %s %s\n' "$(uname -n)" "$$" "$(date +%s)" "$op" >"$sd/lock/owner"
	locked=1
}

unlock() {
	[ "${locked:-0}" = 1 ] && rm -rf "$sd/lock"
	locked=0
}

op_probe() {
	printf '%s\n' "$MARK"
	printf 'os=%s\narch=%s\n' "$(uname -s)" "$(uname -m)"
	for t in sh mkdir mv rm cat tar df date ls chmod find wc; do
		if command -v "$t" >/dev/null 2>&1; then printf 'tool.%s=1\n' "$t"; else printf 'tool.%s=0\n' "$t"; fi
	done
	command -v tmux >/dev/null 2>&1 && printf 'ver.tmux=%s\n' "$(tmux -V 2>/dev/null)"
	command -v git >/dev/null 2>&1 && printf 'ver.git=%s\n' "$(git --version 2>/dev/null)"
	for a in copysse claude codex; do
		v=$("${SHELL:-sh}" -lc "$a --version" </dev/null 2>/dev/null | head -n 1)
		[ -n "$v" ] && printf 'ver.%s=%s\n' "$a" "$v"
	done
	printf 'df=%s\n' "$(df -Pk "$HOME" 2>/dev/null | tail -n 1)"
	printf 'user=%s\nuid=%s\ngroups=%s\n' "$(id -un)" "$(id -u)" "$(id -nG)"
	if command -v sudo >/dev/null 2>&1 && sudo -n -l 2>/dev/null | grep -q '^ *(.*)'; then printf 'sudo=1\n'; fi
	if [ -d "$dir" ]; then
		printf 'hub=1\nmode=%s\n' "$(ls -ld "$dir")"
		printf 'open=%s\n' "$(find "$dir" ! -type l \( -perm -0004 -o -perm -0040 -o -perm -0002 -o -perm -0020 -o -perm -0001 -o -perm -0010 \) 2>/dev/null | wc -l)"
	else
		printf 'hub=0\n'
	fi
}

op_spaces() {
	printf '%s\n' "$MARK"
	for s in "$dir"/spaces/*; do
		[ -f "$s/space.json" ] && printf '%s\n' "${s##*/}"
	done
	return 0
}

# init ESPACIO TIPO DESTINATARIO CREADO: la llave envuelta llega por stdin.
op_init() {
	space "${1:-}"
	case ${2:-} in personal | team) ;; *) die 10 ;; esac
	case ${3:-} in age1*) ;; *) die 10 ;; esac
	case $3 in *[!a-z0-9]*) die 10 ;; esac
	num "${4:-}" || die 10
	mkdir -p "$dir/spaces" || die 1
	chmod 700 "$dir" "$dir/spaces"
	[ -f "$dir/hub.json" ] || printf '{"format":1,"created_at":%s}\n' "$now" >"$dir/hub.json"
	mkdir "$sd" 2>/dev/null || die 12
	mkdir "$sd/index" "$sd/objects" "$sd/tmp" "$sd/credenciales" || die 1
	cat >"$sd/tmp/key.age" || die 15
	[ -s "$sd/tmp/key.age" ] || die 15
	mv "$sd/tmp/key.age" "$sd/key.age"
	printf '{"format":1,"kind":"%s","name":"%s","recipient":"%s","created_at":%s}\n' "$2" "$1" "$3" "$4" >"$sd/space.json"
	printf '%s\n' "$MARK"
}

op_key() {
	space "${1:-}"
	[ -f "$sd/key.age" ] || die 11
	printf '%s\n' "$MARK"
	cat "$sd/key.age"
}

op_head() {
	space "${1:-}"
	[ -d "$sd" ] || die 11
	printf '%s\n' "$MARK"
	if [ -f "$sd/HEAD" ]; then
		read -r rev sha <"$sd/HEAD"
		num "$rev" && hex64 "$sha" || die 18
		printf '%s %s\n' "$rev" "$sha"
		cat "$sd/index/$rev.age"
	else
		printf '0 -\n'
	fi
}

# fetch ESPACIO OBJ...: por cada objeto, una línea "<sha> <tamaño>" y sus bytes.
op_fetch() {
	space "${1:-}"
	shift
	for o in "$@"; do hex64 "$o" || die 10; [ -f "$sd/objects/$o.age" ] || die 16; done
	printf '%s\n' "$MARK"
	for o in "$@"; do
		f=$sd/objects/$o.age
		printf '%s %s\n' "$o" "$(($(wc -c <"$f")))"
		cat "$f"
	done
}

# commit ESPACIO BASE SHA ESPERA: stdin es un tar con objects/, credenciales/,
# index.age y drop. Primero se sube a tmp/; después, con el candado y si HEAD
# sigue en BASE, se mueve todo y HEAD se reemplaza con mv (atómico).
op_commit() {
	space "${1:-}"
	num "${2:-}" && hex64 "${3:-}" && num "${4:-}" || die 10
	base=$2 sha=$3 lockwait=$4
	[ -d "$sd" ] || die 11
	up=$sd/tmp/$now.$$
	mkdir "$up" || die 1
	trap 'unlock; rm -rf "$up"' EXIT
	trap 'exit 1' HUP INT TERM PIPE
	tar -xf - -C "$up" || die 15
	[ -f "$up/index.age" ] || die 15
	lock || die 14
	cur=0
	[ -f "$sd/HEAD" ] && read -r cur _ <"$sd/HEAD"
	[ "$cur" = "$base" ] || die 13
	new=$((base + 1))
	move objects "$up" || die 15
	move credenciales "$up" || die 15
	mv "$up/index.age" "$sd/index/$new.age" || die 1
	printf '%s %s\n' "$new" "$sha" >"$sd/HEAD.tmp" && mv "$sd/HEAD.tmp" "$sd/HEAD" || die 1
	[ -f "$up/drop" ] && drop <"$up/drop"
	i=$((new - 10))
	while [ "$i" -gt 0 ] && [ -f "$sd/index/$i.age" ]; do rm -f "$sd/index/$i.age"; i=$((i - 1)); done
	unlock
	printf '%s\n%s\n' "$MARK" "$new"
}

move() {
	[ -d "$2/$1" ] || return 0
	for f in "$2/$1"/*; do
		[ -f "$f" ] || continue
		n=${f##*/}
		if [ "$1" = objects ]; then objname "$n" || return 1; else credname "$n" || return 1; fi
		[ -e "$sd/$1/$n" ] || mv "$f" "$sd/$1/$n" || return 1
	done
}

drop() {
	while read -r n; do
		case $n in
		objects/*) objname "${n#objects/}" && rm -f "$sd/$n" ;;
		credenciales/*.taken)
			t=${n#credenciales/}
			credname "${t%.taken}" && rm -f "$sd/$n"
			;;
		credenciales/*) credname "${n#credenciales/}" && rm -f "$sd/$n" ;;
		esac
	done
	return 0
}

# take ESPACIO NOMBRE MANTENER: sin MANTENER, la entrega se aparta con mv
# (solo un equipo puede tomarla) y luego se envía.
op_take() {
	space "${1:-}"
	credname "${2:-}" || die 10
	f=$sd/credenciales/$2
	if [ "${3:-0}" = 1 ]; then
		[ -f "$f" ] || die 16
	else
		mv "$f" "$f.taken" 2>/dev/null || die 16
		f=$f.taken
	fi
	printf '%s\n' "$MARK"
	cat "$f"
}

op_untake() {
	space "${1:-}"
	credname "${2:-}" || die 10
	f=$sd/credenciales/$2
	[ -f "$f.taken" ] || die 16
	mv "$f.taken" "$f"
	printf '%s\n' "$MARK"
}

op_fixperms() {
	[ -d "$dir" ] || die 11
	chmod -R go-rwx "$dir" || die 1
	printf '%s\n' "$MARK"
}

# purge: solo borra una carpeta que es de verdad un almacén de copysse.
op_purge() {
	[ -d "$dir" ] || { printf '%s\n' "$MARK"; return 0; }
	[ -f "$dir/hub.json" ] || die 17
	rm -rf "$dir" || die 1
	printf '%s\n' "$MARK"
}

case $op in
probe | spaces | init | key | head | fetch | commit | take | untake | fixperms | purge) "op_$op" "$@" ;;
*) die 10 ;;
esac
