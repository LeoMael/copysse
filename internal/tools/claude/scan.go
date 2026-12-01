package claude

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// session es una sesión leída de su .jsonl, con lo que el adaptador necesita
// además de domain.Session.
type session struct {
	ID, ProjectDir string // ProjectDir es el nombre codificado de la carpeta
	Path           string // ruta absoluta del .jsonl
	SidecarDir     string // carpeta hermana; "" si no existe

	Title, FirstPrompt, LastPrompt string
	LaunchCwd                      string   // el cwd cuya codificación coincide con ProjectDir
	Cwds, Versions                 []string // sin repetir, en orden de aparición
	Slugs                          []string // los nombres de sus planes (plans/<slug>.md), sin repetir
	AccountUUID                    string

	Size     int64     // .jsonl + carpeta hermana
	ModTime  time.Time // mtime del .jsonl
	Running  bool
	BadLines int

	seenCwd, seenVer, seenSlug map[string]bool
}

// rawLine tiene solo los campos que interesan; encoding/json salta el resto.
type rawLine struct {
	Type        string `json:"type"`
	Cwd         string `json:"cwd"`
	Version     string `json:"version"`
	IsMeta      bool   `json:"isMeta"`
	IsSidechain bool   `json:"isSidechain"`
	AiTitle     string `json:"aiTitle"`
	LastPrompt  string `json:"lastPrompt"`
	AccountUUID string `json:"accountUuid"`
	Slug        string `json:"slug"`
}

// scanSession lee un .jsonl completo y devuelve sus metadatos. No marca
// Running (ver runningSessionIDs).
func scanSession(path string) (*session, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(abs)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	s := &session{
		ID:         strings.TrimSuffix(filepath.Base(abs), ".jsonl"),
		ProjectDir: filepath.Base(filepath.Dir(abs)),
		Path:       abs,
		Size:       st.Size(),
		ModTime:    st.ModTime(),
		seenCwd:    map[string]bool{},
		seenVer:    map[string]bool{},
		seenSlug:   map[string]bool{},
	}
	s.addSidecar()
	if err := eachLine(f, s.scanLine); err != nil {
		return nil, err
	}
	s.seenCwd, s.seenVer, s.seenSlug = nil, nil, nil
	s.LaunchCwd = launchCwd(s.Cwds, s.ProjectDir)
	return s, nil
}

// addSidecar suma la carpeta hermana <id>/ (subagentes, resultados…).
func (s *session) addSidecar() {
	side := strings.TrimSuffix(s.Path, ".jsonl")
	if isDir(side) {
		s.SidecarDir = side
		s.Size += dirSize(side)
	}
}

// eachLine pasa a fn cada línea no vacía de r, sin límite de longitud. fn no
// puede guardar la línea: la memoria se reutiliza.
func eachLine(r io.Reader, fn func([]byte)) error {
	br := bufio.NewReaderSize(r, lineBuffer)
	var long []byte // una línea que no cabe en br
	for {
		b, rerr := br.ReadSlice('\n')
		if errors.Is(rerr, bufio.ErrBufferFull) {
			long = append(long, b...)
			continue
		}
		if len(long) > 0 {
			long = append(long, b...)
			b, long = long, long[:0]
		}
		if len(bytes.TrimSpace(b)) > 0 {
			fn(b)
		}
		if rerr == io.EOF {
			return nil
		}
		if rerr != nil {
			return rerr
		}
	}
}

// lineBuffer cabe casi cualquier línea sin copiarla.
const lineBuffer = 256 << 10

// launchCwd es el primer cwd cuya codificación coincide con la carpeta.
func launchCwd(cwds []string, projectDir string) string {
	for _, c := range cwds {
		if matchesProjectDir(c, projectDir) {
			return c
		}
	}
	return ""
}

// scanLine incorpora una línea; las que no se pueden leer se cuentan.
func (s *session) scanLine(b []byte) {
	var l rawLine
	if err := json.Unmarshal(b, &l); err != nil {
		s.BadLines++
		return
	}
	s.Cwds = appendNew(s.Cwds, s.seenCwd, l.Cwd)
	s.Versions = appendNew(s.Versions, s.seenVer, l.Version)
	s.Slugs = appendNew(s.Slugs, s.seenSlug, l.Slug)
	switch l.Type {
	case "ai-title":
		if l.AiTitle != "" {
			s.Title = l.AiTitle
		}
	case "last-prompt":
		if l.LastPrompt != "" {
			s.LastPrompt = cleanPrompt(l.LastPrompt)
		}
	case "session-owner":
		if l.AccountUUID != "" {
			s.AccountUUID = l.AccountUUID
		}
	case "user":
		if s.FirstPrompt == "" && !l.IsMeta && !l.IsSidechain {
			s.FirstPrompt = userPrompt(b)
		}
	}
}

// appendNew añade v a list si no está vacío ni visto.
func appendNew(list []string, seen map[string]bool, v string) []string {
	if v == "" || seen[v] {
		return list
	}
	seen[v] = true
	return append(list, v)
}
