package desktop

import (
	"context"
	"errors"
	"os"
	"time"

	"copysse/internal/app"
	"copysse/internal/compose"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// Los casos de uso que usa el puente, como interfaces: los cumplen los
// servicios de internal/app y, en las pruebas, fakes.

// SessionsService es app.Sessions.
type SessionsService interface {
	ListSessions(ctx context.Context, tg app.Target, q app.SessionQuery) (*app.SessionList, error)
	ExportSessions(ctx context.Context, tg app.Target, req app.ExportRequest, c app.Confirmer) (*app.ExportResult, error)
	ImportSessions(ctx context.Context, path string, tg app.Target, req app.ImportRequest, c app.Confirmer) (*app.ImportResult, error)
	Inspect(ctx context.Context, path string) (*app.BundleInspection, error)
}

// AccountsService es app.Accounts.
type AccountsService interface {
	Add(ctx context.Context, req app.AddAccountRequest, c app.Confirmer) (*app.AddAccountResult, error)
	Remove(ctx context.Context, req app.RemoveAccountRequest, c app.Confirmer) (*app.RemoveAccountResult, error)
	Use(ctx context.Context, tg app.Target, sh domain.Shell, switchTo bool) (*app.UseResult, error)
	AddMany(ctx context.Context, tool domain.ToolID, n int, c app.Confirmer) (*app.AddManyResult, error)
	Login(ctx context.Context, tg app.Target, ui app.TokenFlowUI) (*app.LoginResult, error)
}

// OverviewService es app.AccountOverview.
type OverviewService interface {
	Overview(ctx context.Context, tool domain.ToolID) ([]app.OverviewRow, error)
	Usage(ctx context.Context, tool domain.ToolID) ([]app.UsageRow, error)
	ProbeUsage(ctx context.Context, tool domain.ToolID, name string) (app.UsageRow, error)
}

// AuthService es app.Auth.
type AuthService interface {
	Status(ctx context.Context, tg app.Target, all bool) ([]app.AccountAuth, error)
	InstallToken(ctx context.Context, tg app.Target, token string) (*app.AuthInstallResult, error)
	Export(ctx context.Context, tg app.Target, mode domain.AuthMode, dst string, c app.Confirmer) (*app.AuthExportResult, error)
	ImportOrMain(ctx context.Context, src string, tg app.Target, c app.Confirmer) (*app.AuthInstallResult, error)
	RemoveFile(ctx context.Context, path string, c app.Confirmer) (bool, error)
	Send(ctx context.Context, tg app.Target, mode domain.AuthMode, r app.Remote, c app.Confirmer) (*app.AuthExportResult, error)
	TokenTarget(ctx context.Context, tg app.Target) (*app.TokenSetup, error)
	AutoToken(ctx context.Context, tg app.Target, ui app.TokenFlowUI) (*app.AuthInstallResult, error)
	ProbeLive(ctx context.Context, tg app.Target) (*app.LiveCheck, error)
	TokenUserEnv(ctx context.Context, tg app.Target, c app.Confirmer) (*app.UserEnvResult, error)
}

// SetupService es app.Setup.
type SetupService interface {
	FirstRun(ctx context.Context) (bool, error)
	Plan(ctx context.Context) ([]app.SetupItem, error)
	Apply(ctx context.Context, ids []string, c app.Confirmer) (*app.SetupResult, error)
}

// DoctorService es app.Doctor.
type DoctorService interface {
	Run(ctx context.Context, rc string) (*app.DoctorReport, error)
	RunFor(ctx context.Context, req app.DoctorRequest) (*app.DoctorReport, error)
	Fix(ctx context.Context, req app.DoctorRequest, fixID string, c app.Confirmer) (*app.FixResult, error)
}

// FilesService es app.FileDetector.
type FilesService interface {
	DetectFile(ctx context.Context, path string) (*app.FileDetection, error)
}

// Events emite los eventos de Wails (runtime.EventsEmit).
type Events interface {
	Emit(name string, payload any)
}

// Dialogs son los diálogos nativos de archivos ("" = cancelado).
type Dialogs interface {
	OpenFile(title, pattern string) (string, error)
	// OpenFileIn es OpenFile empezando en dir (si existe).
	OpenFileIn(title, dir, pattern string) (string, error)
	OpenDir(title string) (string, error)
	SaveFile(title, defaultName string) (string, error)
}

// Deps son las dependencias del puente. Todas son obligatorias salvo
// Clock, HomeDir y RealPath (nil = las del sistema).
type Deps struct {
	Tools    app.ToolSource
	Sessions SessionsService
	Accounts AccountsService
	Overview OverviewService
	Resolver app.AccountLookup
	Auth     AuthService
	// AuthWith da un AuthService cuyo SecretVault usa esta frase de paso
	// para una sola operación; el puente no la guarda.
	AuthWith func(passphrase string) (AuthService, error)
	Doctor   DoctorService
	Setup    SetupService
	Files    FilesService
	// Server es el servidor propio (docs/SERVIDOR.md): Servidor,
	// sus conversaciones y las entregas de cuenta.
	Server HubDeps
	// Manage es la gestión (conversaciones, skills, sesiones del servidor y
	// el nombre del equipo).
	Manage   ManageDeps
	Shell    domain.Shell
	Events   Events
	Dialogs  Dialogs
	Clock    func() time.Time
	HomeDir  func() (string, error)
	RealPath func(string) (string, error)
}

func (d *Deps) check() error {
	required := []any{d.Tools, d.Sessions, d.Accounts, d.Overview, d.Resolver, d.Auth, d.Doctor, d.Setup, d.Files, d.Events, d.Dialogs}
	for _, v := range required {
		if v == nil {
			return errors.New("desktop: faltan dependencias del puente")
		}
	}
	if d.AuthWith == nil {
		return errors.New("desktop: falta AuthWith")
	}
	if !d.Server.ok() {
		return errors.New("desktop: faltan las dependencias del servidor propio")
	}
	if !d.Manage.ok() {
		return errors.New("desktop: faltan las dependencias de la gestión")
	}
	if d.Clock == nil {
		d.Clock = time.Now
	}
	if d.HomeDir == nil {
		d.HomeDir = os.UserHomeDir
	}
	if d.RealPath == nil {
		d.RealPath = sys.RealPath
	}
	return nil
}

// FromGraph son las dependencias reales, del grafo de internal/compose.
func FromGraph(g *compose.Graph, ev Events, dl Dialogs) Deps {
	return Deps{Tools: g.Tools, Sessions: g.Sessions, Accounts: g.Accounts, Overview: g.Overview,
		Resolver: g.Resolver, Auth: g.Auth, Doctor: g.Doctor, Setup: g.Setup, Files: g.Files, Server: hubFromGraph(g),
		Manage: manageFromGraph(g),
		Shell:  g.Shell, Events: ev, Dialogs: dl,
		AuthWith: func(pass string) (AuthService, error) {
			v, err := compose.NewPassphraseVault(pass)
			if err != nil {
				return nil, err
			}
			return g.AuthWith(v)
		}}
}
