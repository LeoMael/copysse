package handoff

import (
	"bufio"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Piezas de lo que viaja (los nombres y los topes son de app).
const (
	partSnapshot = app.PartSnapshot
	partChat     = app.PartChat
	partToken    = app.PartToken
	partBack     = app.PartBack
)

func filePart(i int) string { return app.FilePart(i) }

// Pack trae la vuelta a dir: la cabecera, back y chat.copysse.
func (l Link) Pack(ctx context.Context, s domain.Server, bin, id, dir string) (*domain.HandoffBackInfo, error) {
	if err := domain.ValidHandoffID(id); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	pr, pw := io.Pipe()
	done := make(chan error, 1)
	go func() {
		code, err := l.SSH.ExecShared(ctx, s, argv(s, bin, "pack", id), nil, pw)
		if err == nil && code != 0 {
			err = fmt.Errorf("el servidor terminó con código %d", code)
		}
		pw.CloseWithError(err)
		done <- err
	}()
	back, err := readPack(bufio.NewReader(pr), dir)
	_ = pr.Close()
	if err != nil {
		cancel() // lo que llega no vale: no se espera a que el servidor acabe
	}
	if werr := <-done; err == nil && werr != nil {
		err = werr
	}
	if err != nil {
		return nil, err
	}
	if back.ID != id {
		return nil, fmt.Errorf("%w: la vuelta no es del traspaso %s", app.ErrIntegrity, id)
	}
	return back, nil
}

// readPack lee lo que sigue a la marca: un sobre de error o el tar.
func readPack(br *bufio.Reader, dir string) (*domain.HandoffBackInfo, error) {
	if err := SkipToMark(br); err != nil {
		return nil, err
	}
	if b, err := br.Peek(1); err == nil && b[0] == '{' {
		return nil, decodeReply(bufio.NewReader(io.MultiReader(strings.NewReader(domain.HandoffMark+"\n"), br)), 1, nil)
	}
	var back domain.HandoffBackInfo
	got, err := readParts(br, dir, &back, app.BackParts)
	if err != nil {
		return nil, err
	}
	for _, name := range []string{partBack, partChat} {
		if got[name] == "" {
			return nil, fmt.Errorf("%w: falta %s en la vuelta", errWire, name)
		}
	}
	if err := rename(got[partBack], filepath.Join(dir, partBack)); err != nil {
		return nil, err
	}
	return &back, rename(got[partChat], filepath.Join(dir, partChat))
}

// installScript sube el binario por stdin a ~/.local/bin/copysse (0700) y
// lo pone en su sitio con mv solo si:
//   - $HOME (resuelto con cd -P: puede ser un enlace, p. ej. a /data/yo),
//     ~/.local y ~/.local/bin son carpetas de verdad de este usuario que
//     nadie más puede escribir (si no, otro usuario podría cambiar el
//     copysse que luego lee la llave del traspaso): si no, código 3;
//   - ninguna tiene una ACL (ac: el «+» de ls -ld, o entradas con nombre en
//     getfacl, también las default: con una ACL, los bits de grupo son la
//     máscara y no dicen quién escribe; revisión R2-5);
//   - la escritura de grupo es solo la del grupo privado del usuario (pg;
//     umask 002 de las distribuciones con un grupo por usuario): se llama
//     como él, es su grupo principal, es el único con ese gid, no tiene
//     miembros y no es el principal de nadie más. Y eso se tiene que poder
//     ver entero (ns): las cuentas y los grupos solo salen de files,
//     systemd o altfiles (sss vale solo sin sssd corriendo: con
//     enumerate=false, getent no enumera lo de sssd), y el usuario sale en
//     la lista. Sin getent, o ante la duda, no vale. La de otros, nunca;
//   - el sha256 de lo que llegó es $1, el de este equipo: si no, código 4;
//   - se ejecuta allí (antes de ponerlo en su sitio y, otra vez, ya puesto).
//
// Si ya había un copysse, antes deja su copia en copysse.prev (cp -P: si era
// un enlace, se copia el enlace) y, si el nuevo no arranca en su sitio, lo
// devuelve (código 5; 6 si tampoco pudo devolverlo). Un copysse que no es un
// archivo ni un enlace a un archivo no se toca, ni se sigue si copysse.prev es
// una carpeta: mv metería dentro lo que se mueve (código 7). Si el que se usa
// ($2; «-», ninguno) está en otra carpeta, tampoco: subir aquí no cambiaría el
// que se usa (código 8). Los copysse.new.PID y copysse.prev.PID que dejara una
// orden cortada hace más de una hora se barren. `copysse version` tiene 20 s:
// uno que se cuelga se mata y no arranca. Ni así, ni si cortan la orden (HUP,
// TERM…), quedan procesos ni temporales.
//
// Es fijo: sus argumentos son el sha256 (64 cifras hexadecimales, ya validadas)
// y la ruta del copysse que se usa (validada por la sonda). El temporal se llama copysse.new.PID: con otro nombre, el
// binario se tomaría por el lanzador de una cuenta (launcher.Main).
//
// Va en una sola línea y es POSIX: la shell de entrada del servidor la cita
// entera.
const installScript = `umask 077; u=$(id -un) && g=$(id -g) || exit 1; ` +
	`h=$(cd -P -- "$HOME" 2>/dev/null && pwd -P) || exit 3; d="$h/.local/bin"; ` +
	`ac() { case "$(ls -ld "$1" | awk '{print $1}')" in *+*) return 0;; esac; ` +
	`command -v getfacl >/dev/null 2>&1 || return 1; ` +
	`[ -n "$(getfacl -- "$1" 2>/dev/null | awk -F: '/^#/ { next } { sub(/^default:/, "") } ` +
	`($1 == "user" || $1 == "group") && $2 != ""')" ]; }; ` +
	`ns() { [ -e /etc/nsswitch.conf ] || return 0; s=; [ -e /var/lib/sss/pipes/nss ] && s=1; ` +
	`[ "$(awk -v s="$s" '{ sub(/#.*/, ""); k = $0; sub(/:.*/, "", k); gsub(/[ \t]/, "", k) } ` +
	`k == "passwd" || k == "group" || k == "initgroups" { v = $0; sub(/^[^:]*:/, "", v); n = split(v, w, " "); if (n == 0) b = 1; ` +
	`for (i = 1; i <= n; i++) if (w[i] !~ /^\[/ && w[i] != "files" && w[i] != "systemd" && w[i] != "altfiles" && ` +
	`!(w[i] == "sss" && s == "")) b = 1; f[k] = 1 } ` +
	`END { if (!b && f["passwd"] && f["group"]) print "ok" }' /etc/nsswitch.conf)" = ok ]; }; ` +
	`pg() { [ "$(id -gn)" = "$u" ] && [ "$(ls -ldn "$1" | awk '{print $4}')" = "$g" ] && ns || return 1; ` +
	`[ "$(getent group 2>/dev/null | awk -F: -v g="$g" -v u="$u" '$3 == g { n++; if ($1 != u || ($4 != "" && $4 != u)) b = 1 } ` +
	`END { if (n == 1 && !b) print "ok" }')" = ok ] && ` +
	`[ "$(getent passwd 2>/dev/null | awk -F: -v g="$g" -v u="$u" '$4 == g { if ($1 == u) m = 1; else b = 1 } ` +
	`END { if (m && !b) print "ok" }')" = ok ]; }; ` +
	`for x in "$h" "$h/.local" "$d"; do [ -d "$x" ] || [ -L "$x" ] || mkdir "$x" || exit 1; ` +
	`if [ -L "$x" ] || [ ! -O "$x" ] || [ -n "$(find "$x" -prune -perm -002)" ] || ac "$x"; then exit 3; fi; ` +
	`if [ -n "$(find "$x" -prune -perm -020)" ] && ! pg "$x"; then exit 3; fi; done; t="$d/copysse.new.$$"; ` +
	`c="$d/copysse"; p="$d/copysse.prev"; b=; if [ -d "$p" ] || [ -d "$c" ]; then exit 7; fi; ` +
	`if [ "$2" != - ] && [ "$(cd -P -- "$(dirname -- "$2")" 2>/dev/null && pwd -P)" != "$d" ]; then exit 8; fi; ` +
	`for x in "$d"/copysse.new.* "$d"/copysse.prev.*; do case "${x##*.}" in "" | *[!0-9]*) continue;; esac; ` +
	`if [ ! -d "$x" ] || [ -L "$x" ]; then find "$x" -prune -mmin +60 -exec rm -f {} \; 2>/dev/null; fi; done; ` +
	`q=; trap '[ -z "$q" ] || kill -9 "$q" 2>/dev/null; rm -f "$t" "$p.$$"; exit 1' HUP INT TERM PIPE; ` +
	`v() { "$1" version >/dev/null 2>&1 </dev/null & q=$!; n=0; while kill -0 "$q" 2>/dev/null; do ` +
	`[ "$n" -lt 200 ] || { kill -9 "$q" 2>/dev/null; break; }; n=$((n + 1)); sleep 0.1 2>/dev/null || { sleep 1; n=$((n + 9)); }; done; ` +
	`r=0; wait "$q" 2>/dev/null || r=1; q=; return "$r"; }; ` +
	`cat > "$t" || { rm -f "$t"; exit 1; }; ` +
	`s=$( (sha256sum "$t" 2>/dev/null || shasum -a 256 "$t") | cut -d' ' -f1); ` +
	`[ "$s" = "$1" ] || { rm -f "$t"; exit 4; }; ` +
	`chmod 700 "$t" && v "$t" || { rm -f "$t"; exit 1; }; ` +
	`if [ -f "$c" ] || [ -L "$c" ]; then b=1; rm -f "$p.$$"; cp -pP "$c" "$p.$$" && mv -f "$p.$$" "$p" || ` +
	`{ rm -f "$t" "$p.$$"; exit 1; }; elif [ -e "$c" ]; then rm -f "$t"; exit 1; fi; ` +
	`mv -f "$t" "$c" || { rm -f "$t"; exit 1; }; ` +
	`if v "$c"; then printf '%s\n%s\n' '` + domain.HandoffMark + `' "$c"; exit 0; fi; ` +
	`if [ -z "$b" ]; then rm -f "$c"; exit 1; fi; cp -pP "$p" "$p.$$" && mv -f "$p.$$" "$c" || exit 6; exit 5`

// Install sube binary al servidor y devuelve dónde quedó. Con inUse (el que se
// usa allí), solo si está donde se sube.
func (l Link) Install(ctx context.Context, s domain.Server, binary, inUse string) (string, error) {
	f, err := openRegular(binary)
	if err != nil {
		return "", err
	}
	defer f.Close()
	sum, err := fileSHA(f)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	cmd := []string{"sh", "-c", installScript, "copysse-install", sum, cmp.Or(inUse, "-")}
	code, err := l.SSH.ExecShared(ctx, s, cmd, f, &limitedWriter{w: &out, max: 4 << 10})
	if err != nil {
		return "", err
	}
	_, after, ok := strings.Cut(out.String(), domain.HandoffMark+"\n")
	path := strings.TrimSpace(after)
	if code != 0 || !ok || !strings.HasPrefix(path, "/") || strings.ContainsAny(path, " \t'\"$`\\") {
		return "", installError(code)
	}
	return path, nil
}

// fileSHA es el sha256 de f (en hexadecimal); deja f al principio.
func fileSHA(f *os.File) (string, error) {
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func installError(code int) error {
	switch code {
	case 3:
		return fmt.Errorf("%w: no instalo copysse en ~/.local/bin del servidor: esa carpeta (o ~/.local, o tu $HOME) "+
			"es de otro usuario, es un enlace, tiene una ACL o la pueden escribir otros (el grupo solo vale si es tu grupo "+
			"privado y se puede comprobar; arréglalo con «chmod go-w» y «setfacl -b» allí)", app.ErrEnvIncomplete)
	case 4:
		return fmt.Errorf("%w: el copysse que llegó al servidor no es el que se subió (sha256 distinto): no se instaló",
			app.ErrIntegrity)
	case 5:
		return fmt.Errorf("%w: el copysse nuevo no arranca en el servidor: se dejó el que había", app.ErrEnvIncomplete)
	case 7:
		return fmt.Errorf("%w: en ~/.local/bin del servidor, copysse o copysse.prev es una carpeta (o un enlace a una): quítala "+
			"para poder instalarlo", app.ErrEnvIncomplete)
	case 8:
		return fmt.Errorf("%w: el copysse que se usa en el servidor no está en el ~/.local/bin de ese usuario: actualízalo allí "+
			"(subir otro no cambiaría el que se usa)", app.ErrEnvIncomplete)
	case 6:
		return fmt.Errorf("%w: el copysse nuevo no arranca en el servidor y no se pudo devolver el que había: su copia está "+
			"en ~/.local/bin/copysse.prev", app.ErrEnvIncomplete)
	}
	return fmt.Errorf("%w: no se pudo instalar copysse en el servidor (¿mismo sistema y arquitectura?)", app.ErrEnvIncomplete)
}
