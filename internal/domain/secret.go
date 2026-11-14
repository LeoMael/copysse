package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// SecretFormat es la versión del formato de SecretPayload.
const SecretFormat = 1

// SecretPayload es un secreto que viaja de un equipo a otro: cifrado en un
// archivo o en claro por el stdin de ssh. Data es el token o el JSON de
// credenciales; nunca se muestra (String lo oculta).
type SecretPayload struct {
	Format     int       `json:"format"`
	Tool       ToolID    `json:"tool"`
	Mode       AuthMode  `json:"mode"`
	Account    string    `json:"account"`
	CreatedAt  time.Time `json:"created_at"`
	SourceHost string    `json:"source_host"`
	Data       string    `json:"data"`
}

// Validate comprueba la forma de la carga sin mostrar nunca su contenido.
// La validación propia de cada herramienta (forma del JSON de credenciales)
// la hace su adaptador.
func (p SecretPayload) Validate() error {
	if p.Format != SecretFormat {
		return fmt.Errorf("formato de carga %d no soportado (esta versión entiende el %d)", p.Format, SecretFormat)
	}
	if !p.Tool.Valid() {
		return fmt.Errorf("la carga es para una herramienta desconocida (%q)", p.Tool)
	}
	if p.Data == "" {
		return errors.New("la carga no trae datos")
	}
	switch p.Mode {
	case AuthToken:
		if strings.TrimSpace(p.Data) != p.Data || strings.ContainsAny(p.Data, "\r\n\x00 \t") {
			return errors.New("el token de la carga tiene espacios o saltos de línea")
		}
	case AuthCreds:
	default:
		return fmt.Errorf("modo de carga desconocido: %q (se espera token o creds)", p.Mode)
	}
	return nil
}

// String describe la carga sin el secreto, para que un %v accidental no lo filtre.
func (p SecretPayload) String() string {
	return fmt.Sprintf("SecretPayload{tool=%s mode=%s account=%s host=%s data=[oculto, %d bytes]}",
		p.Tool, p.Mode, p.Account, p.SourceHost, len(p.Data))
}

// GoString evita que %#v muestre el secreto.
func (p SecretPayload) GoString() string { return p.String() }
