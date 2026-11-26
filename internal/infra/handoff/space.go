package handoff

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/secretwrite"
)

// stateDir es la carpeta de los traspasos dentro del almacén (§2.1).
const stateDir = "handoffs"

// Space es app.HandoffSpace: el lado del servidor. Todo en el $HOME del
// usuario de copysse, 0700/0600, nada en /tmp y sin seguir enlaces.
type Space struct {
	// Home es el $HOME ("" = os.UserHomeDir).
	Home string
}

var _ app.HandoffSpace = Space{}

func (s Space) home() (string, error) {
	if s.Home != "" {
		return s.Home, nil
	}
	return os.UserHomeDir()
}

// HubPath es la carpeta del almacén (con «~/» = el $HOME).
func (s Space) HubPath(hubDir string) (string, error) {
	if hubDir == "" {
		hubDir = domain.DefaultHubDir
	}
	if err := domain.ValidHubDir(hubDir); err != nil {
		return "", err
	}
	home, err := s.home()
	if err != nil {
		return "", err
	}
	if rest, ok := strings.CutPrefix(hubDir, "~/"); ok {
		return filepath.Join(home, rest), nil
	}
	return hubDir, nil
}

// states es <almacén>/handoffs, creada con 0700 si falta.
func (s Space) states(hubDir string) (string, error) {
	hub, err := s.HubPath(hubDir)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(hub, stateDir)
	for _, d := range []string{hub, dir} {
		if err := privateDir(d); err != nil {
			return "", err
		}
	}
	return dir, nil
}

// privateDir crea d con 0700 o comprueba que es una carpeta de verdad (no
// un enlace) y la deja en 0700.
func privateDir(d string) error {
	err := os.Mkdir(d, 0o700)
	if err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	fi, err := os.Lstat(d)
	if err != nil {
		return err
	}
	if !fi.IsDir() {
		return fmt.Errorf("%s no es una carpeta (¿un enlace?): no la uso", d)
	}
	return os.Chmod(d, 0o700)
}

// Scratch es una carpeta privada para lo que llega, dentro del almacén.
func (s Space) Scratch(hubDir, id string) (string, func(), error) {
	dir, err := s.states(hubDir)
	if err != nil {
		return "", nil, err
	}
	tmp, err := os.MkdirTemp(dir, "in-"+id+"-")
	if err != nil {
		return "", nil, err
	}
	return tmp, func() { _ = os.RemoveAll(tmp) }, nil
}

// workRoot es ~/copysse-work (0700, una carpeta de verdad).
func (s Space) workRoot() (string, error) {
	home, err := s.home()
	if err != nil {
		return "", err
	}
	root := filepath.Join(home, domain.WorkRoot)
	return root, privateDir(root)
}

func (s Space) workPath(work string) (string, error) {
	if err := domain.ValidWorkName(work); err != nil {
		return "", err
	}
	root, err := s.workRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, work), nil
}

// MakeWork crea la carpeta de trabajo vacía; con replace quita antes la
// anterior (solo si es una carpeta de verdad).
func (s Space) MakeWork(work string, replace bool) (string, error) {
	p, err := s.workPath(work)
	if err != nil {
		return "", err
	}
	if replace {
		if err := s.RemoveWork(work); err != nil {
			return "", err
		}
	}
	if err := os.Mkdir(p, 0o700); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return "", fmt.Errorf("%w: ya hay una carpeta de trabajo %s", app.ErrHubLocked, p)
		}
		return "", err
	}
	return p, nil
}

// WorkExists dice si ya hay carpeta de trabajo con ese nombre.
func (s Space) WorkExists(work string) bool {
	p, err := s.workPath(work)
	if err != nil {
		return false
	}
	_, err = os.Lstat(p)
	return err == nil
}

// RemoveWork borra la carpeta de trabajo (un enlace se borra como enlace).
func (s Space) RemoveWork(work string) error {
	p, err := s.workPath(work)
	if err != nil {
		return err
	}
	fi, err := os.Lstat(p)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return err
	case !fi.IsDir():
		return os.Remove(p)
	}
	return os.RemoveAll(p)
}

// Load lee el estado del traspaso id.
func (s Space) Load(hubDir, id string) (*domain.HandoffHere, error) {
	p, err := s.file(hubDir, id, ".json")
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: el traspaso %s", app.ErrHubMissing, id)
	}
	if err != nil {
		return nil, err
	}
	var h domain.HandoffHere
	if err := decodeStrict(data, &h); err != nil || h.Spec.ID != id || h.Spec.Validate() != nil {
		return nil, fmt.Errorf("%w: el estado del traspaso %s está dañado", app.ErrIntegrity, id)
	}
	return &h, nil
}

// Save guarda el estado (0600).
func (s Space) Save(hubDir string, h domain.HandoffHere) error {
	p, err := s.file(hubDir, h.Spec.ID, ".json")
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return err
	}
	return secretwrite.Writer{}.Replace(p, append(data, '\n'))
}

// Remove borra el estado y la llave del traspaso.
func (s Space) Remove(hubDir, id string) error {
	if err := s.DropToken(hubDir, id); err != nil {
		return err
	}
	return s.drop(hubDir, id, ".json")
}

// PutToken guarda la llave que llegó en src (0600, aparte del estado),
// borra src y pone a cero lo leído.
func (s Space) PutToken(hubDir, id, src string) error {
	p, err := s.file(hubDir, id, ".token")
	if err != nil {
		return err
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	defer clear(data)
	_ = os.Remove(src)
	if len(strings.TrimSpace(string(data))) == 0 {
		return errors.New("la llave llegó vacía")
	}
	return secretwrite.Writer{}.Replace(p, data)
}

// Token lee la llave ("" si no hay).
func (s Space) Token(hubDir, id string) (string, error) {
	p, err := s.file(hubDir, id, ".token")
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	defer clear(data)
	return strings.TrimSpace(string(data)), err
}

// DropToken borra la llave (no falla si no había).
func (s Space) DropToken(hubDir, id string) error { return s.drop(hubDir, id, ".token") }

func (s Space) drop(hubDir, id, ext string) error {
	p, err := s.file(hubDir, id, ext)
	if err != nil {
		return err
	}
	err = os.Remove(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func (s Space) file(hubDir, id, ext string) (string, error) {
	if err := domain.ValidHandoffID(id); err != nil {
		return "", err
	}
	dir, err := s.states(hubDir)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, id+ext), nil
}

// Self es este copysse (sin enlaces).
func (Space) Self() (string, error) {
	p, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(p)
}
