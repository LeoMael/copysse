# copysse: órdenes del almacén en el servidor (docs/SERVIDOR.md §2.5).
# Se ejecuta como: sh -c "<este script>" hub ORDEN CARPETA [ARGUMENTOS...]
# Solo POSIX: sh, mkdir, mv, rm, cat, tar, df, du, date, ls, chmod, find,
# wc, grep, head, tail, id y uname (y stat o date -r para la fecha de un
# objeto, si están).
# Los datos van solo por stdin y stdout; los argumentos ya vienen validados
# y aquí se vuelven a validar. Nada se escribe fuera de CARPETA.
#
# En un grupo (docs/SERVIDOR.md §14) lo ejecuta la puerta (gate.sh) con
# COPYSSE_GATE=<grupo>: quien llama es un miembro y no se confía en él. Solo
# valen las órdenes del almacén de ese grupo (ni purge ni entregas de
# cuenta), el espacio tiene que ser el del grupo y las subidas llegan en
# piezas (unframe), nunca en un tar, sin llenar el disco y sin pasar del
# tope del almacén (room).
set -u
umask 077
MARK=@@copysse-hub-1@@
gate=${COPYSSE_GATE:-}

die() { exit "$1"; }
num() { case $1 in ''|*[!0-9]*) return 1 ;; esac; return 0; }
hex64() { case $1 in *[!0-9a-f]*) return 1 ;; esac; [ ${#1} -eq 64 ]; }
spacename() { case $1 in ''|*[!a-z0-9-]*) return 1 ;; esac; [ ${#1} -le 32 ]; }
# Los objetos de un espacio con frase son <sha256>.age; los de uno sin cifrar,
# <sha256>.copysse; en lo suelto valen los dos (space pone kinds).
kinds=age
objname() {
	case $1 in *.age | *.copysse) ;; *) return 1 ;; esac
	case " $kinds " in *" ${1##*.} "*) hex64 "${1%.*}" ;; *) return 1 ;; esac
}
# Una entrega de cuenta va siempre cifrada, también donde lo demás no lo va.
credname() {
	case $1 in *-*.age) ;; *) return 1 ;; esac
	num "${1%%-*}" || return 1
	set -- "${1#*-}"
	hex64 "${1%.age}"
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
# Nunca la carpeta personal, una que la contenga, la raíz, ~/.ssh ni la
# puerta de un grupo (~/.copysse-gate) o algo dentro (purge haría rm -rf de
# ellas), tampoco a través de un enlace. Es la misma lista que la de
# setup.sh, setup_team.sh y gate.sh.
case $dir in "$HOME/.ssh" | "$HOME/.ssh/"* | "$HOME/.copysse-gate" | "$HOME/.copysse-gate/"*) die 10 ;; esac
if [ -d "$dir" ]; then
	real=$(cd "$dir" 2>/dev/null && pwd -P) || die 10
	home=$(cd "$HOME" 2>/dev/null && pwd -P) || die 10
	case $real in / | "$home" | "$home/.ssh" | "$home/.ssh/"* | "$home/.copysse-gate" | "$home/.copysse-gate/"*) die 10 ;; esac
	case $home/ in "$real"/*) die 10 ;; esac
fi
now=$(date +%s)

# Borra antes de cada orden lo caducado: entregas de cuenta cuya caducidad
# (el número del nombre) ya pasó y subidas a medias de hace más de 1 h.
clean() {
	for c in "$dir"/spaces/*/credenciales/* "$dir"/loose/credenciales/*; do
		[ -f "$c" ] || continue
		n=${c##*/}
		e=${n%%-*}
		num "$e" || continue
		[ "$e" -le "$now" ] && rm -f "$c"
	done
	# Las llaves que esperan a otro equipo (pairput), también las ya tomadas.
	for c in "$dir"/spaces/*/pair/*; do
		[ -f "$c" ] || continue
		n=${c##*/}
		e=${n%%-*}
		num "$e" || continue
		[ "$e" -le "$now" ] && rm -f "$c"
	done
	for u in "$dir"/spaces/*/tmp/* "$dir"/loose/tmp/*; do
		[ -d "$u" ] || continue
		n=${u##*/}
		t=${n%%.*}
		num "$t" || continue
		[ $((now - t)) -gt 3600 ] && rm -rf "$u"
	done
	# Los workspaces a medio borrar (wsrm).
	for u in "$dir"/spaces/.rm.*; do
		[ -d "$u" ] && [ ! -L "$u" ] || continue
		t=${u##*/.rm.}
		t=${t%%.*}
		num "$t" || continue
		[ $((now - t)) -gt 3600 ] && rm -rf "$u"
	done
	return 0
}
[ -d "$dir" ] && clean

# space ESPACIO: su carpeta (sd), la extensión de su índice (ix) y las de sus
# objetos (kinds). @loose es lo suelto, fuera de spaces/. En un grupo no hay ni
# lo uno ni lo otro: solo su espacio, cifrado.
space() {
	ix=age
	kinds=age
	if [ "${1:-}" = @loose ]; then
		[ -z "$gate" ] || die 10
		sd=$dir/loose ix=json kinds="age copysse"
		return 0
	fi
	spacename "${1:-}" || die 10
	[ -z "$gate" ] || [ "$1" = "$gate" ] || die 10
	sd=$dir/spaces/$1
	if plainspace "$sd"; then
		[ -z "$gate" ] || die 10
		ix=json kinds=copysse
	fi
}

# plainspace CARPETA: su space.json dice que va sin cifrar. Sin el campo (los
# de antes de la v0.5.0), va cifrado.
plainspace() {
	[ -f "$1/space.json" ] || return 1
	case $(cat "$1/space.json") in *'"encrypted":false'*) return 0 ;; esac
	return 1
}

# Candado (lock ESPERA, sobre la carpeta $lk): mkdir es atómico y el dueño
# se escribe enseguida sin pisar (noclobber): el candado es de quien crea
# lock/owner. Uno de más de $stale s, o sin dueño durante 5 s, se da por
# abandonado (con el candado solo se hacen mv o cuentas cortas). Para
# romperlo se aparta con mv, que solo uno consigue, y solo se borra si lo
# apartado es el mismo candado abandonado que se vio; si era uno nuevo, se
# devuelve. Así dos procesos nunca rompen un candado recién hecho. Hay dos:
# el del espacio ($sd/lock, 120 s), para confirmar, y el de la reserva del
# disco ($dir/reserve.lock, 30 s), para room.
lock() {
	waited=0
	orphan=0
	me="$(uname -n) $$ $(date +%s) $op"
	while :; do
		mkdir "$lk" 2>/dev/null && claim && break
		o=$(cat "$lk/owner" 2>/dev/null)
		if abandoned "$o"; then
			breaklock "$o"
			continue
		fi
		[ "$waited" -ge "$1" ] && return 1
		sleep 1
		waited=$((waited + 1))
	done
	locked=1
}

claim() {
	(set -C && printf '%s\n' "$me" >"$lk/owner") 2>/dev/null && held
}

held() { [ "$(cat "$lk/owner" 2>/dev/null)" = "$me" ]; }

# abandoned OWNER: el dueño es de hace más de $stale s o no hay dueño (y ya
# van más de 5 vueltas así).
abandoned() {
	t=$(printf '%s\n' "$1" | { read -r _ _ t _ && printf '%s' "$t"; })
	if num "${t:-}"; then
		orphan=0
		[ $(($(date +%s) - t)) -gt "$stale" ]
		return
	fi
	orphan=$((orphan + 1))
	[ "$orphan" -gt 5 ]
}

breaklock() {
	orphan=0
	aside=$lk.stale.$$
	rm -rf "$aside"
	mv "$lk" "$aside" 2>/dev/null || return 0
	if [ "$(cat "$aside/owner" 2>/dev/null)" != "$1" ] && [ ! -e "$lk" ]; then
		mv "$aside" "$lk" 2>/dev/null
	fi
	rm -rf "$aside"
}

unlock() {
	[ "${locked:-0}" = 1 ] && held && rm -rf "$lk"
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
	[ -z "$gate" ] && probecopysse
	for a in claude codex; do
		[ -n "$gate" ] && break
		v=$("${SHELL:-sh}" -lc "$a --version" </dev/null 2>/dev/null | head -n 1)
		[ -n "$v" ] && printf 'ver.%s=%s\n' "$a" "$v"
	done
	printf 'df=%s\n' "$(df -Pk "$HOME" 2>/dev/null | tail -n 1)"
	printf 'user=%s\nuid=%s\ngroups=%s\n' "$(id -un)" "$(id -u)" "$(id -nG)"
	# Por la puerta no se mira sudo ni doas: lo comprueba root al preparar
	# el grupo, y un miembro no tiene por qué dejar «NOT in sudoers» en el
	# registro de root cada vez que quiera.
	[ -z "$gate" ] && canroot && printf 'sudo=1\n'
	[ -z "$gate" ] && dedicated && printf 'dedicated=1\n'
	if [ -d "$dir" ]; then
		printf 'hub=1\nmode=%s\n' "$(ls -ld "$dir")"
		printf 'open=%s\n' "$(find "$dir" ! -type l \( -perm -0004 -o -perm -0040 -o -perm -0002 -o -perm -0020 -o -perm -0001 -o -perm -0010 \) 2>/dev/null | wc -l)"
	else
		printf 'hub=0\n'
	fi
}

# probecopysse: dónde está copysse (en el PATH de la shell de login o en
# ~/.local/bin, donde lo deja --install-copysse) y su versión.
probecopysse() {
	c=$("${SHELL:-sh}" -lc 'command -v copysse' </dev/null 2>/dev/null | head -n 1)
	case $c in /*) ;; *) c= ;; esac
	[ -z "$c" ] && [ -x "$HOME/.local/bin/copysse" ] && c="$HOME/.local/bin/copysse"
	[ -n "$c" ] || return 0
	printf 'path.copysse=%s\n' "$c"
	printf 'ver.copysse=%s\n' "$("$c" version </dev/null 2>/dev/null | head -n 1)"
}

# canroot: el usuario puede hacerse root con sudo (sin contraseña) o con doas
# (sin contraseña, o con una regla que lo nombre si doas.conf se puede leer).
canroot() {
	if command -v sudo >/dev/null 2>&1 && sudo -n -l 2>/dev/null | grep -q '^ *(.*)'; then return 0; fi
	command -v doas >/dev/null 2>&1 || return 1
	doas -n true </dev/null >/dev/null 2>&1 && return 0
	doas -C /etc/doas.conf true 2>/dev/null | grep -q '^permit'
}

# dedicated: la cuenta lleva la marca que le pone root al crearla o adoptarla
# (GECOS «copysse» en /etc/passwd, setup.sh); su nombre no cuenta. Una cuenta
# que no está ahí (LDAP, macOS…) no se sabe: se trata como no dedicada.
dedicated() {
	who="$(id -un):$(id -u)"
	while IFS=: read -r n _ i _ g _; do
		[ "$n:$i" = "$who" ] || continue
		[ "$g" = copysse ]
		return
	done 2>/dev/null </etc/passwd
	return 1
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
	mkhub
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
	if [ -f "$sd/HEAD" ]; then
		read -r rev sha <"$sd/HEAD"
		num "$rev" && hex64 "$sha" || die 18
		# Falta si está dañado, o si space.json dice ahora otra cosa (con frase o sin cifrar).
		[ -f "$sd/index/$rev.$ix" ] || die 18
		printf '%s\n%s %s\n' "$MARK" "$rev" "$sha"
		cat "$sd/index/$rev.$ix"
	else
		printf '%s\n0 -\n' "$MARK"
	fi
}

# fetch ESPACIO OBJ...: por cada objeto (<sha> es <sha>.age), una línea
# "<sha> <tamaño>" y sus bytes.
op_fetch() {
	space "${1:-}"
	shift
	for o in "$@"; do
		case $o in *.*) ;; *) o=$o.age ;; esac
		objname "$o" || die 10
		[ -f "$sd/objects/$o" ] || die 16
	done
	printf '%s\n' "$MARK"
	for o in "$@"; do
		case $o in *.*) ;; *) o=$o.age ;; esac
		f=$sd/objects/$o
		printf '%s %s\n' "${o%.*}" "$(($(wc -c <"$f")))"
		cat "$f"
	done
}

#[propio: lo que hay hasta #propio] no va en la puerta de un grupo (gateHub).
# wsls: una línea «ws NOMBRE TIPO CIFRADO CREADO REV OBJETOS KIB ENTREGAS» por
# espacio y, si hay algo suelto, «loose REV OBJETOS KIB ENTREGAS». ENTREGAS son
# las de cuenta sin caducar (clean ya borró las otras).
op_wsls() {
	printf '%s\n' "$MARK"
	for s in "$dir"/spaces/*; do
		[ -f "$s/space.json" ] || continue
		n=${s##*/}
		spacename "$n" || continue
		j=$(cat "$s/space.json")
		kind=workspace
		case $j in *'"kind":"personal"'*) kind=personal ;; *'"kind":"team"'*) kind=team ;; esac
		enc=1
		plainspace "$s" && enc=0
		at=${j#*'"created_at":'}
		at=${at%%[!0-9]*}
		num "$at" || at=0
		printf 'ws %s %s %s %s %s\n' "$n" "$kind" "$enc" "$at" "$(counts "$s")"
	done
	[ -d "$dir/loose" ] && printf 'loose %s\n' "$(counts "$dir/loose")"
	return 0
}

# counts CARPETA: «REV OBJETOS KIB ENTREGAS».
counts() {
	rev=0
	[ -f "$1/HEAD" ] && read -r rev _ <"$1/HEAD"
	num "$rev" || rev=0
	objs=0
	for f in "$1"/objects/*.age "$1"/objects/*.copysse; do [ -f "$f" ] && objs=$((objs + 1)); done
	creds=0
	for f in "$1"/credenciales/*.age; do [ -f "$f" ] && creds=$((creds + 1)); done
	printf '%s %s %s %s' "$rev" "$objs" "$(kbsum "$1")" "$creds"
}

# ownname: los nombres que usa copysse no se crean ni se borran como workspace.
ownname() { case $1 in personal-copysse-extensions | copysse-* | -*) return 0 ;; esac; return 1; }

# wsnew NOMBRE CIFRADO DESTINATARIO CREADO: un workspace. CIFRADO 1 exige el
# destinatario y la llave envuelta por stdin; 0, «-» y nada. Si se corta a
# medias, no queda.
op_wsnew() {
	spacename "${1:-}" && ! ownname "$1" && num "${4:-}" || die 10
	case ${2:-} in
	1)
		case ${3:-} in age1*) ;; *) die 10 ;; esac
		case $3 in *[!a-z0-9]*) die 10 ;; esac
		;;
	0) [ "${3:-}" = - ] || die 10 ;;
	*) die 10 ;;
	esac
	sd=$dir/spaces/$1
	mkhub
	mkdir "$sd" 2>/dev/null || die 12
	trap '[ -f "$sd/space.json" ] || rm -rf "$sd"' EXIT
	trap 'exit 1' HUP INT TERM PIPE
	mkdir "$sd/index" "$sd/objects" "$sd/tmp" "$sd/credenciales" || die 1
	if [ "$2" = 1 ]; then
		cat >"$sd/key.age" || die 15
		[ -s "$sd/key.age" ] || die 15
		about='"encrypted":true,"recipient":"'$3'"'
	else
		about='"encrypted":false'
	fi
	printf '{"format":1,"kind":"workspace","name":"%s",%s,"created_at":%s}\n' "$1" "$about" "$4" >"$sd/space.tmp" &&
		mv "$sd/space.tmp" "$sd/space.json" || die 1
	printf '%s\n' "$MARK"
}

# wsrm NOMBRE: aparta el workspace con mv, con su candado, y lo borra. Las
# skills de «personal» están en un espacio aparte y se van con él.
op_wsrm() {
	spacename "${1:-}" && ! ownname "$1" || die 10
	[ -d "$dir/spaces/$1" ] || die 11
	trap unlock EXIT
	trap 'exit 1' HUP INT TERM PIPE
	dropspace "$1"
	[ "$1" = personal ] && [ -d "$dir/spaces/personal-copysse-extensions" ] && dropspace personal-copysse-extensions
	printf '%s\n' "$MARK"
}

dropspace() {
	sd=$dir/spaces/$1
	lk=$sd/lock stale=120
	lock 15 || die 14
	gone=$dir/spaces/.rm.$now.$$.$1
	mv "$sd" "$gone" || die 1
	locked=0
	rm -rf "$gone"
}

# Emparejar un equipo: la llave del workspace, envuelta con un código de un solo
# uso, espera unos minutos en pair/<caducidad>-<sha256>.age. Solo hay una: cada
# pairput quita la anterior. Nunca en un grupo.
pairspace() {
	[ -z "$gate" ] || die 10
	spacename "${1:-}" && ! ownname "$1" || die 10
	sd=$dir/spaces/$1
	[ -d "$sd" ] || die 11
	! plainspace "$sd" && [ -f "$sd/key.age" ] || die 10
}

# pairput WORKSPACE SHA SEGUNDOS: la llave envuelta llega por stdin. Dice cuándo
# caduca, con el reloj de aquí, que es el que la borra.
op_pairput() {
	pairspace "${1:-}"
	hex64 "${2:-}" && num "${3:-}" && [ "$3" -ge 1 ] && [ "$3" -le 3600 ] || die 10
	mkdir -p "$sd/pair" || die 1
	new=$sd/tmp/pair.$$
	trap 'rm -f "$new"' EXIT
	trap 'exit 1' HUP INT TERM PIPE
	head -c 65537 >"$new" || die 15
	size=$(($(wc -c <"$new")))
	[ "$size" -gt 0 ] && [ "$size" -le 65536 ] || die 15
	rm -f "$sd"/pair/*
	mv "$new" "$sd/pair/$((now + $3))-$2.age" || die 1
	printf '%s\n%s\n' "$MARK" "$((now + $3))"
}

# pairtake WORKSPACE: la aparta con mv (solo un equipo puede) y manda su nombre,
# un salto de línea y sus bytes.
op_pairtake() {
	pairspace "${1:-}"
	for f in "$sd"/pair/*.age; do
		n=${f##*/}
		[ -f "$f" ] && credname "$n" && mv "$f" "$f.taken" 2>/dev/null || continue
		printf '%s\n%s\n' "$MARK" "$n"
		cat "$f.taken"
		return 0
	done
	die 16
}

# pairback WORKSPACE NOMBRE deshace pairtake: el código no era.
op_pairback() {
	pairspace "${1:-}"
	credname "${2:-}" || die 10
	f=$sd/pair/$2
	[ -f "$f.taken" ] || die 16
	mv "$f.taken" "$f" || die 1
	printf '%s\n' "$MARK"
}

#propio]

# commit ESPACIO BASE SHA ESPERA [FORMATO]: stdin es un tar (FORMATO tar, el
# de por defecto) o piezas (frames, el de los grupos) con objects/,
# credenciales/, index.age (index.json si el espacio va sin cifrar) y drop.
# Primero se sube a tmp/; después, con el candado y si HEAD sigue en BASE, se
# mueve todo y HEAD se reemplaza con mv (atómico).
op_commit() {
	space "${1:-}"
	num "${2:-}" && hex64 "${3:-}" && num "${4:-}" || die 10
	base=$2 sha=$3 lockwait=$4 format=${5:-tar}
	case $format in tar) [ -z "$gate" ] || die 10 ;; frames) ;; *) die 10 ;; esac
	[ "$lockwait" -le 60 ] || lockwait=60
	[ "$1" = @loose ] && mkloose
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
	[ -f "$up/index.$ix" ] || die 15
	lk=$sd/lock stale=120
	lock "$lockwait" || die 14
	cur=0
	[ -f "$sd/HEAD" ] && read -r cur _ <"$sd/HEAD"
	[ "$cur" = "$base" ] || die 13
	new=$((base + 1))
	move objects "$up" || die 15
	move credenciales "$up" || die 15
	# Antes de tocar el índice y HEAD: el candado sigue siendo nuestro.
	held || die 14
	mv "$up/index.$ix" "$sd/index/$new.$ix" || die 1
	printf '%s %s\n' "$new" "$sha" >"$sd/HEAD.tmp" && mv "$sd/HEAD.tmp" "$sd/HEAD" || die 1
	[ -f "$up/drop" ] && drop <"$up/drop"
	i=$((new - 10))
	while [ "$i" -gt 0 ] && [ -f "$sd/index/$i.$ix" ]; do rm -f "$sd/index/$i.$ix"; i=$((i - 1)); done
	unlock
	printf '%s\n%s\n' "$MARK" "$new"
}

# mkhub crea la carpeta del almacén si falta.
mkhub() {
	mkdir -p "$dir/spaces" || die 1
	chmod 700 "$dir" "$dir/spaces" || die 1
	[ -f "$dir/hub.json" ] || printf '{"format":1,"created_at":%s}\n' "$now" >"$dir/hub.json"
}

# mkloose crea la de lo suelto con la primera subida.
mkloose() {
	mkhub
	mkdir -p "$sd/index" "$sd/objects" "$sd/tmp" "$sd/credenciales" || die 1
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
	need=0
	reserved=0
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

# room TAMAÑO reserva sitio para la pieza siguiente (o sale con 19 o 20).
# Cada subida en piezas anota en tmp/<subida>/size cuánto tiene reservado
# (KiB; cada pieza cuenta en bloques de 4 KiB, como du). Con el candado
# corto del almacén (reserve.lock), la subida solo sigue si, contando lo
# que ya ha declarado más esta pieza (need) y lo reservado por las demás
# subidas en curso (others):
#   df disponible + lo ya escrito en tmp/ (du) - others - need >= 1 GiB (19)
# y, en un grupo con tope (~/.copysse-gate/max_store, en bytes; 0 = sin
# tope), si
#   du del almacén - lo ya escrito en tmp/ + others + need <= tope (20).
# Así dos subidas a la vez no pasan las dos por el mismo hueco, aunque cada
# una declare sus piezas antes de mandar los datos. Para no medir el
# almacén con cada pieza pequeña, se reserva de una vez hasta RESERVE_STEP
# más de lo que hace falta, si cabe; lo que sobra se libera al terminar
# (el trap borra tmp/<subida>). Lo de una subida que se cortó sin borrar
# su carpeta caduca con ella, en clean (1 h).
RESERVE=$((1 << 20))
RESERVE_STEP=$((16 << 10))
room() {
	need=$((need + ($1 + 4095) / 4096 * 4))
	[ "$need" -le "$reserved" ] && return 0
	lk=$dir/reserve.lock stale=30
	lock 30 || die 14
	others=$(($(declared) - reserved))
	written=$(kbsum "$dir"/spaces/*/tmp)
	free=$(df -Pk "$sd" 2>/dev/null | tail -n 1 | { read -r _ _ _ a _ && printf '%s' "$a"; })
	num "${free:-}" || { unlock; die 19; }
	top=$((free + written - others - RESERVE))
	[ "$need" -le "$top" ] || { unlock; die 19; }
	cap=$(maxstore)
	if [ "$cap" -gt 0 ]; then
		left=$((cap - $(kbsum "$dir") + written - others))
		[ "$need" -le "$left" ] || { unlock; die 20; }
		[ "$left" -lt "$top" ] && top=$left
	fi
	reserved=$need
	[ $((need + RESERVE_STEP)) -le "$top" ] && reserved=$((need + RESERVE_STEP))
	printf '%s\n' "$reserved" >"$up/size" || { unlock; die 1; }
	unlock
}

# declared suma lo reservado por todas las subidas en curso del almacén.
declared() {
	t=0
	for f in "$dir"/spaces/*/tmp/*/size; do
		[ -f "$f" ] || continue
		read -r v <"$f" || continue
		num "${v:-}" && t=$((t + v))
	done
	printf '%s' "$t"
}

# kbsum CARPETA... suma lo que ocupan (KiB, du -sk); las que no existen no
# cuentan.
kbsum() {
	du -sk "$@" 2>/dev/null | {
		t=0
		while read -r v _; do num "$v" && t=$((t + v)); done
		printf '%s' "$t"
	}
}

# maxstore es el tope del almacén de un grupo en KiB (0 = sin tope). Lo
# escribe el propio usuario del grupo al prepararlo (setup_team.sh) en
# ~/.copysse-gate, que los miembros no pueden tocar. Fuera de la puerta no
# hay tope. Si el archivo no se puede leer bien (o es un enlace), el tope es
# el mínimo: mejor no subir que llenar el disco.
maxstore() {
	f=$HOME/.copysse-gate/max_store
	if [ -z "$gate" ] || { [ ! -e "$f" ] && [ ! -L "$f" ]; }; then
		printf '0'
		return 0
	fi
	v=
	[ -f "$f" ] && [ ! -L "$f" ] && read -r v <"$f"
	if num "${v:-}"; then
		[ "$v" -eq 0 ] && { printf '0'; return 0; }
		printf '%s' $(((v + 1023) / 1024))
	else
		printf '1'
	fi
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

# objects ESPACIO: una línea «<sha> <tamaño> <fecha>» por objeto del espacio
# (<sha>.copysse si no va cifrado);
# la fecha (segundos desde 1970) es la de su subida, o 0 si no se sabe. Con
# ella, los clientes borran al confirmar los objetos que ningún índice
# nombra (los de una subida que no los necesitaba).
op_objects() {
	space "${1:-}"
	[ -d "$sd" ] || die 11
	printf '%s\n' "$MARK"
	for f in "$sd"/objects/*.age "$sd"/objects/*.copysse; do
		[ -f "$f" ] && [ ! -L "$f" ] || continue
		n=${f##*/}
		objname "$n" || continue
		t=$(mtime "$f")
		num "${t:-}" || t=0
		printf '%s %s %s\n' "${n%.age}" "$(($(wc -c <"$f")))" "$t"
	done
}

# mtime es la fecha de un archivo en segundos: stat de GNU o busybox, stat
# de BSD o date -r.
mtime() {
	stat -c %Y "$1" 2>/dev/null || stat -f %m "$1" 2>/dev/null || date -r "$1" +%s 2>/dev/null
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
	case $op in probe | spaces | init | key | head | fetch | objects | commit | fixperms) ;; *) die 10 ;; esac
fi
case $op in
probe | spaces | init | key | head | fetch | objects | commit | take | untake | fixperms | purge | wsls | wsnew | wsrm | pairput | pairtake | pairback) "op_$op" "$@" ;;
*) die 10 ;;
esac
