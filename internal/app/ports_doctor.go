package app

import (
	"context"
	"io/fs"

	"copysse/internal/domain"
)

// RegistryWarner da los avisos de la carga del registro de cuentas
// (entradas omitidas o repetidas) como datos: el registro no los imprime,
// los muestra present (lo implementa infra/accountsrepo).
type RegistryWarner interface {
	Warnings(ctx context.Context) ([]string, error)
}

// ShellStatus indica si los archivos de funciones generados existen y
// coinciden con accs (lo implementa infra/shell).
type ShellStatus interface {
	UpToDate(ctx context.Context, accs []domain.Account) (bool, error)
}

// FilePerms consulta el tipo y los permisos de un archivo sin modificarlo
// (lo implementa infra/sys).
type FilePerms interface {
	// Stat sigue enlaces; si no existe, el error cumple errors.Is(err, fs.ErrNotExist).
	Stat(path string) (FileStat, error)
	// UnixPerms indica si en este sistema tienen sentido los permisos Unix.
	UnixPerms() bool
}

// FileStat es lo que Doctor necesita saber de un archivo.
type FileStat struct {
	IsDir bool
	Perm  fs.FileMode
}
