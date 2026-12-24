// Package jsonv1 son los tipos JSON estables de `--json` (docs/SERVIDOR.md
// §7): un solo objeto por orden con "v":1, y su codificador. Solo traduce
// resultados de internal/app a estos tipos; no decide nada. Los textos que
// vienen del servidor o de las conversaciones van saneados. Nunca lleva
// secretos: ni frases de paso, ni tokens, ni credenciales.
package jsonv1

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// Version es la versión del formato.
const Version = 1

// Envelope es el objeto que imprime cada orden con --json.
type Envelope struct {
	V        int       `json:"v"`
	OK       bool      `json:"ok"`
	Cmd      string    `json:"cmd"`
	Data     any       `json:"data,omitempty"`
	Warnings []Warning `json:"warnings,omitempty"`
	Error    *Error    `json:"error,omitempty"`
	Preview  any       `json:"preview,omitempty"`
	Confirm  []Confirm `json:"confirm,omitempty"`
	Chosen   []Chosen  `json:"chosen,omitempty"`
}

// Warning es un aviso.
type Warning struct {
	Code string `json:"code"`
	Text string `json:"text"`
}

// Error es el fallo de la orden.
type Error struct {
	Code string `json:"code"`
	Text string `json:"text"`
}

// Confirm es una confirmación pendiente (código 3).
type Confirm struct {
	ID     string `json:"id"`
	Danger bool   `json:"danger"`
	Text   string `json:"text"`
}

// Chosen es una elección que se resolvió con la opción recomendada.
type Chosen struct {
	Choice string `json:"choice"`
	Option string `json:"option"`
}

// Códigos de salida (docs/SERVIDOR.md §7).
const (
	ExitOK           = 0
	ExitError        = 1
	ExitUsage        = 2
	ExitConfirm      = 3
	ExitConflicts    = 4
	ExitConnect      = 5
	ExitEnvIncomplet = 6
	ExitBusy         = 7
	ExitIntegrity    = 8
	ExitCanceled     = 130
)

var errorCodes = []struct {
	err  error
	exit int
	code string
}{
	{app.ErrNeedsConfirmation, ExitConfirm, "needs_confirmation"},
	{app.ErrUsage, ExitUsage, "usage"},
	{app.ErrConnect, ExitConnect, "connect"},
	{app.ErrEnvIncomplete, ExitEnvIncomplet, "env_incomplete"},
	{app.ErrHubLocked, ExitBusy, "busy"},
	{app.ErrWrongPassphrase, ExitIntegrity, "wrong_passphrase"},
	{app.ErrSpaceDowngrade, ExitIntegrity, "space_downgrade"}, // envuelve a ErrIntegrity: va antes
	{app.ErrIntegrity, ExitIntegrity, "integrity"},
	{app.ErrCanceled, ExitCanceled, "canceled"},
	{context.Canceled, ExitCanceled, "canceled"},
	{app.ErrNotConnected, ExitError, "not_connected"},
	{app.ErrPairGone, ExitError, "pair_gone"},
	{app.ErrDeliveryGone, ExitError, "delivery_gone"},
	{app.ErrHubMissing, ExitError, "hub_missing"},
	{app.ErrForeignUser, ExitError, "foreign_user"},
	{app.ErrUnsafeUser, ExitError, "unsafe_user"},
	{app.ErrNoConsent, ExitError, "no_consent"},
	{app.ErrHubExists, ExitError, "exists"},
	{app.ErrConflicts, ExitConflicts, "conflicts"},
	{app.ErrChatOpen, ExitError, "chat_open"},
	{app.ErrNoSSHKey, ExitError, "no_ssh_key"},
	{app.ErrChatChanged, ExitError, "chat_changed"},
	{app.ErrChatHandedOff, ExitError, "chat_handed_off"},
	{app.ErrNotMine, ExitError, "not_mine"},
	{app.ErrChatTouched, ExitError, "chat_changed"},
	{app.ErrTrashBusy, ExitBusy, "busy"},
	{app.ErrTrashConflict, ExitError, "trash_conflict"},
	{app.ErrTrashMissing, ExitError, "trash_missing"},
	{app.ErrChatUnsupported, ExitError, "unsupported"},
	{app.ErrProcessChanged, ExitError, "process_changed"},
	{app.ErrExtNotFound, ExitError, "ext_not_found"},
	{app.ErrNoExtensions, ExitError, "no_extensions"},
	{app.ErrExtChanged, ExitError, "ext_changed"},
	{app.ErrExtNotYours, ExitError, "ext_not_yours"},
	{app.ErrNeedsPassword, ExitConnect, "needs_password"},
	{app.ErrWrongPassword, ExitConnect, "wrong_password"},
	{app.ErrHostKeyUnknown, ExitConnect, "host_key_unknown"},
	{app.ErrAskpassUnsupported, ExitError, "askpass_unsupported"},
}

// ExitCode es el código de salida de err.
func ExitCode(err error) int {
	if err == nil {
		return ExitOK
	}
	for _, e := range errorCodes {
		if errors.Is(err, e.err) {
			return e.exit
		}
	}
	return ExitError
}

// ErrorCode es el código estable de err ("error" si no es uno conocido).
func ErrorCode(err error) string {
	for _, e := range errorCodes {
		if errors.Is(err, e.err) {
			return e.code
		}
	}
	return "error"
}

// Encode escribe e (con v = 1) en una sola línea.
func Encode(w io.Writer, e Envelope) error {
	e.V = Version
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(e)
}

// Failure es el sobre de un error: con NeedsConfirmation lleva la vista
// previa y lo que falta aceptar; con CheckFailed, las comprobaciones.
func Failure(cmd string, err error) Envelope {
	e := Envelope{Cmd: cmd, Error: &Error{Code: ErrorCode(err), Text: sanLines(err.Error())}}
	var nc *app.NeedsConfirmation
	if errors.As(err, &nc) {
		if pv := PreviewOf(nc.Preview); pv != nil {
			e.Preview = pv
		}
		for _, c := range nc.Missing {
			e.Confirm = append(e.Confirm, Confirm{ID: c.ID, Danger: c.Danger, Text: san(c.Text)})
		}
	}
	var cf *app.CheckFailed
	if errors.As(err, &cf) {
		d := ServerCheck(&app.ServerCheckResult{Checks: cf.Checks})
		d.Ignored = sanAll(cf.Ignored)
		d.fill(cf.Status)
		e.Data = d
	}
	if d := hostKeyOf(err); d != nil {
		e.Data = d
	}
	var hc *app.HandoffConflicts
	if errors.As(err, &hc) {
		e.Data = HandoffBack(hc.Result)
	}
	return e
}

// Warnings traduce los avisos.
func Warnings(ws []domain.Warning) []Warning {
	out := make([]Warning, 0, len(ws))
	for _, w := range ws {
		out = append(out, Warning{Code: w.Code, Text: san(w.Text)})
	}
	return out
}

// ChosenOf traduce las elecciones resueltas solas.
func ChosenOf(cs []app.ChosenOption) []Chosen {
	var out []Chosen
	for _, c := range cs {
		out = append(out, Chosen{Choice: c.Choice, Option: c.Option})
	}
	return out
}

func san(s string) string { return text.Sanitize(s) }

// sanLines sanea un texto de varias líneas (las une con " · ").
func sanLines(s string) string { return text.Sanitize(strings.ReplaceAll(s, "\n", " · ")) }
