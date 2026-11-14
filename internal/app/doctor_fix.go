package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// PermFixer cambia los permisos de un archivo o carpeta (lo implementa
// infra/sys). Solo lo usa Doctor.Fix.
type PermFixer interface {
	Chmod(path string, mode fs.FileMode) error
}

// CLISource es el binario de la CLI que se puede instalar en el PATH del
// usuario (lo implementa infra/sys: el `copysse` que está junto a la app de
// escritorio). ok = false si no hay ninguno que instalar.
type CLISource interface {
	Source() (src, dst string, ok bool)
}

// Tipos (Kind) de las comprobaciones que tienen texto o arreglo propio.
const (
	KindPath = "path.copysse"
)

// FixKind es la clase de arreglo seguro.
type FixKind int

// Arreglos seguros de Doctor.
const (
	FixChmod      FixKind = iota // permisos de Path a Mode
	FixInstallCLI                // copiar Src a Path (con respaldo si existe)
	// FixInstallLaunchers crea los lanzadores de las cuentas en Path.
	FixInstallLaunchers
	// FixUserPath añade Path al PATH del usuario (Windows).
	FixUserPath
	// FixExecPolicy permite los scripts locales en PowerShell (Windows).
	FixExecPolicy
	// FixInstallRC escribe la línea de copysse en el archivo de arranque Path.
	FixInstallRC
)

// FixInstallCLIID es el ID del arreglo que instala la CLI en el PATH.
const FixInstallCLIID = "install-cli"

// ConfirmFix es la pregunta antes de aplicar un arreglo.
const ConfirmFix = "fix"

// DoctorFix es un arreglo seguro de una comprobación. ID es estable entre
// revisiones (Fix lo busca en una revisión nueva, nunca confía en él).
type DoctorFix struct {
	ID   string
	Kind FixKind
	Path string
	Mode fs.FileMode
	Src  string
	Text string // la pregunta: qué se va a hacer
	// Label es el texto del botón ("" = el de su clase).
	Label string
	// Tool y Account son la cuenta del arreglo (FixForgetToken).
	Tool    domain.ToolID
	Account string
}

// FixResult es el resultado de Doctor.Fix.
type FixResult struct {
	Fix       DoctorFix
	BackupDir string   // respaldo de lo reemplazado (FixInstallCLI, FixUserPath, FixInstallRC)
	Written   []string // archivos escritos (FixInstallLaunchers, FixInstallRC)
}

// ErrNoFix: el arreglo pedido ya no aparece en una revisión nueva.
var ErrNoFix = errors.New("ese arreglo ya no hace falta o no existe")

// on clasifica la comprobación.
func (c *DoctorCheck) on(kind string, tool domain.ToolID, account string) *DoctorCheck {
	c.Kind, c.Tool, c.Account = kind, tool, account
	return c
}

// chmod ofrece dejar path con los permisos mode (si hay PermFixer; ver finish).
func (c *DoctorCheck) chmod(path string, mode fs.FileMode) *DoctorCheck {
	c.Fix = &DoctorFix{ID: fmt.Sprintf("chmod-%03o:%s", mode, path), Kind: FixChmod, Path: path, Mode: mode,
		Text: fmt.Sprintf("¿Cambiar los permisos de %s a %03o (solo tú puedes leerlo)?", path, mode)}
	return c
}

// installCLI ofrece copiar la CLI al PATH si hay una que instalar.
func (c *DoctorCheck) installCLI(d DoctorDeps) *DoctorCheck {
	if d.CLI == nil || d.FS == nil {
		return c
	}
	src, dst, ok := d.CLI.Source()
	if !ok {
		return c
	}
	c.Fix = &DoctorFix{ID: FixInstallCLIID, Kind: FixInstallCLI, Path: dst, Src: src, Mode: 0o755,
		Text: fmt.Sprintf("¿Copiar el comando copysse a %s? Si ya hay uno, se guarda una copia de respaldo.", dst)}
	return c
}

// kindDetails explican qué significa cada tipo de comprobación cuando no
// está bien.
var kindDetails = map[string]string{
	KindPath:         "Solo hace falta si quieres usar copysse desde una terminal. La app de escritorio funciona sin él.",
	"account.perms":  "Otras personas de este equipo podrían leer o cambiar los datos de la cuenta.",
	"account.secret": "El archivo de credenciales debería poder leerlo solo tu usuario.",
	"account.token":  "El token guardado debería poder leerlo solo tu usuario.",
	KindTokenUserEnv: "En Windows, CMD, Git Bash, los IDE y `claude` a secas solo ven la llave si está en las " +
		"variables de tu usuario. Cualquier programa de tu usuario puede leerla.",
	KindTokenShape: "Lo guardado no es una llave de verdad (por ejemplo, se pegó otro texto). La herramienta " +
		"parecerá tener sesión, pero pedirá iniciarla al abrirla. Olvídala e inicia sesión de nuevo o crea otra llave.",
	"tokens.dir":   "La carpeta donde copysse guarda los tokens debería ser solo tuya.",
	"env.override": "Esa variable se impone al inicio de sesión de todas las cuentas de la herramienta.",
	KindRC: "Hace falta para que, en esa terminal, `claude` use la llave de la cuenta principal o la cuenta " +
		"activa (copysse account use). Los comandos de las cuentas extra (claude2…) no dependen de esto.",
	KindLaunchers: "Sin ellos, comandos como `claude2` solo existen en una terminal que cargue las funciones de " +
		"copysse; CMD, Git Bash y los IDE no los ven.",
	KindUserPath: "Las terminales buscan los comandos en las carpetas del PATH. Después de añadirla, abre una terminal nueva.",
	KindPolicy: "Con esta directiva, PowerShell no carga tu perfil: `claude` no recibe la llave de la cuenta " +
		"principal ni abre la cuenta activa.",
}

// finish completa las explicaciones y quita los arreglos que no se pueden
// aplicar con estas dependencias.
func finish(r *DoctorReport, d DoctorDeps) {
	for i := range r.Checks {
		c := &r.Checks[i]
		if c.Level != CheckOK && c.Detail == "" {
			c.Detail = kindDetails[c.Kind]
		}
		if c.Level == CheckOK || (c.Fix != nil && c.Fix.Kind == FixChmod && d.Perms == nil) {
			c.Fix = nil
		}
	}
}

// Fix aplica el arreglo fixID. Vuelve a revisar con req y solo acepta un
// arreglo que esa revisión ofrezca (el ID que llega del frontend nunca se
// usa como ruta), lo pregunta a c y lo aplica sin cortarse a medias.
func (d *Doctor) Fix(ctx context.Context, req DoctorRequest, fixID string, c Confirmer) (*FixResult, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	rep, err := d.RunFor(ctx, req)
	if err != nil {
		return nil, err
	}
	fix, ok := findFix(rep, fixID)
	if !ok {
		return nil, ErrNoFix
	}
	if err := confirmAll(ctx, c, domain.Confirmation{ID: ConfirmFix, Text: fix.Text}); err != nil {
		return nil, err
	}
	return d.apply(context.WithoutCancel(ctx), fix)
}

func findFix(rep *DoctorReport, id string) (DoctorFix, bool) {
	for _, ch := range rep.Checks {
		if ch.Fix != nil && ch.Fix.ID == id {
			return *ch.Fix, true
		}
	}
	return DoctorFix{}, false
}

func (d *Doctor) apply(ctx context.Context, fix DoctorFix) (*FixResult, error) {
	res := &FixResult{Fix: fix}
	switch fix.Kind {
	case FixChmod:
		if err := d.d.Perms.Chmod(fix.Path, fix.Mode); err != nil {
			return nil, fmt.Errorf("cambiar los permisos de %s: %w", fix.Path, err)
		}
		return res, nil
	case FixInstallCLI:
	case FixForgetToken, FixTokenUserEnv, FixTokenUserEnvUnset:
		if err := d.applyAccountFix(ctx, fix, res); err != nil {
			return res, fmt.Errorf("arreglar: %w", err)
		}
		return res, nil
	default:
		if err := d.applyActivation(ctx, fix, res); err != nil {
			return res, fmt.Errorf("arreglar: %w", err)
		}
		return res, nil
	}
	plan := fsplan.Plan{Ops: []fsplan.Op{fsplan.Put{Dst: fix.Path, Src: fix.Src, Perm: fix.Mode, Policy: fsplan.Replace}}}
	out, err := d.d.FS.Apply(ctx, plan, fsplan.ApplyOptions{})
	if err != nil {
		return nil, fmt.Errorf("copiar copysse a %s: %w", fix.Path, err)
	}
	if out != nil && len(out.MovedToBackup) > 0 {
		res.BackupDir = out.BackupDir
	}
	return res, nil
}
