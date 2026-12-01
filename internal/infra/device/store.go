// Package device guarda en este equipo su identidad fija: un nombre y un id
// aleatorio (<config>/device.json, 0600), creados la primera vez, y los
// nombres con los que se declaró antes.
package device

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/ids"
	"copysse/internal/infra/lockfile"
	"copysse/internal/infra/secret"
	"copysse/internal/infra/sys"
)

const (
	fileName = "device.json"
	lockName = "device.lock"
	// maxFile es lo más grande que puede ser device.json.
	maxFile = 64 << 10
)

// Store es app.DeviceStore.
type Store struct {
	Dir string // "" = <config>
	// Initial es el nombre para la primera vez (nil = InitialName); con "",
	// se usa uno hecho con el id.
	Initial func() string
	// Known son los nombres que constan como propios en el estado de este
	// equipo (nil = ninguno): entran como alias la primera vez, y al cambiar
	// de nombre vale el de antes aunque sea de fábrica.
	Known func() []string
	// Host es el nombre de red de ahora (nil = os.Hostname).
	Host func() (string, error)
}

var _ app.DeviceStore = Store{}

// file es lo que se guarda. Se lee con tolerancia (una versión posterior puede
// añadir campos), pero lo que no vale no se usa.
type file struct {
	Format int `json:"format"`
	domain.Device
}

func (s Store) dir() (string, error) {
	if s.Dir != "" {
		return s.Dir, nil
	}
	return sys.ConfigDir()
}

// Device lee la identidad o, si no hay, la crea.
func (s Store) Device(ctx context.Context) (domain.Device, error) {
	if err := ctx.Err(); err != nil {
		return domain.Device{}, err
	}
	dir, err := s.dir()
	if err != nil {
		return domain.Device{}, err
	}
	p := filepath.Join(dir, fileName)
	d, err := read(p)
	if !errors.Is(err, fs.ErrNotExist) {
		return d, err
	}
	if err := create(p, s.fresh()); err != nil {
		return domain.Device{}, fmt.Errorf("guardar la identidad de este equipo: %w", err)
	}
	return read(p)
}

// fresh es la identidad de la primera vez. Uno de fábrica («fedora»,
// «localhost») lo puede tener otro equipo: lleva detrás un trozo del id
// («fedora-1a2b»). El nombre de red de ahora, con el que se declaraban las
// versiones anteriores, entra también como alias, salvo que sea de fábrica.
// Los que constan en el estado de aquí (Known) sí.
func (s Store) fresh() domain.Device {
	d := domain.Device{ID: ids.NewUUID(), CreatedAt: time.Now().UTC().Truncate(time.Second)}
	initial := s.Initial
	if initial == nil {
		initial = InitialName
	}
	if d.Name = domain.CleanDeviceName(initial()); domain.ValidDeviceName(d.Name) != nil {
		d.Name = "equipo-" + d.ID[:4]
	}
	if domain.GenericDeviceName(d.Name) {
		d.Name = d.FromFactory(d.Name)
	}
	old := s.known()
	host := s.Host
	if host == nil {
		host = os.Hostname
	}
	if h, err := host(); err == nil && !domain.GenericDeviceName(h) {
		old = append(old, h)
	}
	return d.WithAliases(old...)
}

func (s Store) known() []string {
	if s.Known == nil {
		return nil
	}
	return s.Known()
}

// read lee y valida p. Uno dañado es un error: nunca se pisa.
func read(p string) (domain.Device, error) {
	fi, err := os.Lstat(p)
	if err != nil {
		return domain.Device{}, err
	}
	if !fi.Mode().IsRegular() || fi.Size() > maxFile {
		return domain.Device{}, fmt.Errorf("%s no es un archivo normal de copysse", p)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return domain.Device{}, err
	}
	var f file
	if err := json.Unmarshal(data, &f); err != nil || !ids.ValidUUID(f.ID) || domain.ValidDeviceName(f.Name) != nil {
		return domain.Device{}, fmt.Errorf("%s está dañado: bórralo para crear otra identidad", p)
	}
	return f.Device.WithAliases(), nil
}

func encode(d domain.Device) ([]byte, error) {
	data, err := json.MarshalIndent(file{Format: 1, Device: d}, "", "  ")
	return append(data, '\n'), err
}

// create pone p entero y de una vez (un enlace duro a un temporal), y solo si
// no existe: si otro proceso lo creó a la vez, vale el suyo.
func create(p string, d domain.Device) error {
	data, err := encode(d)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	tmp := p + ".new-" + d.ID
	if err := secret.WriteNew(tmp, data); err != nil {
		return err
	}
	defer os.Remove(tmp)
	err = os.Link(tmp, p)
	if err != nil && !errors.Is(err, fs.ErrExist) {
		err = secret.WriteNew(p, data) // sin enlaces duros (exFAT…): O_EXCL
	}
	if err != nil && !exists(p) {
		return err
	}
	return waitWhole(p)
}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

// waitWhole espera a que p esté entero (otro proceso lo pudo estar
// escribiendo sin enlaces duros).
func waitWhole(p string) error {
	var err error
	for try := 0; try < 20; try++ {
		if _, err = read(p); err == nil {
			return nil
		}
		time.Sleep(25 * time.Millisecond)
	}
	return err
}

// Rename cambia el nombre, con un candado para que dos a la vez no pierdan un
// alias.
func (s Store) Rename(ctx context.Context, name string) (domain.Device, error) {
	if err := domain.ValidDeviceName(name); err != nil {
		return domain.Device{}, err
	}
	if _, err := s.Device(ctx); err != nil {
		return domain.Device{}, err
	}
	dir, err := s.dir()
	if err != nil {
		return domain.Device{}, err
	}
	lock, err := lockfile.Acquire(ctx, filepath.Join(dir, lockName), lockfile.DefaultWait)
	if err != nil {
		return domain.Device{}, fmt.Errorf("cambiar el nombre de este equipo: %w", err)
	}
	defer lock.Release()
	p := filepath.Join(dir, fileName)
	d, err := read(p)
	if err != nil {
		return d, err
	}
	old := d.Name
	if d = d.Renamed(name); slices.Contains(s.known(), old) {
		d = d.WithAliases(old) // consta como de este equipo, aunque sea de fábrica
	}
	data, err := encode(d)
	if err != nil {
		return d, err
	}
	return d, secret.WriteFileAtomic(p, data)
}
