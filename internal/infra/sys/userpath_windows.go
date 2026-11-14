//go:build windows

package sys

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"copysse/internal/app"
)

// Claves del PATH persistente: el del usuario (el único que se cambia) y
// el del sistema (solo se lee).
const (
	userEnvKey   = `Environment`
	systemEnvKey = `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`
	pathValue    = "Path"
)

// UserPath es el PATH persistente del usuario (HKCU\Environment\Path,
// app.UserPath). Nunca usa setx (recorta a 1024 caracteres y expande las
// variables): lee y escribe el valor tal cual, conserva su tipo
// (REG_EXPAND_SZ si no existía), compara sin distinguir mayúsculas ni la
// barra final, respalda el valor anterior y avisa a Windows del cambio
// (WM_SETTINGCHANGE) para que las terminales nuevas lo vean.
type UserPath struct{}

var _ app.UserPath = UserPath{}

// pathState es el valor leído al planificar (State de app.PathPlan).
type pathState struct {
	old     string
	valtype uint32
	exists  bool
}

// Contains dice si dir está en el PATH persistente del usuario o del
// sistema (con las variables expandidas solo para comparar).
func (UserPath) Contains(dir string) (bool, error) {
	user, _, _, err := readPath(registry.CURRENT_USER, userEnvKey)
	if err != nil {
		return false, err
	}
	if pathListContains(user, dir, ";", true, expandEnv) {
		return true, nil
	}
	sys, _, _, err := readPath(registry.LOCAL_MACHINE, systemEnvKey)
	if err != nil {
		return false, nil // sin permiso para leer el del sistema: solo cuenta el del usuario
	}
	return pathListContains(sys, dir, ";", true, expandEnv), nil
}

// CanAdd es true: en Windows copysse sabe añadirlo al PATH del usuario.
func (UserPath) CanAdd() bool { return true }

// Hint explica cómo hacerlo a mano.
func (UserPath) Hint(dir string) string {
	return "añade " + dir + " a la variable Path de tu usuario (Configuración → Variables de entorno) y abre una terminal nueva"
}

// PlanAdd lee el PATH del usuario y calcula el nuevo (dir al final).
func (UserPath) PlanAdd(ctx context.Context, dir string) (*app.PathPlan, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !filepath.IsAbs(dir) {
		return nil, fmt.Errorf("ruta no absoluta: %s", dir)
	}
	old, vt, exists, err := readPath(registry.CURRENT_USER, userEnvKey)
	if err != nil {
		return nil, err
	}
	next, changed := appendPathEntry(old, dir, ";", true, expandEnv)
	if !exists {
		vt = registry.EXPAND_SZ
	}
	return &app.PathPlan{Dir: dir, Old: old, New: next, Changed: changed,
		State: &pathState{old: old, valtype: vt, exists: exists}}, nil
}

// ApplyAdd respalda el valor anterior, escribe el nuevo (si no cambió desde
// PlanAdd) y avisa a Windows.
func (UserPath) ApplyAdd(ctx context.Context, p *app.PathPlan) (*app.PathResult, error) {
	st, ok := p.State.(*pathState)
	if !ok || st == nil {
		return nil, errors.New("plan del PATH no válido")
	}
	if !p.Changed {
		return &app.PathResult{}, nil
	}
	now, _, exists, err := readPath(registry.CURRENT_USER, userEnvKey)
	if err != nil {
		return nil, err
	}
	if now != st.old || exists != st.exists {
		return nil, errors.New("el PATH del usuario cambió mientras se preparaba el cambio; vuelve a intentarlo")
	}
	res := &app.PathResult{}
	if res.Backup, err = backupPath(st); err != nil {
		return nil, fmt.Errorf("no se pudo respaldar el PATH anterior (no lo cambio): %w", err)
	}
	if err := writePath(p.New, st.valtype); err != nil {
		return res, err
	}
	res.Changed = true
	broadcastEnvChange()
	return res, ctx.Err()
}

// readPath lee el valor Path de la clave (sin expandir). Un valor que no
// existe es una cadena vacía.
func readPath(root registry.Key, path string) (string, uint32, bool, error) {
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return "", registry.EXPAND_SZ, false, nil
	}
	if err != nil {
		return "", 0, false, fmt.Errorf("leer el PATH: %w", err)
	}
	defer k.Close()
	v, vt, err := k.GetStringValue(pathValue)
	if errors.Is(err, registry.ErrNotExist) {
		return "", registry.EXPAND_SZ, false, nil
	}
	if err != nil {
		return "", 0, false, fmt.Errorf("leer el PATH: %w", err)
	}
	return v, vt, true, nil
}

func writePath(v string, vt uint32) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, userEnvKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("abrir el PATH del usuario: %w", err)
	}
	defer k.Close()
	if vt == registry.SZ {
		err = k.SetStringValue(pathValue, v)
	} else {
		err = k.SetExpandStringValue(pathValue, v)
	}
	if err != nil {
		return fmt.Errorf("escribir el PATH del usuario: %w", err)
	}
	return nil
}

// backupPath guarda el valor anterior (y su tipo) en una carpeta de
// respaldo nueva; devuelve la ruta del archivo.
func backupPath(st *pathState) (string, error) {
	dir, err := NewBackupDir()
	if err != nil {
		return "", err
	}
	kind := "REG_EXPAND_SZ"
	if st.valtype == registry.SZ {
		kind = "REG_SZ"
	}
	body := fmt.Sprintf("HKCU\\Environment\\Path (%s, existía: %t)\r\n%s\r\n", kind, st.exists, st.old)
	p := filepath.Join(dir, "user-path.txt")
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", err
	}
	if _, err := f.WriteString(body); err != nil {
		f.Close()
		return "", err
	}
	return p, f.Close()
}

// expandEnv expande %VARIABLES% solo para comparar (nunca se escribe así).
func expandEnv(s string) string {
	if v, err := registry.ExpandString(s); err == nil {
		return v
	}
	return s
}

var procSendMessageTimeoutW = windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageTimeoutW")

// broadcastEnvChange avisa a las ventanas (el Explorador) de que cambió el
// entorno, para que los procesos nuevos hereden el PATH nuevo. Best effort.
func broadcastEnvChange() {
	const (
		hwndBroadcast    = 0xffff
		wmSettingChange  = 0x001A
		smtoAbortIfHung  = 0x0002
		broadcastTimeout = 5000
	)
	env, err := windows.UTF16PtrFromString("Environment")
	if err != nil || procSendMessageTimeoutW.Find() != nil {
		return
	}
	var result uintptr
	_, _, _ = procSendMessageTimeoutW.Call(hwndBroadcast, wmSettingChange, 0, uintptr(unsafe.Pointer(env)),
		smtoAbortIfHung, broadcastTimeout, uintptr(unsafe.Pointer(&result)))
}
