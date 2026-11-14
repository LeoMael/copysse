//go:build windows

package secret

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"copysse/internal/infra/sys"
)

// currentUser es el usuario al que se da acceso: su SID (en la forma "*SID"
// que entiende icacls, así no dependen del idioma ni de nombres con espacios o
// de dominio) o, si no se puede obtener, DOMINIO\USUARIO del entorno.
func currentUser() (string, error) {
	if tok, err := syscall.OpenCurrentProcessToken(); err == nil {
		defer tok.Close()
		if u, err := tok.GetTokenUser(); err == nil {
			if sid, err := u.User.Sid.String(); err == nil && sid != "" {
				return "*" + sid, nil
			}
		}
	}
	user := os.Getenv("USERNAME")
	if user == "" {
		return "", errors.New("no pude saber cuál es el usuario actual (ni SID ni %USERNAME%)")
	}
	if d := os.Getenv("USERDOMAIN"); d != "" {
		return d + `\` + user, nil
	}
	return user, nil
}

// icaclsExe es la ruta completa de icacls.exe: nunca se busca en el PATH ni
// en la carpeta actual.
func icaclsExe() string {
	root := os.Getenv("SystemRoot")
	if root == "" || !filepath.IsAbs(root) {
		root = `C:\Windows`
	}
	return filepath.Join(root, "System32", "icacls.exe")
}

// restrictACL deja path accesible solo para el usuario actual.
func restrictACL(path string, dir bool) error {
	who, err := currentUser()
	if err != nil {
		return err
	}
	cmd := exec.Command(icaclsExe(), icaclsArgs(path, who, dir)...)
	sys.HideConsole(cmd) // sin ventana de consola en la app de escritorio
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("no pude restringir los permisos de %s con icacls: %v: %s", path, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// restrictOpenFile restringe la ACL del archivo recién creado (aún vacío) al
// usuario actual. Se cierra antes de llamar a icacls y se vuelve a abrir para
// escribir, para no depender de cómo comparte Windows un archivo abierto.
func restrictOpenFile(f *os.File) (*os.File, error) {
	name := f.Name()
	if err := f.Close(); err != nil {
		return nil, err
	}
	if err := restrictACL(name, false); err != nil {
		return nil, err
	}
	return os.OpenFile(name, os.O_WRONLY|os.O_TRUNC, 0)
}

// restrictDir restringe la ACL de la carpeta al usuario actual (como 0700).
func restrictDir(dir string) error {
	return restrictACL(dir, true)
}

// OnlyCurrentUser indica si la ACL de path no hereda permisos y solo da acceso
// al usuario actual (lo que dejan WriteFileAtomic, WriteNew y TokenStore). Sirve a doctor
// en Windows, donde los permisos Unix no dicen nada.
func OnlyCurrentUser(path string) (bool, error) {
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return false, err
	}
	ctl, _, err := sd.Control()
	if err != nil {
		return false, err
	}
	dacl, _, err := sd.DACL()
	if err != nil || dacl == nil || ctl&windows.SE_DACL_PROTECTED == 0 {
		return false, nil
	}
	who, err := currentUser()
	if err != nil {
		return false, err
	}
	for i := 0; i < int(dacl.AceCount); i++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(dacl, uint32(i), &ace); err != nil {
			return false, err
		}
		sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
		if "*"+sid.String() != who {
			return false, nil
		}
	}
	return dacl.AceCount > 0, nil
}
