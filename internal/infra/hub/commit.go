package hub

import (
	"archive/tar"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Commit sube en una sola llamada ssh un tar con los objetos nuevos, las
// entregas de cuenta, el índice cifrado y la lista de lo que sobra (en el
// usuario de un grupo, en piezas: frames.go). El script lo deja en tmp/,
// toma el candado, comprueba que HEAD sigue en c.BaseRev y solo entonces lo
// mueve todo y reemplaza HEAD con mv.
func (c Client) Commit(ctx context.Context, s domain.Server, space string, cm app.HubCommit) (int, error) {
	if err := checkCommit(space, cm); err != nil {
		return 0, err
	}
	write, args := writeCommitTar, []string{space, strconv.Itoa(cm.BaseRev), cm.IndexSHA, c.lockWait()}
	if s.Team != "" {
		if cm.PlainIndex {
			return 0, fmt.Errorf("%w: el espacio de un grupo va siempre cifrado", app.ErrMisconfig)
		}
		if len(cm.Creds) > 0 {
			return 0, fmt.Errorf("%w: las cuentas nunca van a un grupo", app.ErrUsage)
		}
		write, args = writeCommitFrames, append(args, "frames")
	}
	pr, pw := io.Pipe()
	wrote := make(chan struct{})
	go func() {
		defer close(wrote)
		pw.CloseWithError(write(pw, cm))
	}()
	out, err := c.small(ctx, s, "commit", args, pr, maxSmall)
	// No se vuelve hasta que la gorutina cierra lo que lee: quien llama borra
	// entonces su carpeta temporal (en Windows, con un archivo abierto falla).
	_ = pr.Close()
	<-wrote
	if err != nil {
		return 0, err
	}
	rev, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || rev != cm.BaseRev+1 {
		return 0, fmt.Errorf("%w: el servidor confirmó una revisión inesperada", app.ErrIntegrity)
	}
	return rev, nil
}

func checkCommit(space string, cm app.HubCommit) error {
	if err := domain.ValidStoreSpace(space); err != nil {
		return err
	}
	if cm.BaseRev < 0 || len(cm.Index) == 0 || !domain.ValidObject(cm.IndexSHA) || sum(cm.Index) != cm.IndexSHA {
		return fmt.Errorf("%w: confirmación sin índice válido", app.ErrMisconfig)
	}
	return checkUploads(cm)
}

func checkUploads(cm app.HubCommit) error {
	for _, u := range cm.Objects {
		if !validDrop("objects/" + u.Name) {
			return fmt.Errorf("objeto no válido: %q", u.Name)
		}
	}
	for _, u := range cm.Creds {
		if !domain.ValidCredObject(u.Name) {
			return fmt.Errorf("entrega no válida: %q", u.Name)
		}
	}
	for _, d := range cm.Drop {
		if !validDrop(d) {
			return fmt.Errorf("no se puede borrar %q", d)
		}
	}
	return nil
}

func validDrop(d string) bool {
	if n, ok := strings.CutPrefix(d, "objects/"); ok {
		sha, ok := strings.CutSuffix(n, ".age")
		if !ok {
			sha, ok = strings.CutSuffix(n, ".copysse")
		}
		return ok && domain.ValidObject(sha)
	}
	if n, ok := strings.CutPrefix(d, "credenciales/"); ok {
		return domain.ValidCredObject(strings.TrimSuffix(n, ".taken"))
	}
	return false
}

// writeCommitTar escribe el tar de la confirmación (nombres planos, 0600).
func writeCommitTar(w io.Writer, cm app.HubCommit) error {
	tw := tar.NewWriter(w)
	now := time.Now()
	for _, d := range []string{"objects/", "credenciales/"} {
		if err := tw.WriteHeader(&tar.Header{Name: d, Typeflag: tar.TypeDir, Mode: 0o700, ModTime: now}); err != nil {
			return err
		}
	}
	for _, set := range []struct {
		dir string
		ups []app.HubUpload
	}{{"objects/", cm.Objects}, {"credenciales/", cm.Creds}} {
		for _, u := range set.ups {
			if err := tarFile(tw, set.dir+u.Name, u.Path, now); err != nil {
				return err
			}
		}
	}
	index := "index.age"
	if cm.PlainIndex {
		index = "index.json"
	}
	if err := tarBytes(tw, index, cm.Index, now); err != nil {
		return err
	}
	drop := strings.Join(cm.Drop, "\n")
	if drop != "" {
		drop += "\n"
	}
	if err := tarBytes(tw, "drop", []byte(drop), now); err != nil {
		return err
	}
	return tw.Close()
}

func tarFile(tw *tar.Writer, name, path string, now time.Time) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: fi.Size(), ModTime: now}); err != nil {
		return err
	}
	_, err = io.Copy(tw, f)
	return err
}

func tarBytes(tw *tar.Writer, name string, b []byte, now time.Time) error {
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(b)), ModTime: now}); err != nil {
		return err
	}
	_, err := io.Copy(tw, bytes.NewReader(b))
	return err
}
