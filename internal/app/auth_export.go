package app

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"copysse/internal/domain"
)

// AuthFileExt es la extensión de los archivos de secretos cifrados.
const AuthFileExt = ".copysse-auth"

// AuthExportResult es el resultado de Export y Send.
type AuthExportResult struct {
	Preview *AuthPreview
	Path    string // archivo escrito (Export)
}

// DefaultAuthFileName es <herramienta>-<cuenta>-<modo>-<fecha>.copysse-auth,
// el nombre que usa Export cuando no se indica la salida.
func DefaultAuthFileName(acc domain.Account, mode domain.AuthMode, now time.Time) string {
	return fmt.Sprintf("%s-%s-%s-%s%s", acc.Tool, acc.Name, mode, now.Format("20060102-1504"), AuthFileExt)
}

// Export arma la carga del secreto, la muestra a c, confirma con c y la
// guarda cifrada en dst.
func (a *Auth) Export(ctx context.Context, tg Target, mode domain.AuthMode, dst string, c Confirmer) (*AuthExportResult, error) {
	acc, p, ws, err := a.payload(ctx, tg, mode)
	if err != nil {
		return nil, err
	}
	if dst == "" {
		dst = DefaultAuthFileName(acc, mode, clockNow(a.d.Clock))
	}
	pv := &AuthPreview{Action: AuthExportFile, Account: acc, Payload: payloadInfo(p), Dest: dst, Warnings: ws}
	ask := domain.Confirmation{ID: domain.ConfirmCreate, Text: "¿Continuar?", Danger: mode == domain.AuthCreds}
	if err := reviewAndConfirm(ctx, c, pv, ask); err != nil {
		return nil, err
	}
	if err := a.d.Vault.Seal(ctx, dst, p); err != nil {
		return nil, fmt.Errorf("guardar el secreto cifrado en %s: %w", dst, err)
	}
	return &AuthExportResult{Preview: pv, Path: dst}, nil
}

// Send arma la carga, la muestra a c, confirma con c y la envía por
// Transport a la cuenta r.Account del equipo r.Host.
func (a *Auth) Send(ctx context.Context, tg Target, mode domain.AuthMode, r Remote, c Confirmer) (*AuthExportResult, error) {
	if err := checkRemote(&r); err != nil {
		return nil, err
	}
	acc, p, ws, err := a.payload(ctx, tg, mode)
	if err != nil {
		return nil, err
	}
	if r.Account == "" {
		r.Account = acc.Name
	}
	if err := domain.ValidAccountName(r.Account); err != nil {
		return nil, fmt.Errorf("cuenta remota: %w", err)
	}
	pv := &AuthPreview{Action: AuthSend, Account: acc, Payload: payloadInfo(p), Remote: &r,
		Command: a.d.Transport.Describe(r), Warnings: ws}
	ask := domain.Confirmation{ID: domain.ConfirmSendSecret, Text: "¿Enviar?", Danger: mode == domain.AuthCreds}
	if err := reviewAndConfirm(ctx, c, pv, ask); err != nil {
		return nil, err
	}
	if err := a.d.Transport.Send(ctx, r, p); err != nil {
		return nil, fmt.Errorf("enviar a %s: %w", r.Host, err)
	}
	return &AuthExportResult{Preview: pv}, nil
}

// payload pide al adaptador la carga (y sus avisos), completa la cabecera y
// la valida.
func (a *Auth) payload(ctx context.Context, tg Target, mode domain.AuthMode) (domain.Account, domain.SecretPayload, []domain.Warning, error) {
	var none domain.SecretPayload
	if mode != domain.AuthToken && mode != domain.AuthCreds {
		return domain.Account{}, none, nil, fmt.Errorf("modo %q no válido: usa token o creds", mode)
	}
	_, prov, err := port[AuthProvider](a.d.Tools, tg.Tool, "exportar el inicio de sesión")
	if err != nil {
		return domain.Account{}, none, nil, err
	}
	acc, err := a.resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return domain.Account{}, none, nil, err
	}
	p, ws, err := prov.Export(ctx, acc, mode)
	if err != nil {
		return domain.Account{}, none, nil, fmt.Errorf("leer el secreto de %s: %w", acc.Name, err)
	}
	a.fillHeader(&p, acc, mode)
	if err := p.Validate(); err != nil {
		return domain.Account{}, none, nil, fmt.Errorf("carga de %s: %w", acc.Name, err)
	}
	return acc, p, ws, nil
}

func (a *Auth) fillHeader(p *domain.SecretPayload, acc domain.Account, mode domain.AuthMode) {
	if p.Format == 0 {
		p.Format = domain.SecretFormat
	}
	if p.Tool == "" {
		p.Tool = acc.Tool
	}
	if p.Mode == "" {
		p.Mode = mode
	}
	if p.Account == "" {
		p.Account = acc.Name
	}
	if p.CreatedAt.IsZero() {
		p.CreatedAt = clockNow(a.d.Clock).UTC().Truncate(time.Second)
	}
	if p.SourceHost == "" && a.d.Hostname != nil {
		p.SourceHost = a.d.Hostname()
	}
}

var safeHost = regexp.MustCompile(`^[A-Za-z0-9_.@:%\[\]-]+$`)

// checkRemote valida el destino: el host no puede parecer una opción de ssh.
func checkRemote(r *Remote) error {
	if r.Host == "" || r.Host[0] == '-' || !safeHost.MatchString(r.Host) {
		return fmt.Errorf("nombre de equipo no válido: %q", r.Host)
	}
	if r.Bin == "" {
		return errors.New("la ruta de copysse en el equipo remoto no puede estar vacía")
	}
	return nil
}
