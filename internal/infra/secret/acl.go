package secret

import "os"

// icaclsArgs son los argumentos de icacls (sin shell: cada uno es un
// elemento de argv) que dejan path accesible solo para who (un SID con la
// forma "*S-1-5-..." o un nombre de usuario): quita la herencia y reemplaza
// los permisos explícitos de who por control total. En una carpeta el permiso
// se hereda a lo que se cree dentro, como 0700.
func icaclsArgs(path, who string, dir bool) []string {
	perm := ":F"
	if dir {
		perm = ":(OI)(CI)F"
	}
	return []string{path, "/inheritance:r", "/grant:r", who + perm}
}

// RestrictNewFile prepara un archivo de secretos recién creado antes de
// escribirlo: permisos 0600 o, en Windows, ACL solo para el usuario actual.
// Es el fsx.FileHook que se inyecta en los adaptadores (SecretHook).
func RestrictNewFile(f *os.File) (*os.File, error) { return restrictOpenFile(f) }

// RestrictDir deja una carpeta solo para el usuario actual (0700 o, en
// Windows, su ACL).
func RestrictDir(dir string) error { return restrictDir(dir) }
