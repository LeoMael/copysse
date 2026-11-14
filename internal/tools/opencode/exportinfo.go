package opencode

// Lectura de la cabecera "info" de un archivo de `opencode session export`.

import (
	"bytes"
	"encoding/json"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// exportInfo es la parte de "info" que se usa (formato no documentado: si
// cambia, la sesión simplemente queda sin título ni carpeta).
type exportInfo struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Directory string `json:"directory"`
	ProjectID string `json:"projectID"`
	Time      struct {
		Created int64 `json:"created"`
		Updated int64 `json:"updated"`
	} `json:"time"`
}

// readInfo lee solo el objeto "info" del nivel superior, sin decodificar
// los mensajes si "info" va primero (como en opencode 2.2.5). Si falla
// devuelve una cabecera vacía.
func readInfo(data []byte) exportInfo {
	var in exportInfo
	dec := json.NewDecoder(bytes.NewReader(data))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return in
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return in
		}
		if key == "info" {
			_ = dec.Decode(&in)
			return in
		}
		var skip json.RawMessage
		if dec.Decode(&skip) != nil {
			return in
		}
	}
	return in
}

// sessionFromInfo convierte la cabecera en domain.Session (id manda: es el
// que se pidió a opencode).
func sessionFromInfo(in exportInfo, id string) domain.Session {
	s := domain.Session{Tool: domain.ToolOpenCode, ID: id, Title: text.Sanitize(in.Title), Cwd: in.Directory,
		ModTime: nonZeroTime(msTime(in.Time.Updated), msTime(in.Time.Created))}
	if in.ProjectID != "" {
		s.Extra = map[string]string{"project_id": text.Sanitize(in.ProjectID)}
	}
	return s
}

func nonZeroTime(a, b time.Time) time.Time {
	if a.IsZero() {
		return b
	}
	return a
}
