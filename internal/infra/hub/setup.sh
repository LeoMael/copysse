# copysse: preparación del usuario dedicado en el servidor (docs/SERVIDOR.md,
# «Usuario dedicado en el servidor»). Se ejecuta como:
#   sh -c "<este script>" setup sudomode                  (como el administrador)
#   [sudo -S -p ''] sh -c "<este script>" setup provision USUARIO ALMACÉN LLAVE ADOPTAR "<setup_user.sh>"
#                                                         (como root)
#   [sudo -S -p ''] sh -c "<este script>" setup team USUARIO ALMACÉN 0 "<setup_team.sh>" GRUPO MIEMBRO add|rm|ls TOPE [LLAVE]
#                                                         (como root; el usuario de un grupo)
# La contraseña de sudo, si hace falta, la lee sudo de stdin; nunca va en argv.
#
# Root solo toca la cuenta (useradd, usermod, gpasswd, loginctl): nunca crea,
# escribe, cambia permisos ni dueño de nada dentro de la carpeta del usuario,
# porque el usuario puede cambiar esas rutas en cualquier momento (enlaces
# simbólicos). Eso lo hace el propio usuario con setup_user.sh (runuser,
# setpriv o su), que recibe la carpeta, el almacén y la llave por stdin.
# Después root solo mira el resultado, sin seguir enlaces.
#
# En un grupo (team) el usuario es copysse-<grupo>, su shell es /bin/sh y
# cada miembro entra con su llave limitada por la puerta del grupo
# (gate.sh): eso lo instala también el propio usuario (setup_team.sh), con
# el tope del almacén (TOPE: set:BYTES, default:BYTES o keep). Nunca con
# --adopt. En cada preparación root deja la cuenta sin nada propio en marcha
# (sin linger, sin crontab y sin procesos: quiet) y, después, corta las
# sesiones abiertas (pkill -u): ni una conexión ssh viva de un miembro
# quitado o con la llave cambiada, ni nada que dejara una shell de antes,
# siguen dentro. También mira con sshd -T si sshd lee llaves por otro
# camino que rodee la puerta, y avisa (sshd=…). ls solo lista las llaves
# (lo hace el propio usuario) y nunca crea ni cambia nada.
#
# Una cuenta que ya existe nunca vale si es root, del sistema, el propio
# administrador o tiene contraseña. Si la creó copysse (GECOS "copysse") se
# repara; una ajena no se toca, salvo con ADOPTAR=1 (--adopt), y nunca si
# puede hacerse root. La marca no sustituye a ninguna comprobación (el
# usuario puede ponérsela con chfn) y, al adoptar, se pone al final.
set -u
umask 077
MARK=@@copysse-hub-1@@
GECOS=copysse
# Grupos que dan root o algo equivalente: administración (sudo, wheel,
# admin, root), contenedores y máquinas virtuales (docker, lxd, incus,
# libvirt, microk8s), discos y memoria (disk, kmem), /etc/shadow (shadow) y,
# en Debian, /usr/local, que está en el PATH de root (staff).
ADMIN_GROUPS="sudo wheel admin root docker lxd incus incus-admin libvirt libvirtd microk8s disk kmem shadow staff"
# Lo que hace el usuario tiene un tope de tiempo (segundos) y de salida
# (bytes): otro proceso suyo podría tener abierta o llenar su salida.
USER_TIMEOUT=60
USER_OUTPUT=128
# ls imprime una línea por miembro: su salida tiene un tope propio.
USER_LIST_OUTPUT=16384
nl='
'

num() { case $1 in '' | *[!0-9]*) return 1 ;; esac; return 0; }

op=${1:-}
if [ "$op" = sudomode ]; then
	printf '%s\n' "$MARK"
	if [ "$(id -u)" = 0 ]; then
		echo root
	elif command -v sudo >/dev/null 2>&1; then
		if sudo -n true 2>/dev/null; then echo nopasswd; else echo password; fi
	else
		echo none
	fi
	exit 0
fi
user=${2:-}
hub=${3:-}
team=
member=
action=add
case $op in
provision)
	key=${4:-}
	adopt=${5:-}
	userscript=${6:-}
	;;
team)
	adopt=${4:-}
	userscript=${5:-}
	team=${6:-}
	member=${7:-}
	action=${8:-}
	maxstore=${9:-}
	key=${10:-}
	case $team in '' | *[!a-z0-9-]*) exit 10 ;; esac
	[ ${#team} -le 24 ] && [ "$user" = "copysse-$team" ] && [ "$adopt" = 0 ] || exit 10
	case $action in
	add | rm)
		case $member in '' | [!a-z0-9]* | *[!a-z0-9-]*) exit 10 ;; esac
		[ ${#member} -le 32 ] || exit 10
		case $maxstore in set:* | default:*) num "${maxstore#*:}" || exit 10 ;; *) exit 10 ;; esac
		;;
	ls) [ -z "$member" ] && [ "$maxstore" = keep ] || exit 10 ;;
	*) exit 10 ;;
	esac
	[ "$action" = add ] || [ -z "$key" ] || exit 10
	;;
*) exit 10 ;;
esac
case $user in '' | [!a-z_]* | *[!a-z0-9_-]*) exit 10 ;; esac
[ ${#user} -le 32 ] || exit 10
# El almacén: la misma lista que setup_team.sh, gate.sh y hub.sh.
case $hub in '' | /* | -* | *..* | . | ./* | */. | */./* | *[!A-Za-z0-9_./-]*) exit 10 ;; esac
case $hub in .ssh | .ssh/* | .copysse-gate | .copysse-gate/*) exit 10 ;; esac
if [ "$action" = add ]; then
	case $key in "ssh-ed25519 "* | "ecdsa-sha2-nistp"* | "sk-ssh-ed25519@openssh.com "* | "sk-ecdsa-sha2-nistp256@openssh.com "* | "ssh-rsa "*) ;; *) exit 10 ;; esac
	case $key in *[!A-Za-z0-9@.+/=\ -]*) exit 10 ;; esac
fi
case $adopt in 0 | 1) ;; *) exit 10 ;; esac
[ -n "$userscript" ] || exit 10
[ "$(id -u)" = 0 ] || exit 21

pwfield() { awk -F: -v u="$user" -v n="$1" '$1 == u { print $n; exit }' /etc/passwd; }
logindef() {
	v=$(awk -v k="$1" '$1 == k { print $2; exit }' /etc/login.defs 2>/dev/null)
	if num "$v"; then echo "$v"; else echo "$2"; fi
}

create() {
	shell=/bin/sh
	[ -x /bin/bash ] && [ -z "$team" ] && shell=/bin/bash
	if command -v useradd >/dev/null 2>&1; then
		useradd -m -c "$GECOS" -s "$shell" "$user" || exit 22
	elif command -v adduser >/dev/null 2>&1; then
		adduser -D -g "$GECOS" -s "$shell" "$user" || exit 22
	else
		exit 23
	fi
}

# haspass: la cuenta tiene una contraseña (o ninguna, que deja entrar sin
# ella). "*", "!", "!!" y "*LK*" son "sin contraseña"; "!" delante de un
# hash es una contraseña bloqueada, que sigue siendo una contraseña.
haspass() {
	pw=$(awk -F: -v u="$user" '$1 == u { print $2; exit }' /etc/shadow 2>/dev/null)
	case $pw in '*' | '!' | '!!' | '*LK*') return 1 ;; esac
	return 0
}

# privileged: puede hacerse root (grupo de administración, sudo o doas).
privileged() {
	for g in $(id -nG "$user"); do
		case " $ADMIN_GROUPS " in *" $g "*) return 0 ;; esac
	done
	sudorule || doasrule
}

# sudorule: sudo deja al usuario hacer algo. Falla de forma segura: solo una
# respuesta clara, una sola línea «no está permitido» (en inglés: LC_ALL=C),
# cuenta como no; una lista de reglas, un error o nada (LDAP o SSSD caídos,
# sudoers roto) cuentan como sí. El aviso de un nombre de equipo que no se
# resuelve no cambia la respuesta.
sudorule() {
	command -v sudo >/dev/null 2>&1 || return 1
	out=$(LC_ALL=C sudo -n -l -U "$user" 2>&1 | grep -v '^sudo: unable to resolve host')
	case $out in
	*"$nl"*) return 0 ;;
	"User $user is not allowed to run sudo on "* | "Sorry, user $user may not run sudo on "*) return 1 ;;
	esac
	return 0
}

# doasrule: alguna regla "permit" de doas nombra al usuario o a uno de sus
# grupos (:grupo).
doasrule() {
	ids=" $user $(id -nG "$user" | sed 's/[^ ][^ ]*/:&/g') "
	for f in /etc/doas.conf /etc/doas.d/*.conf; do
		[ -f "$f" ] || continue
		awk -v ids="$ids" '$1 == "permit" { for (i = 2; i <= NF; i++) if (index(ids, " " $i " ")) found = 1 }
			END { exit !found }' "$f" && return 0
	done
	return 1
}

# classify para, sin tocar nada, si la cuenta no puede ser la dedicada. La
# de copysse (marcada) sigue a dropgroups; la ajena, solo con --adopt.
classify() {
	uid=$(id -u "$user") || exit 24
	[ "$user" != root ] && [ "$uid" -ge "$(logindef UID_MIN 1000)" ] && [ "$uid" -le "$(logindef UID_MAX 60000)" ] || exit 27
	[ "$user" != "${SUDO_USER:-}" ] || exit 28
	[ "$created" = 1 ] && return 0
	haspass && exit 30
	[ "$(pwfield 5)" = "$GECOS" ] && return 0
	privileged && exit 31
	[ "$adopt" = 1 ] || exit 29
	adopted=1
}

# dropgroups saca a la cuenta de los grupos de administración secundarios.
# Si aun así puede hacerse root (su grupo principal, una regla de sudo o de
# doas que la nombra, o sudo no respondió claro), para (34) antes de darle
# la llave: eso no se arregla quitando grupos.
dropgroups() {
	for g in $ADMIN_GROUPS; do
		if id -nG "$user" | tr ' ' '\n' | grep -qx "$g"; then
			gpasswd -d "$user" "$g" >/dev/null 2>&1 || delgroup "$user" "$g" >/dev/null 2>&1
		fi
	done
	privileged && exit 34
}

# Sin contraseña válida ("*"): no se entra con contraseña, pero sí con la
# llave (con "!" algunos sshd sin PAM rechazan también la llave).
lockpass() {
	if command -v usermod >/dev/null 2>&1; then
		usermod -p '*' "$user" >/dev/null 2>&1
	elif command -v chpasswd >/dev/null 2>&1; then
		printf '%s:*\n' "$user" | chpasswd -e >/dev/null 2>&1
	fi
	locked=1
	haspass && locked=0
}

# limit es el tope de tiempo de lo que hace el usuario: timeout de coreutils
# o de busybox, si entiende «-s KILL SEGUNDOS» (si no, no hay tope).
limit=
if command -v timeout >/dev/null 2>&1 && timeout -s KILL 5 true 2>/dev/null; then
	limit="timeout -s KILL $USER_TIMEOUT"
fi

# asuser ejecuta el script $1 con sh como el usuario, sin privilegios y con
# el tope de tiempo. setpriv solo vale el de util-linux (el de busybox no
# cambia de usuario): se prueba antes.
asuser() {
	if command -v runuser >/dev/null 2>&1; then
		$limit runuser -u "$user" -- sh -c "$1"
	elif command -v setpriv >/dev/null 2>&1 && setpriv --reuid="$uid" --regid="$gid" --init-groups -- true 2>/dev/null; then
		$limit setpriv --reuid="$uid" --regid="$gid" --init-groups -- sh -c "$1"
	elif command -v su >/dev/null 2>&1; then
		$limit su -s /bin/sh -c "$1" "$user"
	else
		exit 32
	fi
}

# userpart hace lo de dentro de la carpeta como el usuario. Otro proceso suyo
# puede escribir en su salida o tenerla abierta (/proc/PID/fd/1): root solo
# lee de ella USER_OUTPUT bytes, con el tope de tiempo, y su código de
# salida llega por un archivo de root. Sus errores nunca llegan al
# administrador, y de lo que imprime solo cuenta key_added.
userpart() {
	work=$(mktemp -d) || exit 35
	trap 'rm -rf "$work"' EXIT
	trap 'exit 1' HUP INT TERM
	cap=$USER_OUTPUT
	[ "$action" = ls ] && cap=$USER_LIST_OUTPUT
	{
		userinput | asuser "$userscript" 2>/dev/null
		echo "$?" >"$work/rc"
	} | $limit head -c "$cap" >"$work/out"
	rc=$(cat "$work/rc" 2>/dev/null)
	case $rc in 0) ;; 10 | 25 | 26 | 32 | 36) exit "$rc" ;; *) exit 35 ;; esac
	added=$(flag key_added)
	removed=$(flag removed)
	replaced=$(flag replaced)
	keys2=$(flag keys2)
	members=$(sed -n 's/^members=\([0-9][0-9]*\)$/\1/p' "$work/out")
	dropped=$(sed -n 's/^dropped=\([0-9][0-9]*\)$/\1/p' "$work/out")
	maxset=$(sed -n 's/^max_store=\([0-9][0-9]*\)$/\1/p' "$work/out")
}

# flag NOMBRE es 1 si el usuario imprimió NOMBRE=1, y si no 0.
flag() {
	if grep -qx "$1=1" "$work/out"; then echo 1; else echo 0; fi
}

# userinput es lo que recibe el script del usuario por stdin.
userinput() {
	if [ -n "$team" ]; then
		printf '%s\n' "$home" "$hub" "$team" "$member" "$action" "$key" "$maxstore"
	else
		printf '%s\n%s\n%s\n' "$home" "$hub" "$key"
	fi
}

# owned: p es de tipo t (d o f), del usuario y con el modo m, sin seguir
# enlaces (find no sigue el punto de partida).
owned() { [ -n "$(find "$2" -maxdepth 0 -type "$1" -user "$user" -perm "$3" 2>/dev/null)" ]; }

# verify mira, sin seguir enlaces, lo que dejó el usuario.
verify() {
	p=$home
	for c in $(printf '%s\n' "$hub" | tr '/' ' '); do
		p=$p/$c
		[ -L "$p" ] && exit 25
	done
	for p in "$home" "$home/.ssh" "$home/.ssh/authorized_keys"; do
		[ -L "$p" ] && exit 25
	done
	owned d "$home" 700 && owned d "$home/.ssh" 700 && owned f "$home/.ssh/authorized_keys" 600 &&
		owned d "$home/$hub" 700 || exit 26
	[ -n "$team" ] || return 0
	for p in "$home/.copysse-gate" "$home/.copysse-gate/gate.sh" "$home/.copysse-gate/hub.sh"; do
		[ -L "$p" ] && exit 25
	done
	[ -L "$home/.copysse-gate/max_store" ] && exit 25
	owned d "$home/.copysse-gate" 700 && owned f "$home/.copysse-gate/gate.sh" 600 &&
		owned f "$home/.copysse-gate/hub.sh" 600 && owned f "$home/.copysse-gate/max_store" 600 || exit 26
}

# teamshell deja /bin/sh como shell del usuario del grupo: sshd ejecuta la
# puerta con ella, y sh no lee archivos de arranque al recibir una orden
# (bash, en cambio, leería ~/.bashrc). Si no se puede, 37.
teamshell() {
	[ -n "$team" ] && [ "$(pwfield 7)" != /bin/sh ] || return 0
	command -v usermod >/dev/null 2>&1 && usermod -s /bin/sh "$user" >/dev/null 2>&1
	[ "$(pwfield 7)" = /bin/sh ] || exit 37
}

# quiet deja la cuenta del grupo sin nada propio en marcha antes de tocar su
# carpeta: una cuenta que ya existía (creada antes en modo personal, o una
# carpeta reutilizada) pudo dejar algo que reescriba la puerta. Sin linger
# (sus unidades de systemd no arrancan solas), sin crontab y sin procesos.
# linger=off, o off_failed si sigue activo.
quiet() {
	linger=off
	lf=/var/lib/systemd/linger/$user
	if [ -e "$lf" ]; then
		command -v loginctl >/dev/null 2>&1 && loginctl disable-linger "$user" >/dev/null 2>&1
		[ -e "$lf" ] && linger=off_failed
	fi
	if command -v crontab >/dev/null 2>&1; then
		crontab -u "$user" -r >/dev/null 2>&1 </dev/null
	fi
	cutoff
}

# cutoff corta las sesiones abiertas del usuario del grupo: después de
# cambiar authorized_keys, una conexión viva (o un ControlMaster) de un
# miembro quitado o con la llave cambiada no le deja seguir dentro. Los
# demás miembros solo tienen que reconectar. cut=1 si se pudo (pkill sale
# con 1 si no había ninguna); sin pkill ni un ps que entienda -u, cut=0 y
# copysse avisa.
cutoff() {
	cut=1
	[ -n "$team" ] || return 0
	if command -v pkill >/dev/null 2>&1; then
		pkill -KILL -u "$user" >/dev/null 2>&1
		[ $? -le 1 ] && return 0
	fi
	pids=$(ps -o pid= -u "$user" 2>/dev/null) || { cut=0; return 0; }
	for p in $pids; do kill -KILL "$p" 2>/dev/null; done
	return 0
}

# sshdcheck mira con sshd -T cómo trata sshd al usuario del grupo: si lee
# llaves de otro archivo además de ~/.ssh/authorized_keys (keysfile), si las
# saca de un programa (keyscommand) o de una autoridad (ca), o si deja poner
# variables de entorno (userenv), la puerta se podría rodear. Solo avisa:
# sshd=ok, la lista de lo que falla o na si no se puede mirar.
sshdcheck() {
	sshd=na
	bin=$(command -v sshd 2>/dev/null) || bin=/usr/sbin/sshd
	[ -x "$bin" ] || return 0
	conf=$("$bin" -T -C "user=$user,host=x,addr=127.0.0.1" 2>/dev/null </dev/null) || return 0
	[ -n "$conf" ] || return 0
	sshd=$(printf '%s\n' "$conf" | awk '
		{ k = tolower($1); v = tolower($2) }
		k == "authorizedkeysfile" { f = substr($0, length($1) + 2) }
		k == "authorizedkeyscommand" && v != "none" { w = w ",keyscommand" }
		k == "trustedusercakeys" && v != "none" { w = w ",ca" }
		k == "permituserenvironment" && v != "no" { w = w ",userenv" }
		END {
			if (f != ".ssh/authorized_keys" && f != "%h/.ssh/authorized_keys") w = w ",keysfile"
			if (w == "") print "ok"; else print substr(w, 2)
		}')
}

# listmembers es «setup team … ls»: las llaves del grupo, que lee el propio
# usuario. No crea la cuenta ni cambia nada; una que no existe da 38.
listmembers() {
	id "$user" >/dev/null 2>&1 || exit 38
	classify
	home=$(pwfield 6)
	case $home in /?*) ;; *) exit 24 ;; esac
	[ -L "$home" ] && exit 25
	gid=$(id -g "$user") || exit 24
	userpart
	grep -qx 'end=1' "$work/out" || exit 35
	printf '%s\n' "$MARK"
	sed -n -e '/^member=[a-z0-9][a-z0-9-]\{0,31\}$/p' -e '/^others=[0-9][0-9]*$/p' \
		-e '/^keys2=[01]$/p' -e '/^max_store=[0-9][0-9]*$/p' "$work/out"
	exit 0
}

# mark marca como de copysse la cuenta adoptada, cuando todo lo demás salió
# bien: si algo falla antes, sigue siendo ajena.
mark() {
	[ "$adopted" = 1 ] || return 0
	usermod -c "$GECOS" "$user" >/dev/null 2>&1 || exit 33
}

created=0
adopted=0
[ "$action" = ls ] && listmembers
id "$user" >/dev/null 2>&1 || { create; created=1; }
classify
home=$(pwfield 6)
case $home in /?*) ;; *) exit 24 ;; esac
[ -L "$home" ] && exit 25
gid=$(id -g "$user") || exit 24
dropgroups
lockpass
teamshell
[ -z "$team" ] || quiet
userpart
verify
cutoff
[ -z "$team" ] || sshdcheck

linger=${linger:-skip}
if [ -z "$team" ]; then
	linger=na
	if command -v loginctl >/dev/null 2>&1; then
		if loginctl enable-linger "$user" >/dev/null 2>&1; then linger=on; else linger=failed; fi
	fi
fi
mark

# sudo=0 siempre: una cuenta que puede hacerse root ya paró en dropgroups.
printf '%s\n' "$MARK"
printf 'created=%s\nadopted=%s\nkey_added=%s\nlocked=%s\nsudo=0\nlinger=%s\nhome=%s\nshell=%s\n' \
	"$created" "$adopted" "$added" "$locked" "$linger" "$home" "$(pwfield 7)"
[ -z "$team" ] || printf 'removed=%s\nreplaced=%s\nmembers=%s\ndropped=%s\ncut=%s\nkeys2=%s\nsshd=%s\nmax_store=%s\n' \
	"$removed" "$replaced" "${members:-0}" "${dropped:-0}" "$cut" "$keys2" "$sshd" "${maxset:--}"
