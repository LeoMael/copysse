package bundle

import "time"

const (
	// FormatVersion es la versión del formato en disco.
	FormatVersion = 1
	// ManifestName es el nombre reservado del manifiesto dentro del paquete.
	ManifestName = "manifest.json"
	// maxFileSize limita cada archivo al extraer.
	maxFileSize = 4 << 30
	// maxManifestSize limita el manifiesto leído al extraer.
	maxManifestSize = 64 << 20
)

// Límites globales por defecto al extraer (bomba de descompresión: un
// .copysse pequeño puede descomprimirse en muchísimos datos o archivos).
const (
	DefaultMaxBytes   int64 = 8 << 30 // suma de los tamaños declarados
	DefaultMaxEntries       = 200_000 // número de entradas del tar
)

// Los tipos siguientes son el manifiesto en disco (formato 1). Los nombres
// JSON y el orden de los campos no deben cambiar: los paquetes ya creados
// tienen que seguir abriéndose y los nuevos ser iguales a los de antes.

type diskSource struct {
	OS       string `json:"os"`
	Hostname string `json:"hostname"`
	Home     string `json:"home"`
}

type diskGit struct {
	IsRepo   bool   `json:"is_repo"`
	Root     string `json:"root,omitempty"`
	TopLevel string `json:"top_level,omitempty"`
	Remote   string `json:"remote,omitempty"`
	Branch   string `json:"branch,omitempty"`
	Head     string `json:"head,omitempty"`
	Dirty    bool   `json:"dirty"`
	Unpushed int    `json:"unpushed"`
}

type diskProject struct {
	Cwd     string   `json:"cwd"`
	Root    string   `json:"root"`
	Encoded string   `json:"encoded"`
	Git     *diskGit `json:"git,omitempty"`
}

type diskSession struct {
	ID          string   `json:"id"`
	Title       string   `json:"title,omitempty"`
	FirstPrompt string   `json:"first_prompt,omitempty"`
	Size        int64    `json:"size"`
	Versions    []string `json:"versions,omitempty"`
	Cwds        []string `json:"cwds,omitempty"`
	AccountUUID string   `json:"account_uuid,omitempty"`
}

type diskFile struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
	Mode   uint32 `json:"mode"`
}

type diskManifest struct {
	Format       int           `json:"format"`
	CopysseVer   string        `json:"copysse_version"`
	CreatedAt    time.Time     `json:"created_at"`
	Source       diskSource    `json:"source"`
	Tool         string        `json:"tool"`
	ToolVersion  string        `json:"tool_version,omitempty"`
	Project      diskProject   `json:"project"`
	Sessions     []diskSession `json:"sessions"`
	WithMemory   bool          `json:"with_memory"`
	WithCheckpts bool          `json:"with_checkpoints"`
	Files        []diskFile    `json:"files"`
	// Kind es app.BundleKindExtensions en los paquetes de extensiones y
	// falta (omitempty) en los de conversaciones, que no cambian.
	Kind string `json:"kind,omitempty"`
}
