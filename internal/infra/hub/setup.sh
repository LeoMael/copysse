# copysse: preparación del usuario dedicado en el servidor (docs/SERVIDOR.md,
# «Usuario dedicado en el servidor»). Se ejecuta como:
#   sh -c "<este script>" setup sudomode                 (como el administrador)
#   [sudo -S -p ''] sh -c "<este script>" setup provision USUARIO ALMACÉN LLAVE (como root)
# La contraseña de sudo, si hace falta, la lee sudo de stdin; nunca va en argv.
set -u
umask 077
MARK=@@copysse-hub-1@@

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
[ "$op" = provision ] || exit 10
user=${2:-}
hub=${3:-}
key=${4:-}
case $user in '' | [!a-z_]* | *[!a-z0-9_-]*) exit 10 ;; esac
[ ${#user} -le 32 ] || exit 10
case $hub in '' | /* | -* | *..*) exit 10 ;; esac
case $hub in *[!A-Za-z0-9_./-]*) exit 10 ;; esac
case $key in "ssh-ed25519 "* | "ecdsa-sha2-nistp"* | "sk-ssh-ed25519@openssh.com "* | "sk-ecdsa-sha2-nistp256@openssh.com "* | "ssh-rsa "*) ;; *) exit 10 ;; esac
case $key in *[!A-Za-z0-9@.+/=\ -]*) exit 10 ;; esac
[ "$(id -u)" = 0 ] || exit 21

created=0
if ! id "$user" >/dev/null 2>&1; then
	shell=/bin/sh
	[ -x /bin/bash ] && shell=/bin/bash
	if command -v useradd >/dev/null 2>&1; then
		useradd -m -s "$shell" "$user" || exit 22
	elif command -v adduser >/dev/null 2>&1; then
		adduser -D -s "$shell" "$user" || exit 22
	else
		exit 23
	fi
	created=1
fi

# Sin contraseña válida ("*"): no se entra con contraseña, pero sí con la
# llave (con "!" algunos sshd sin PAM rechazan también la llave).
if command -v usermod >/dev/null 2>&1; then
	usermod -p '*' "$user" >/dev/null 2>&1
elif command -v chpasswd >/dev/null 2>&1; then
	printf '%s:*\n' "$user" | chpasswd -e >/dev/null 2>&1
fi
pw=$(awk -F: -v u="$user" '$1 == u { print $2 }' /etc/shadow 2>/dev/null)
locked=0
case $pw in '*'* | '!'*) locked=1 ;; esac

home=$(awk -F: -v u="$user" '$1 == u { print $6 }' /etc/passwd)
ushell=$(awk -F: -v u="$user" '$1 == u { print $7 }' /etc/passwd)
case $home in /?*) ;; *) exit 24 ;; esac
group=$(id -gn "$user")

# Sin sudo: fuera de los grupos de administración habituales.
for g in sudo wheel admin; do
	if id -nG "$user" | tr ' ' '\n' | grep -qx "$g"; then
		gpasswd -d "$user" "$g" >/dev/null 2>&1 || delgroup "$user" "$g" >/dev/null 2>&1
	fi
done
hassudo=0
id -nG "$user" | tr ' ' '\n' | grep -qxE 'sudo|wheel|admin' && hassudo=1
if command -v sudo >/dev/null 2>&1 && sudo -l -U "$user" 2>/dev/null | grep -q '^ *(.*)'; then hassudo=1; fi

# Nunca se sigue un enlace simbólico como root (el usuario podría apuntarlo
# a cualquier archivo del sistema).
for p in "$home" "$home/.ssh" "$home/.ssh/authorized_keys" "$home/$hub"; do
	[ -L "$p" ] && exit 25
done
mkdir -p "$home" && chown "$user:$group" "$home" && chmod 700 "$home" || exit 26
mkdir -p "$home/.ssh" && chmod 700 "$home/.ssh" || exit 26
ak=$home/.ssh/authorized_keys
[ -e "$ak" ] || : >"$ak"
chmod 600 "$ak"
added=0
if ! grep -qxF -- "$key" "$ak"; then
	printf '%s\n' "$key" >>"$ak" || exit 26
	added=1
fi
chown -R "$user:$group" "$home/.ssh" || exit 26
mkdir -p "$home/$hub" && chmod 700 "$home/$hub" && chown "$user:$group" "$home/$hub" || exit 26

linger=na
if command -v loginctl >/dev/null 2>&1; then
	if loginctl enable-linger "$user" >/dev/null 2>&1; then linger=on; else linger=failed; fi
fi

printf '%s\n' "$MARK"
printf 'created=%s\nkey_added=%s\nlocked=%s\nsudo=%s\nlinger=%s\nhome=%s\nshell=%s\n' \
	"$created" "$added" "$locked" "$hassudo" "$linger" "$home" "$ushell"
