package app

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/domain"
)

// AuthInstallResult es el resultado de Import, Receive e InstallToken.
type AuthInstallResult struct {
	Preview    *AuthPreview
	Result     *AuthImportResult
	ShellFiles []string           // funciones de shell regeneradas al guardar el modo
	Status     *domain.AuthStatus // estado tras instalar (nil si no se pudo comprobar)
	// Choice es la opción elegida cuando la cuenta de destino ya tenía
	// sesión (domain.OptionNew o domain.ReplaceOption(cuenta), y entonces
	// Preview.Account es esa cuenta); "" si no hubo elección.
	Choice string
	// NewAccount es la cuenta creada para la opción "new" (nil si no).
	NewAccount *AddAccountResult
	// Bare es el estado de la cuenta sin la llave de copysse, cuando el
	// comando normal no la usará (llave en la principal sin funciones de
	// shell cargadas); nil si no aplica.
	Bare *domain.AuthStatus
	// Access dice si el comando de la cuenta extra ya funciona desde
	// cualquier terminal (nil = no aplica).
	Access *CommandAccess
	// TokenBackup es la copia de la llave olvidada al instalar credenciales
	// ("" si no se olvidó ninguna).
	TokenBackup string
	// ToolName es el nombre para mostrar de la herramienta (Describe).
	ToolName string
	// UserEnvOffer: conviene ofrecer "Usar la llave en todo Windows"
	// (Auth.TokenUserEnv) y UserEnv es lo que se hizo si se aceptó.
	UserEnvOffer bool
	UserEnv      *UserEnvResult
	// Seeded son los archivos iniciales creados en la principal.
	Seeded []string
}

// Import descifra src ("-" = stdin), muestra la carga a c, confirma con c y
// la instala en la cuenta tg.Account (o, si está vacía, en la de origen si
// existe aquí).
func (a *Auth) Import(ctx context.Context, src string, tg Target, c Confirmer) (*AuthInstallResult, error) {
	return a.importFile(ctx, src, tg, false, c)
}

// ImportOrMain es Import para la app de escritorio: con tg.Account vacía y
// una cuenta de origen que no está registrada aquí, instala en la principal
// en vez de fallar. La vista previa (que se confirma) dice en qué cuenta.
func (a *Auth) ImportOrMain(ctx context.Context, src string, tg Target, c Confirmer) (*AuthInstallResult, error) {
	return a.importFile(ctx, src, tg, true, c)
}

func (a *Auth) importFile(ctx context.Context, src string, tg Target, orMain bool, c Confirmer) (*AuthInstallResult, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	p, err := a.d.Vault.Unseal(ctx, src)
	if err != nil {
		return nil, fmt.Errorf("abrir %s: %w", src, err)
	}
	return a.install(ctx, p, tg, installOpts{act: AuthImportFile, orMain: orMain, explicit: tg.Account != ""}, c)
}

// Receive es el extremo remoto de Send: lee la carga del Transport y la
// instala sin preguntar (quien la envió ya confirmó). La herramienta sale
// de la carga. Si la cuenta de destino ya tiene sesión no hay a quién
// preguntar: se toma la opción recomendada, que con tg.Account indicada
// (Send siempre la indica) es reemplazar, porque quien envió eligió esa
// cuenta.
func (a *Auth) Receive(ctx context.Context, tg Target) (*AuthInstallResult, error) {
	p, err := a.d.Transport.Receive(ctx)
	if err != nil {
		return nil, fmt.Errorf("recibir la carga: %w", err)
	}
	return a.install(ctx, p, tg, installOpts{act: AuthReceive, explicit: tg.Account != ""}, nil)
}

// installOpts son la acción que se muestra, si, sin cuenta indicada y con
// la de origen sin registrar, se instala en la principal, y si el usuario
// nombró la cuenta de destino (explicit: entonces, si ya tiene sesión, lo
// recomendado es reemplazarla).
type installOpts struct {
	act      AuthAction
	orMain   bool
	explicit bool
}

// install instala la carga; con c != nil la muestra y la confirma antes.
// Si la cuenta de destino ya tiene sesión, en vez del sí/no se elige entre
// agregarla como cuenta nueva, reemplazar o cancelar (sin c, la opción
// recomendada). Tras decidir, la fase que escribe (crear la cuenta e
// instalar) no se interrumpe aunque se cancele ctx.
func (a *Auth) install(ctx context.Context, p domain.SecretPayload, tg Target, o installOpts, c Confirmer) (*AuthInstallResult, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if tg.Tool != "" && tg.Tool != p.Tool {
		return nil, fmt.Errorf("la carga es para %s, no para %s", p.Tool, tg.Tool)
	}
	t, prov, err := port[AuthProvider](a.d.Tools, p.Tool, "importar el inicio de sesión")
	if err != nil {
		return nil, err
	}
	if err := checkPayloadToken(t, p); err != nil {
		return nil, fmt.Errorf("%w: no la instalo", err)
	}
	acc, err := a.payloadAccount(ctx, t, p, tg.Account, o.orMain)
	if err != nil {
		return nil, err
	}
	pv := &AuthPreview{Action: o.act, Account: acc, Payload: payloadInfo(p)}
	if pe, ok := As[PayloadEmailer](t); ok {
		pv.Payload.Email = pe.PayloadEmail(p)
	}
	d, err := a.decide(ctx, t, prov, pv, o.explicit, c)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("instalar el inicio de sesión: %w", err)
	}
	out, err := a.installDecided(context.WithoutCancel(ctx), prov, pv, p, d)
	if err == nil {
		a.offerUserEnv(context.WithoutCancel(ctx), out, c)
	}
	return out, err
}

// installDecided es la fase que escribe, ya sin cancelación: crea la
// cuenta nueva si se eligió y luego instala la carga.
func (a *Auth) installDecided(ctx context.Context, prov AuthProvider, pv *AuthPreview, p domain.SecretPayload, d installDecision) (*AuthInstallResult, error) {
	var created *AddAccountResult
	if d.add != nil {
		var err error
		if created, err = a.d.Creator.Add(ctx, *d.add, approved{}); err != nil {
			return &AuthInstallResult{Preview: pv, Choice: d.choice, NewAccount: created},
				fmt.Errorf("crear la cuenta nueva: %w", err)
		}
		pv.Account = created.Preview.Account
	}
	out, err := a.apply(ctx, prov, pv, p)
	if out == nil && created != nil {
		out = &AuthInstallResult{Preview: pv}
	}
	if out != nil {
		out.Choice, out.NewAccount = d.choice, created
	}
	return out, err
}

// apply instala la carga, guarda el modo y comprueba el estado. Si el
// adaptador instaló pero la herramienta rechaza el secreto, el modo se
// guarda igual (el secreto quedó instalado) y se devuelve el error. El
// email recordado de la cuenta se borra salvo que la verificación dé uno.
func (a *Auth) apply(ctx context.Context, prov AuthProvider, pv *AuthPreview, p domain.SecretPayload) (*AuthInstallResult, error) {
	acc := pv.Account
	r, ierr := prov.Import(ctx, acc, p)
	if r == nil {
		return nil, fmt.Errorf("instalar el secreto en %s: %w", acc.Name, ierr)
	}
	out := &AuthInstallResult{Preview: pv, Result: r, ToolName: toolName(a.d.Tools, acc.Tool)}
	defer a.forgetOldEmail(ctx, pv.Account, out)
	paths, err := a.d.Modes.RecordAuthMode(ctx, acc, p.Mode)
	out.ShellFiles = paths
	if err != nil {
		return out, err
	}
	acc.AuthMode = p.Mode
	if ierr != nil {
		return out, ierr
	}
	if pv.ForgetToken {
		if err := a.forgetStoredToken(ctx, out, acc); err != nil {
			r.Warnings = append(r.Warnings, domain.Warning{Code: domain.WarnGeneric, Text: err.Error()})
		}
	}
	r.Warnings = append(r.Warnings, a.tokenShadowsCreds(ctx, acc, p.Mode)...)
	acc.Email = "" // el secreto nuevo puede ser de otra cuenta: el recordado no vale
	if st, err := a.status(ctx, prov, acc); err == nil {
		out.Status = &st
	}
	a.effective(ctx, out, acc, p.Mode)
	if t, err := lookupTool(a.d.Tools, acc.Tool); err == nil && p.Mode == domain.AuthToken {
		a.seedMain(ctx, t, acc, out)
		a.markUserEnvOffer(t, acc, p.Data, out)
	}
	return out, nil
}

// forgetOldEmail borra el email recordado de acc tras instalar un secreto si
// la verificación no dio ninguno (si lo dio, status ya lo guardó).
func (a *Auth) forgetOldEmail(ctx context.Context, acc domain.Account, out *AuthInstallResult) {
	if st := out.Status; st != nil && st.Email != "" && st.EmailSource != domain.EmailFromRemembered {
		return
	}
	emailMemory{tools: a.d.Tools, rec: a.d.Emails}.forget(ctx, acc)
}

// tokenShadowsCreds avisa si se instalaron credenciales en una cuenta que
// además tiene un token guardado (su función de shell usa el token).
func (a *Auth) tokenShadowsCreds(ctx context.Context, acc domain.Account, mode domain.AuthMode) []domain.Warning {
	if mode != domain.AuthCreds || acc.IsMain() {
		return nil
	}
	has, err := a.d.Tokens.HasToken(ctx, acc.Tool, acc.Name)
	if err != nil || !has {
		return nil
	}
	return []domain.Warning{{Code: domain.WarnTokenOverride, Text: fmt.Sprintf(
		"esta cuenta tiene además un token guardado, que tiene prioridad sobre las credenciales en `%s`. "+
			"Si quieres usar las credenciales: copysse auth forget --account %s", acc.Launcher(), acc.Name)}}
}

// payloadAccount decide la cuenta de destino: la indicada o, si no, la misma
// de origen siempre que sea la principal o esté registrada aquí (con orMain,
// si no lo está, la principal).
func (a *Auth) payloadAccount(ctx context.Context, t Tool, p domain.SecretPayload, name string, orMain bool) (domain.Account, error) {
	if name != "" {
		return a.resolve(ctx, p.Tool, name)
	}
	src := p.Account
	if src == "" {
		src = domain.DefaultAccount
	}
	if domain.ValidAccountName(src) != nil {
		return domain.Account{}, fmt.Errorf("la carga viene de una cuenta con un nombre no válido (%q): indica la de destino con --account", src)
	}
	acc, err := a.resolve(ctx, p.Tool, src)
	switch {
	case err == nil:
		return acc, nil
	case orMain && src != domain.DefaultAccount && errors.Is(err, ErrUnknownAccount):
		return a.resolve(ctx, p.Tool, domain.DefaultAccount)
	case t.Layout() == nil && src != domain.DefaultAccount:
		// Sin cuentas con nombre (p. ej. opencode): solo existe la principal.
		return domain.Account{}, fmt.Errorf("la carga es de la cuenta %s, pero %s no tiene cuentas con nombre en copysse: "+
			"impórtala en la principal con --account %s", src, p.Tool, domain.DefaultAccount)
	}
	// err ya sugiere crearla con copysse account add.
	return domain.Account{}, fmt.Errorf("la carga es de la cuenta %s, que no existe en este equipo: indica el destino con "+
		"--account (p. ej. --account %s): %w", src, domain.DefaultAccount, err)
}
