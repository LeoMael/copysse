package shell

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// RCPlan es lo que haría ApplyRC en el archivo de arranque, sin escribir.
type RCPlan struct {
	RC      string // archivo indicado
	Target  string // archivo que se escribe (destino si RC es un enlace)
	Line    string // línea de copysse
	Shell   string // zsh, bash o pwsh
	Present bool   // ya había una línea de copysse (se reemplaza)
	Current bool   // ya está la línea actual: no hay nada que hacer
	Exists  bool   // Target existe (se respalda antes de escribir)
	Content []byte // contenido nuevo de Target

	old []byte
}

// RCResult resume lo que hizo ApplyRC.
type RCResult struct {
	Backup  string // copia del archivo anterior; "" si no existía
	Changed bool
}

// PlanRC prepara la instalación de la línea de copysse en rc. Es idempotente:
// si ya está la actual, Current es true; si hay otra de copysse (otra ruta),
// se reemplaza; si no, se añade al final.
func PlanRC(rc string) (*RCPlan, error) {
	line, err := SourceLine(rc)
	if err != nil {
		return nil, err
	}
	present, current, err := RCStatus(rc)
	if err != nil {
		return nil, fmt.Errorf("leer %s: %w", rc, err)
	}
	p := &RCPlan{RC: rc, Target: rc, Line: line, Shell: ShellForRC(rc), Present: present, Current: current}
	if current {
		return p, nil
	}
	// Si rc es un enlace (gestores de dotfiles), se escribe en el destino.
	if t, err := filepath.EvalSymlinks(rc); err == nil {
		p.Target = t
	}
	if p.old, p.Exists, err = readIfExists(p.Target); err != nil {
		return nil, err
	}
	p.Content = editRC(p.old, line, p.Shell, present)
	return p, nil
}

func readIfExists(p string) ([]byte, bool, error) {
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("leer %s: %w", p, err)
	}
	return b, true, nil
}

// ApplyRC escribe el plan: respalda el archivo existente (O_EXCL, en una
// carpeta de respaldo nueva, con sus permisos) y lo reemplaza de forma
// atómica conservando sus permisos; si no existía, lo crea 0644 junto con su
// carpeta. Falla sin tocar nada si el archivo cambió desde PlanRC.
func ApplyRC(p *RCPlan) (*RCResult, error) {
	if p.Current {
		return &RCResult{}, nil
	}
	now, exists, err := readIfExists(p.Target)
	if err != nil {
		return nil, err
	}
	if exists != p.Exists || !bytes.Equal(now, p.old) {
		return nil, fmt.Errorf("%s cambió mientras se preparaba la instalación; vuelve a intentarlo", p.Target)
	}
	res := &RCResult{}
	mode, err := prepareTarget(p, res)
	if err != nil {
		return nil, err
	}
	if err := writeKeepDir(p.Target, p.Content, mode); err != nil {
		return nil, fmt.Errorf("escribir %s: %w", p.Target, err)
	}
	res.Changed = true
	return res, nil
}

// editRC devuelve el contenido nuevo del archivo de arranque: reemplaza la
// línea de copysse si está (present) o la añade al final. Conserva la marca
// BOM y los finales de línea CRLF (perfiles de PowerShell escritos en
// Windows).
func editRC(old []byte, line, sh string, present bool) []byte {
	bom := bytes.HasPrefix(old, []byte(utf8BOM))
	body := bytes.TrimPrefix(old, []byte(utf8BOM))
	// Windows PowerShell 5.1 lee un perfil sin BOM como ANSI: si la línea
	// lleva caracteres no ASCII (C:\Users\José) y el perfil es ASCII puro,
	// se le añade la BOM (un archivo ASCII ya es UTF-8 válido).
	if sh == PowerShell && !bom && isASCII(body) && !isASCII([]byte(line)) {
		bom = true
	}
	var b bytes.Buffer
	if bom {
		b.WriteString(utf8BOM)
	}
	if present {
		b.WriteString(replaceMarker(string(body), line))
		return b.Bytes()
	}
	nl := "\n"
	if bytes.Contains(body, []byte("\r\n")) {
		nl = "\r\n"
	}
	b.Write(body)
	if len(body) > 0 && !bytes.HasSuffix(body, []byte("\n")) {
		b.WriteString(nl)
	}
	b.WriteString(line + nl)
	return b.Bytes()
}

// replaceMarker sustituye cada línea con la marca de copysse por line,
// conservando su "\r" final.
func replaceMarker(body, line string) string {
	lines := strings.Split(body, "\n")
	for i, l := range lines {
		if strings.Contains(l, Marker) {
			lines[i] = line
			if strings.HasSuffix(l, "\r") {
				lines[i] += "\r"
			}
		}
	}
	return strings.Join(lines, "\n")
}

func isASCII(b []byte) bool {
	for _, c := range b {
		if c >= utf8.RuneSelf {
			return false
		}
	}
	return true
}
