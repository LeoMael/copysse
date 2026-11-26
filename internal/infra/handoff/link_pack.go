package handoff

import (
	"bufio"
	"context"
	"fmt"
	"io"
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

// installScript sube el binario por stdin a ~/.local/bin/copysse (0700),
// comprueba que se ejecuta allí y lo pone en su sitio con mv. Es fijo: no
// recibe argumentos. El temporal se llama copysse.new.PID: con otro nombre,
// el binario se tomaría por el lanzador de una cuenta (launcher.Main).
const installScript = `umask 077; d="$HOME/.local/bin"; mkdir -p "$d" || exit 1; t="$d/copysse.new.$$"; ` +
	`cat > "$t" && chmod 700 "$t" && "$t" version >/dev/null 2>&1 && mv -f "$t" "$d/copysse" && ` +
	`printf '%s\n%s\n' '` + domain.HandoffMark + `' "$d/copysse" && exit 0; rm -f "$t"; exit 1`

// Install sube binary al servidor y devuelve dónde quedó.
func (l Link) Install(ctx context.Context, s domain.Server, binary string) (string, error) {
	f, err := openRegular(binary)
	if err != nil {
		return "", err
	}
	defer f.Close()
	var out strings.Builder
	code, err := l.SSH.ExecShared(ctx, s, []string{"sh", "-c", installScript}, f, &limitedWriter{w: &out, max: 4 << 10})
	if err != nil {
		return "", err
	}
	_, after, ok := strings.Cut(out.String(), domain.HandoffMark+"\n")
	path := strings.TrimSpace(after)
	if code != 0 || !ok || !strings.HasPrefix(path, "/") || strings.ContainsAny(path, " \t'\"$`\\") {
		return "", fmt.Errorf("%w: no se pudo instalar copysse en el servidor (¿mismo sistema y arquitectura?)",
			app.ErrEnvIncomplete)
	}
	return path, nil
}
