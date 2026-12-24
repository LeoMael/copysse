package handoff

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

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
	// touch es cada cuánto se toca una carpeta temporal en uso (0 =
	// touchEvery); solo lo cambian las pruebas.
	touch time.Duration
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

// statesIn es <almacén>/handoffs sin crear nada: "" si no existe.
func (s Space) statesIn(hubDir string) (string, error) {
	hub, err := s.HubPath(hubDir)
	if err != nil {
		return "", err
	}
	return existingDir(filepath.Join(hub, stateDir))
}

// existingDir es d si es una carpeta de verdad, "" si no existe y un error
// si es otra cosa (un enlace).
func existingDir(d string) (string, error) {
	fi, err := os.Lstat(d)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "", nil
	case err != nil:
		return "", err
	case !fi.IsDir():
		return "", fmt.Errorf("%s no es una carpeta (¿un enlace?): no la uso", d)
	}
	return d, nil
}

// workRootPath es ~/copysse-work, sin crearla.
func (s Space) workRootPath() (string, error) {
	home, err := s.home()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, domain.WorkRoot), nil
}

// workRoot es ~/copysse-work (0700, una carpeta de verdad), creada si falta.
func (s Space) workRoot() (string, error) {
	root, err := s.workRootPath()
	if err != nil {
		return "", err
	}
	return root, privateDir(root)
}

// workIn es la carpeta de trabajo work sin crear nada: "" si
// ~/copysse-work no existe (mirar o borrar no deja carpetas nuevas).
func (s Space) workIn(work string) (string, error) {
	if err := domain.ValidWorkName(work); err != nil {
		return "", err
	}
	root, err := s.workRootPath()
	if err != nil {
		return "", err
	}
	if root, err = existingDir(root); err != nil || root == "" {
		return "", err
	}
	return filepath.Join(root, work), nil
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
// anterior (solo si es una carpeta de verdad). Si la limpieza de otro
// traspaso quita ~/copysse-work justo entonces (RemoveWork), se crea otra
// vez.
func (s Space) MakeWork(work string, replace bool) (string, error) {
	if replace {
		if err := s.RemoveWork(work); err != nil {
			return "", err
		}
	}
	for try := 0; ; try++ {
		p, err := s.workPath(work)
		if err != nil {
			return "", err
		}
		err = os.Mkdir(p, 0o700)
		switch {
		case err == nil:
			return p, nil
		case errors.Is(err, fs.ErrExist):
			return "", &app.BusyError{Msg: "ya hay una carpeta de trabajo " + p}
		case !errors.Is(err, fs.ErrNotExist) || try > 0:
			return "", err
		}
	}
}

// WorkDir es dónde está (o estaría) la carpeta de trabajo, sin crear nada.
func (s Space) WorkDir(work string) (string, error) {
	if err := domain.ValidWorkName(work); err != nil {
		return "", err
	}
	root, err := s.workRootPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, work), nil
}

// EnsureWork crea la carpeta de trabajo (0700) si no está; una que ya hay se
// queda como está.
func (s Space) EnsureWork(work string) error {
	p, err := s.workPath(work)
	if err != nil {
		return err
	}
	return privateDir(p)
}

// WorkExists dice si ya hay carpeta de trabajo con ese nombre (sin crear
// nada).
func (s Space) WorkExists(work string) bool {
	p, err := s.workIn(work)
	if err != nil || p == "" {
		return false
	}
	_, err = os.Lstat(p)
	return err == nil
}

// RemoveWork borra la carpeta de trabajo (un enlace se borra como enlace),
// también lo que el agente dejara sin permiso de escritura, y después
// ~/copysse-work si quedó vacía: la creó copysse y no estaba antes.
func (s Space) RemoveWork(work string) error {
	p, err := s.workIn(work)
	if err != nil || p == "" {
		return err
	}
	if err := removeTree(p); err != nil {
		return err
	}
	rmdirEmpty(filepath.Dir(p))
	return nil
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
	if len(bytes.TrimSpace(data)) == 0 {
		return errors.New("la llave llegó vacía")
	}
	return secretwrite.Writer{}.Replace(p, data)
}

// TakeToken lee la llave y borra su archivo en el acto (nil si no hay): solo
// la usa el primer arranque del agente, y así no queda nada en el disco.
func (s Space) TakeToken(hubDir, id string) ([]byte, error) {
	p, err := s.file(hubDir, id, ".token")
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := os.Remove(p); err != nil {
		clear(data)
		return nil, err
	}
	return bytes.TrimSpace(data), nil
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
