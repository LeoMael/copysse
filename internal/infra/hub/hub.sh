# copysse: órdenes del almacén en el servidor (docs/SERVIDOR.md §2.5).
# Se ejecuta como: sh -c "<este script>" hub ORDEN CARPETA [ARGUMENTOS...]
# Solo POSIX: sh, mkdir, mv, rm, cat, tar, df, date, ls, chmod, find, wc,
# grep, head, tail, id y uname.
# Los datos van solo por stdin y stdout; los argumentos ya vienen validados
# y aquí se vuelven a validar. Nada se escribe fuera de CARPETA.
#
# En un grupo (docs/SERVIDOR.md §14) lo ejecuta la puerta (gate.sh) con
# COPYSSE_GATE=<grupo>: quien llama es un miembro y no se confía en él. Solo
# valen las órdenes del almacén de ese grupo (ni purge ni entregas de
# cuenta), el espacio tiene que ser el del grupo y las subidas llegan en
# piezas (unframe), nunca en un tar, y sin llenar el disco.
set -u
umask 077
MARK=@@copysse-hub-1@@
gate=${COPYSSE_GATE:-}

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
# Nunca la carpeta personal, una que la contenga, la raíz ni ~/.ssh o algo
# dentro (purge haría rm -rf de ellas), tampoco a través de un enlace.
case $dir in "$HOME/.ssh" | "$HOME/.ssh/"*) die 10 ;; esac
if [ -d "$dir" ]; then
	real=$(cd "$dir" 2>/dev/null && pwd -P) || die 10
	home=$(cd "$HOME" 2>/dev/null && pwd -P) || die 10
	case $real in / | "$home" | "$home/.ssh" | "$home/.ssh/"*) die 10 ;; esac
	case $home/ in "$real"/*) die 10 ;; esac
fi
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
	[ -z "$gate" ] || [ "$1" = "$gate" ] || die 10
	sd=$dir/spaces/$1
}

# Candado: mkdir es atómico y el dueño se escribe enseguida sin pisar
# (noclobber): el candado es de quien crea lock/owner. Uno de más de 120 s,
# o sin dueño durante 5 s, se da por abandonado (con el candado solo se
# hacen mv). Para romperlo se aparta con mv, que solo uno consigue, y solo se
# borra si lo apartado es el mismo candado abandonado que se vio; si era uno
# nuevo, se devuelve. Así dos procesos nunca rompen un candado recién hecho.
lock() {
	waited=0
	orphan=0
	me="$(uname -n) $$ $(date +%s) $op"
	while :; do
		mkdir "$sd/lock" 2>/dev/null && claim && break
		o=$(cat "$sd/lock/owner" 2>/dev/null)
		if abandoned "$o"; then
			breaklock "$o"
			continue
		fi
		[ "$waited" -ge "$lockwait" ] && return 1
		sleep 1
		waited=$((waited + 1))
	done
	locked=1
}

claim() {
	(set -C && printf '%s\n' "$me" >"$sd/lock/owner") 2>/dev/null && held
}

held() { [ "$(cat "$sd/lock/owner" 2>/dev/null)" = "$me" ]; }

# abandoned OWNER: el dueño es de hace más de 120 s o no hay dueño (y ya van
# más de 5 vueltas así).
abandoned() {
	t=$(printf '%s\n' "$1" | { read -r _ _ t _ && printf '%s' "$t"; })
	if num "${t:-}"; then
		orphan=0
		[ $(($(date +%s) - t)) -gt 120 ]
		return
	fi
	orphan=$((orphan + 1))
	[ "$orphan" -gt 5 ]
}

breaklock() {
	orphan=0
	aside=$sd/lock.stale.$$
	rm -rf "$aside"
	mv "$sd/lock" "$aside" 2>/dev/null || return 0
	if [ "$(cat "$aside/owner" 2>/dev/null)" != "$1" ] && [ ! -e "$sd/lock" ]; then
		mv "$aside" "$sd/lock" 2>/dev/null
	fi
	rm -rf "$aside"
}

unlock() {
	[ "${locked:-0}" = 1 ] && held && rm -rf "$sd/lock"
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
	[ -n "$gate" ] && printf 'gate=1\n'
	for a in copysse claude codex; do
		[ -n "$gate" ] && break
		v=$("${SHELL:-sh}" -lc "$a --version" </dev/null 2>/dev/null | head -n 1)
		[ -n "$v" ] && printf 'ver.%s=%s\n' "$a" "$v"
	done
	printf 'df=%s\n' "$(df -Pk "$HOME" 2>/dev/null | tail -n 1)"
	printf 'user=%s\nuid=%s\ngroups=%s\n' "$(id -un)" "$(id -u)" "$(id -nG)"
	canroot && printf 'sudo=1\n'
	if [ -d "$dir" ]; then
		printf 'hub=1\nmode=%s\n' "$(ls -ld "$dir")"
		printf 'open=%s\n' "$(find "$dir" ! -type l \( -perm -0004 -o -perm -0040 -o -perm -0002 -o -perm -0020 -o -perm -0001 -o -perm -0010 \) 2>/dev/null | wc -l)"
	else
		printf 'hub=0\n'
	fi
}

# canroot: el usuario puede hacerse root con sudo (sin contraseña) o con doas
# (sin contraseña, o con una regla que lo nombre si doas.conf se puede leer).
canroot() {
	if command -v sudo >/dev/null 2>&1 && sudo -n -l 2>/dev/null | grep -q '^ *(.*)'; then return 0; fi
	command -v doas >/dev/null 2>&1 || return 1
	doas -n true </dev/null >/dev/null 2>&1 && return 0
	doas -C /etc/doas.conf true 2>/dev/null | grep -q '^permit'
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
	[ -z "$gate" ] || [ "$2" = team ] || die 10
	case ${3:-} in age1*) ;; *) die 10 ;; esac
	case $3 in *[!a-z0-9]*) die 10 ;; esac
	num "${4:-}" || die 10
	mkdir -p "$dir/spaces" || die 1
	chmod 700 "$dir" "$dir/spaces" || die 1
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

# commit ESPACIO BASE SHA ESPERA [FORMATO]: stdin es un tar (FORMATO tar, el
# de por defecto) o piezas (frames, el de los grupos) con objects/,
# credenciales/, index.age y drop. Primero se sube a tmp/; después, con el
# candado y si HEAD sigue en BASE, se mueve todo y HEAD se reemplaza con mv
# (atómico).
op_commit() {
	space "${1:-}"
	num "${2:-}" && hex64 "${3:-}" && num "${4:-}" || die 10
	base=$2 sha=$3 lockwait=$4 format=${5:-tar}
	case $format in tar) [ -z "$gate" ] || die 10 ;; frames) ;; *) die 10 ;; esac
	[ "$lockwait" -le 60 ] || lockwait=60
	[ -d "$sd" ] || die 11
	up=$sd/tmp/$now.$$
	mkdir "$up" || die 1
	trap 'unlock; rm -rf "$up"' EXIT
	trap 'exit 1' HUP INT TERM PIPE
	if [ "$format" = tar ]; then
		tar -xf - -C "$up" || die 15
	else
		unframe || die 15
	fi
	[ -f "$up/index.age" ] || die 15
	lock || die 14
	cur=0
	[ -f "$sd/HEAD" ] && read -r cur _ <"$sd/HEAD"
	[ "$cur" = "$base" ] || die 13
	new=$((base + 1))
	move objects "$up" || die 15
	move credenciales "$up" || die 15
	# Antes de tocar el índice y HEAD: el candado sigue siendo nuestro.
	held || die 14
	mv "$up/index.age" "$sd/index/$new.age" || die 1
	printf '%s %s\n' "$new" "$sha" >"$sd/HEAD.tmp" && mv "$sd/HEAD.tmp" "$sd/HEAD" || die 1
	[ -f "$up/drop" ] && drop <"$up/drop"
	i=$((new - 10))
	while [ "$i" -gt 0 ] && [ -f "$sd/index/$i.age" ]; do rm -f "$sd/index/$i.age"; i=$((i - 1)); done
	unlock
	printf '%s\n%s\n' "$MARK" "$new"
}

# unframe lee una subida en piezas: cada una empieza con una cabecera de
# FRAME bytes, «F NOMBRE TAMAÑO» rellena con espacios y acabada en un salto
# de línea, y sigue con TAMAÑO bytes; la última cabecera es «E». Los nombres
# solo pueden ser index.age, drop y objects/<sha256>.age, con su tamaño
# máximo, y cada pieza es un archivo nuevo de una carpeta nueva: nada puede
# ser un enlace ni caer fuera de ella. head -c lee los bytes justos (GNU y
# busybox), y nada se lee como una línea sin límite.
FRAME=100
unframe() {
	mkdir "$up/objects" || return 1
	n=0
	while h=$(head -c "$FRAME") && [ ${#h} -eq $((FRAME - 1)) ]; do
		case $h in *[!A-Za-z0-9\ ./]*) return 1 ;; esac
		set -f
		# shellcheck disable=SC2086 # sin comodines: set -f y solo [A-Za-z0-9 ./]
		set -- $h
		set +f
		[ "${1:-}" = E ] && [ $# -eq 1 ] && return 0
		[ "${1:-}" = F ] && [ $# -eq 3 ] && num "$3" && [ "$3" -le "$(upmax "$2")" ] || return 1
		[ ! -e "$up/$2" ] && room "$3" || return 1
		head -c "$3" >"$up/$2" && [ "$(($(wc -c <"$up/$2")))" -eq "$3" ] || return 1
		n=$((n + 1))
		[ "$n" -le 10000 ] || return 1
	done
	return 1
}

# upmax es el tamaño máximo de una pieza con ese nombre (-1 si no vale).
upmax() {
	case $1 in
	index.age) echo $((64 << 20)) ;;
	drop) echo $((1 << 20)) ;;
	objects/*) if objname "${1#objects/}"; then echo $((4 << 30)); else echo -1; fi ;;
	*) echo -1 ;;
	esac
}

# room: después de escribir TAMAÑO bytes, el disco del almacén tiene que
# seguir con al menos 1 GiB libre (un miembro no puede llenar el servidor).
room() {
	free=$(df -Pk "$sd" 2>/dev/null | tail -n 1 | { read -r _ _ _ a _ && printf '%s' "$a"; })
	num "${free:-}" && [ $((free - $1 / 1024)) -ge $((1 << 20)) ]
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

if [ -n "$gate" ]; then
	case $op in probe | spaces | init | key | head | fetch | commit | fixperms) ;; *) die 10 ;; esac
fi
case $op in
probe | spaces | init | key | head | fetch | commit | take | untake | fixperms | purge) "op_$op" "$@" ;;
*) die 10 ;;
esac
