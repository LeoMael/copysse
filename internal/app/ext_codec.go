package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// Nombres dentro de un paquete de extensiones. Los archivos de cada
// extensión van con nombre numérico (files/<n>/<m>), así que un nombre
// hostil o no portable de la extensión nunca llega a ser una ruta del
// paquete: las rutas reales viven solo en el índice.
const (
	extIndexName   = "extensions.json"
	extSecretsName = "secrets.age"
	extBlobDir     = "files"
	// maxExtIndex limita el índice leído de un paquete.
	maxExtIndex = 32 << 20
)

// encodeExtensions serializa las cargas: el índice y un archivo en línea por
// cada archivo de extensión. names son las variables con secreto de cada
// clave de carga (se anotan aunque el paquete no lleve sus valores). Los
// valores secretos NO entran aquí: van aparte, cifrados (sealSecrets).
func encodeExtensions(ps []domain.ExtPayload, names map[int][]string) ([]ExportEntry, error) {
	idx := diskExtIndex{Format: extIndexFormat}
	var blobs []ExportEntry
	for i, p := range ps {
		d := extToDisk(p.Ext)
		d.MCP, d.Plugin, d.SecretNames = mcpToDisk(p.MCP), pluginToDisk(p.Plugin), names[i]
		for j, f := range p.Files {
			blob := fmt.Sprintf("%s/%d/%d", extBlobDir, i, j)
			d.Files = append(d.Files, diskExtFile{Path: f.Path, Mode: f.Mode, Blob: blob})
			blobs = append(blobs, ExportEntry{Dst: blob, Data: append([]byte{}, f.Data...)})
		}
		idx.Extensions = append(idx.Extensions, d)
	}
	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("serializar el índice de extensiones: %w", err)
	}
	return append([]ExportEntry{{Dst: extIndexName, Data: data}}, blobs...), nil
}

// secretNamesByIndex son los nombres de las variables con secreto de cada
// carga (por su posición), antes de quitarlas.
func secretNamesByIndex(ps []domain.ExtPayload) map[int][]string {
	out := map[int][]string{}
	for i, p := range ps {
		for _, s := range p.Secrets {
			out[i] = append(out[i], s.Name)
		}
		sort.Strings(out[i])
	}
	return out
}

// decodedBundle es lo leído de un paquete de extensiones.
type decodedBundle struct {
	Payloads []domain.ExtPayload
	// Names son las variables con secreto de cada carga (por su posición),
	// con o sin valores en el paquete.
	Names map[int][]string
}

// decodeExtensions lee y valida el índice de un paquete ya extraído y
// verificado, y el contenido de cada extensión. Nada del índice se confía:
// tipos, rutas y tamaños se comprueban otra vez.
func decodeExtensions(v BundleView) (*decodedBundle, error) {
	listed := map[string]bool{}
	for _, f := range v.Manifest().Files {
		listed[f.Path] = true
	}
	if !listed[extIndexName] {
		return nil, fmt.Errorf("el paquete de extensiones no trae %s", extIndexName)
	}
	data, err := readLimited(v, extIndexName, maxExtIndex)
	if err != nil {
		return nil, err
	}
	var idx diskExtIndex
	if err := json.Unmarshal(data, &idx); err != nil {
		return nil, fmt.Errorf("el índice de extensiones está dañado: %w", err)
	}
	if idx.Format != extIndexFormat {
		return nil, fmt.Errorf("formato de extensiones %d no soportado (esta versión entiende %d)", idx.Format, extIndexFormat)
	}
	out := &decodedBundle{Names: map[int][]string{}}
	for i, d := range idx.Extensions {
		p, err := payloadFromDisk(v, listed, d)
		if err != nil {
			return nil, fmt.Errorf("extensión %d del paquete (%q): %w", i+1, d.Name, err)
		}
		out.Payloads = append(out.Payloads, p)
		out.Names[i] = d.SecretNames
	}
	return out, nil
}

// payloadFromDisk valida una extensión del índice y lee sus archivos.
func payloadFromDisk(v BundleView, listed map[string]bool, d diskExt) (domain.ExtPayload, error) {
	e := extFromDisk(d)
	if err := checkExtRow(e); err != nil {
		return domain.ExtPayload{}, err
	}
	p := domain.ExtPayload{Ext: e, MCP: mcpFromDisk(d.MCP), Plugin: pluginFromDisk(d.Plugin)}
	if err := checkShape(p, len(d.Files)); err != nil {
		return domain.ExtPayload{}, err
	}
	files, err := readExtFiles(v, listed, d.Files)
	if err != nil {
		return domain.ExtPayload{}, err
	}
	p.Files = files
	if len(files) > 0 {
		p.Ext.Hash, p.Ext.Size = extkit.HashTree(files), extkit.TreeSize(files)
	}
	// El índice no es de fiar: lo que ejecuta código se deduce del contenido,
	// no de lo que el paquete diga (para que se pida la confirmación).
	p.Ext.RunsCode = p.Ext.RunsCode || runsCodeByContent(p)
	return p, nil
}

// runsCodeByContent dice si el contenido de p ejecuta código: scripts en una
// skill o un MCP que lanza un comando.
func runsCodeByContent(p domain.ExtPayload) bool {
	switch p.Ext.Kind {
	case domain.ExtSkill:
		return extkit.RunsCode(p.Files)
	case domain.ExtMCP:
		return p.MCP != nil && p.MCP.Transport == domain.MCPStdio
	}
	return false
}

// checkExtRow comprueba los valores de la fila del índice.
func checkExtRow(e domain.Extension) error {
	switch {
	case !e.Kind.Valid():
		return fmt.Errorf("tipo desconocido %q", e.Kind)
	case !e.Origin.Valid() || !e.Scope.Valid() || !e.Transfer.Valid():
		return errors.New("origen, alcance o modo de copia desconocido")
	case e.Name == "" || strings.ContainsAny(e.Name, "\x00\r\n"):
		return errors.New("nombre vacío o con caracteres de control")
	case e.Scope == domain.ScopeProject && e.Project == "":
		return errors.New("extensión de proyecto sin carpeta de proyecto")
	}
	return nil
}

// checkShape exige que la carga tenga la forma de su tipo.
func checkShape(p domain.ExtPayload, files int) error {
	switch p.Ext.Kind {
	case domain.ExtMCP:
		if p.MCP == nil || !p.MCP.Transport.Valid() || files > 0 {
			return errors.New("un MCP lleva solo su configuración, con transporte stdio o http")
		}
	case domain.ExtPlugin:
		if p.Plugin == nil || files > 0 {
			return errors.New("un plugin viaja por referencia, sin archivos")
		}
	default:
		if files == 0 {
			return errors.New("la extensión no trae archivos")
		}
	}
	return nil
}

// readExtFiles lee los archivos de una extensión con los límites de
// extkit y rutas relativas seguras.
func readExtFiles(v BundleView, listed map[string]bool, fs []diskExtFile) ([]domain.PayloadFile, error) {
	if len(fs) > extkit.DefaultMaxFiles {
		return nil, fmt.Errorf("demasiados archivos (%d, el máximo es %d)", len(fs), extkit.DefaultMaxFiles)
	}
	out := make([]domain.PayloadFile, 0, len(fs))
	seen := map[string]bool{}
	var total int64
	for _, f := range fs {
		if err := extkit.ValidRelPath(f.Path); err != nil {
			return nil, err
		}
		if seen[f.Path] || extkit.IsEphemeral(f.Path) || !listed[f.Blob] || !strings.HasPrefix(f.Blob, extBlobDir+"/") {
			return nil, fmt.Errorf("archivo no válido o repetido: %q", f.Path)
		}
		seen[f.Path] = true
		data, err := readLimited(v, f.Blob, extkit.DefaultMaxFileBytes)
		if err != nil {
			return nil, err
		}
		if total += int64(len(data)); total > extkit.DefaultMaxTreeBytes {
			return nil, errors.New("la extensión ocupa demasiado")
		}
		out = append(out, domain.PayloadFile{Path: f.Path, Mode: f.Mode & 0o777, Data: data})
	}
	return out, nil
}

// readLimited lee un archivo del paquete y falla si pasa de max bytes.
func readLimited(v BundleView, name string, max int64) ([]byte, error) {
	rc, err := v.Open(name)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, max+1))
	if err != nil {
		return nil, fmt.Errorf("leer %s del paquete: %w", name, err)
	}
	if int64(len(data)) > max {
		return nil, fmt.Errorf("%s del paquete pasa de %d bytes", name, max)
	}
	if data == nil {
		data = []byte{}
	}
	return data, nil
}
