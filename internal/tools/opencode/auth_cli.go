package opencode

// Comandos nativos de credenciales: listar, exportar, importar, cambiar la
// activa y cerrar una.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"copysse/internal/infra/text"
)

// Integration es un proveedor con sus credenciales guardadas, según
// `opencode auth list --format json`. No incluye secretos.
type Integration struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Connections []Connection `json:"connections"`
}

// Connection es una credencial (cuenta) de un proveedor.
type Connection struct {
	Type   string `json:"type"`   // "credential"
	ID     string `json:"id"`     // "cred_…"
	Label  string `json:"label"`  // nombre visible, p. ej. "Anthropic 2"
	Method string `json:"method"` // "key", "oauth"…
}

// AuthList devuelve los proveedores y sus credenciales (sin secretos). La
// salida de opencode 2.2.5 no dice cuál es la activa.
func (c *Client) AuthList(ctx context.Context) ([]Integration, error) {
	out, err := c.output(ctx, "", c.subcmd("auth", "list", "--format", "json")...)
	if err != nil {
		return nil, err
	}
	var in []Integration
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &in); err != nil {
		return nil, fmt.Errorf("salida inesperada de `opencode auth list`: %w", err)
	}
	for i := range in {
		in[i].ID, in[i].Name = text.Sanitize(in[i].ID), text.Sanitize(in[i].Name)
		for j := range in[i].Connections {
			cn := &in[i].Connections[j]
			cn.Type, cn.ID = text.Sanitize(cn.Type), text.Sanitize(cn.ID)
			cn.Label, cn.Method = text.Sanitize(cn.Label), text.Sanitize(cn.Method)
		}
	}
	return in, nil
}

// AuthExportTo escribe en w la salida de `opencode auth export [provider]`
// (JSON CON LOS SECRETOS EN CLARO) en streaming: no pasa por argv, logs ni
// mensajes de error. provider "" = todos.
func (c *Client) AuthExportTo(ctx context.Context, provider string, w io.Writer) error {
	args := []string{"auth", "export"}
	if provider != "" {
		if err := checkArg("proveedor", provider); err != nil {
			return err
		}
		args = append(args, provider)
	}
	_, _, err := c.run(ctx, call{stdout: w, args: c.subcmd(args...)})
	return err
}

// ImportCount resume `opencode auth import`.
type ImportCount struct {
	Imported int    // credenciales nuevas
	Skipped  int    // ya existían (opencode no las pisa)
	Message  string // salida de opencode, limpia
}

var authImportRe = regexp.MustCompile(`Imported (\d+) credentials?(?:, skipped (\d+))?`)

// AuthImportFrom ejecuta `opencode auth import` leyendo las credenciales de
// r por stdin: lo descifrado no toca el disco ni argv.
func (c *Client) AuthImportFrom(ctx context.Context, r io.Reader) (*ImportCount, error) {
	out, err := c.message(ctx, r, c.subcmd("auth", "import")...)
	if err != nil {
		return nil, err
	}
	res := &ImportCount{Message: Clean(out)}
	if m := authImportRe.FindStringSubmatch(out); m != nil {
		res.Imported, _ = strconv.Atoi(m[1])
		if m[2] != "" {
			res.Skipped, _ = strconv.Atoi(m[2])
		}
	}
	return res, nil
}

// AuthSwitch hace activa la credencial credential (ID "cred_…" o etiqueta)
// del proveedor provider: `opencode auth switch PROVIDER CREDENTIAL`.
func (c *Client) AuthSwitch(ctx context.Context, provider, credential string) error {
	return c.authTarget(ctx, "switch", provider, credential)
}

// AuthLogout borra la credencial credential del proveedor provider en este
// equipo: `opencode auth logout PROVIDER CREDENTIAL`.
func (c *Client) AuthLogout(ctx context.Context, provider, credential string) error {
	return c.authTarget(ctx, "logout", provider, credential)
}

func (c *Client) authTarget(ctx context.Context, sub, provider, credential string) error {
	if err := checkArg("proveedor", provider); err != nil {
		return err
	}
	// Sin credencial opencode abriría un selector interactivo.
	if err := checkArg("credencial", credential); err != nil {
		return err
	}
	out, err := c.message(ctx, nil, c.subcmd("auth", sub, provider, credential)...)
	if err != nil {
		return err
	}
	if clackFailed(out) {
		return fmt.Errorf("opencode auth %s: %s", sub, Clean(out))
	}
	return nil
}
