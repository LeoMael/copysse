package app

import (
	"time"

	"copysse/internal/domain"
)

// Preview es un plan listo para mostrarse antes de confirmar. Los tipos
// concretos son *ExportPreview, *ImportPreview, *AuthPreview y
// *AccountPreview y *RCPreview; present.Preview los dibuja.
type Preview interface{ isPreview() }

// ExportPreview es lo que se va a empaquetar.
type ExportPreview struct {
	Tool        domain.ToolID
	Account     domain.Account
	Plan        *ExportPlan
	Output      string
	ToolVersion string
	// OutputExists: ya hay algo en Output; ExportSessions no lo pisa y
	// termina con error tras mostrar el plan, sin preguntar.
	OutputExists bool
	// Share es lo que tapó el filtro de compartir (con ForTeam se llena al
	// escribir o al recorrer las entradas; con ForOther, antes de preguntar).
	Share *ShareStats
	// ForOther: el archivo es para otra persona (ExportRequest.Share).
	ForOther bool
	// Secrets son los posibles secretos del archivo (solo con ForOther).
	Secrets []domain.SecretCount
}

// ImportPreview es lo que se va a instalar.
type ImportPreview struct {
	Tool         domain.ToolID
	Account      domain.Account
	Manifest     Manifest
	Plan         *ImportPlan
	LocalVersion string // versión de la herramienta en este equipo
	LocalFound   bool   // la herramienta está instalada aquí
	DryRun       bool
	// DestConfirmed: el destino lo decidió el paquete y app ya preguntó
	// domain.ConfirmDestCwd (aceptada) antes de planificar.
	DestConfirmed bool
	// Native, si no es nil, es el plan de un NativeImporter. Plan lleva
	// entonces su Summary, Warnings y Confirmations y un Install vacío.
	Native *NativeImportPlan
}

// AuthAction es la operación de autenticación que se previsualiza.
type AuthAction string

// Operaciones de autenticación.
const (
	AuthExportFile AuthAction = "export"
	AuthImportFile AuthAction = "import"
	AuthSend       AuthAction = "send"
	AuthReceive    AuthAction = "receive"
	// AuthInstallToken: token pegado en este equipo (auth token install/setup).
	AuthInstallToken AuthAction = "token"
)

// PayloadInfo describe una carga secreta sin el secreto.
type PayloadInfo struct {
	Tool       domain.ToolID
	Mode       domain.AuthMode
	Account    string
	CreatedAt  time.Time
	SourceHost string
	// Email es la cuenta de la carga si el adaptador la sabe sin red
	// (PayloadEmailer); "" = no se sabe.
	Email string
}

func payloadInfo(p domain.SecretPayload) PayloadInfo {
	return PayloadInfo{Tool: p.Tool, Mode: p.Mode, Account: p.Account, CreatedAt: p.CreatedAt, SourceHost: p.SourceHost}
}

// ExistingLogin es el inicio de sesión que ya tiene la cuenta de destino de
// una importación.
type ExistingLogin struct {
	Email string // "" si la herramienta no lo dice
}

// AuthPreview es lo que se va a exportar, enviar o instalar.
type AuthPreview struct {
	Action  AuthAction
	Account domain.Account // cuenta local (origen o destino)
	Payload PayloadInfo
	Dest    string  // archivo de salida (export)
	Remote  *Remote // destino remoto (send)
	Command string  // línea de ssh que se ejecutará (send)
	// Warnings son los avisos del adaptador al armar la carga (export, send).
	Warnings []domain.Warning
	// Existing: la cuenta de destino ya tiene un inicio de sesión (import,
	// receive); nil si no tiene o no se sabe.
	Existing *ExistingLogin
	// NewAccount es la cuenta que se crea para instalar ahí la carga (se
	// eligió "agregar como cuenta nueva"); Account pasa a ser esa.
	NewAccount *AccountPreview
	// ForgetToken: al instalar las credenciales se olvida (con respaldo) la
	// llave guardada de la cuenta, que tendría prioridad sobre ellas.
	ForgetToken bool
}

// AccountAction es la operación de cuentas que se previsualiza.
type AccountAction string

// Operaciones de cuentas.
const (
	AccountAdd    AccountAction = "add"
	AccountRemove AccountAction = "remove"
)

// AccountPreview es lo que se va a crear o quitar.
type AccountPreview struct {
	Action     AccountAction
	Account    domain.Account
	From       *domain.Account // cuenta de la que se copia (add)
	Provision  *ProvisionPlan  // qué se copia (add); nil = nada
	Registered bool            // está en el registro (remove)
	HomeExists bool            // la carpeta existe (remove)
	HasToken   bool            // hay token guardado (remove)
	Logout     bool            // se cerrará la sesión antes (remove)
	Warnings   []domain.Warning
}

// RCPreview es el cambio que se va a escribir en el archivo de arranque.
type RCPreview struct {
	Plan *RCPlan
}

func (*RCPreview) isPreview()      {}
func (*ExportPreview) isPreview()  {}
func (*ImportPreview) isPreview()  {}
func (*AuthPreview) isPreview()    {}
func (*AccountPreview) isPreview() {}
