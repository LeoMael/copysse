package secret

import (
	"copysse/internal/infra/secretwrite"
	"copysse/internal/infra/sys"
)

// writer es el secretwrite.Writer de este paquete: respaldos en una carpeta
// nueva de copysse, archivos 0600 (en Windows, ACL solo para el usuario) y
// carpetas privadas 0700. Las funciones de abajo son delegaciones finas:
// secretwrite es el único escritor de secretos.
func writer() secretwrite.Writer {
	return secretwrite.Writer{Backup: sys.NewBackupDir, Hook: restrictOpenFile, DirHook: restrictDir}
}

// WriteFileAtomic escribe data en path mediante un temporal en la misma
// carpeta y un rename. La carpeta se crea con 0700 (y se corrige si era más
// abierta) y el archivo queda con 0600. En Windows, en lugar de permisos Unix,
// la ACL de la carpeta y del archivo queda solo para el usuario actual.
func WriteFileAtomic(path string, data []byte) error {
	return writer().WritePrivate(path, data)
}

// ReplaceFile es como WriteFileAtomic pero no toca los permisos de una
// carpeta que ya existe (por ejemplo ~/.claude). Si no existe, la crea 0700.
func ReplaceFile(path string, data []byte) error {
	return writer().Replace(path, data)
}

// WriteNew crea path con data y permisos 0600 (en Windows, ACL solo para el
// usuario actual). Falla si ya existe (O_EXCL), así que nunca pisa un
// respaldo ni sigue un enlace simbólico; si algo falla, borra lo creado.
func WriteNew(path string, data []byte) error {
	return writer().WriteNew(path, data)
}

// BackupNew guarda data (0600, O_EXCL) como name dentro de una carpeta de
// respaldo nueva de copysse y devuelve su ruta. name se sanea con
// secretwrite.SafeName (sin separadores ni punto inicial).
func BackupNew(name string, data []byte) (string, error) {
	return writer().BackupData(name, data)
}
