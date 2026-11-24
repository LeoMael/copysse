package app

import (
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// ExtSelection elige qué extensiones de una cuenta se leen, se pasan o se
// exportan: por referencia (Refs) o todas las de unos tipos (Kinds). Hay que
// indicar una de las dos formas, no las dos.
type ExtSelection struct {
	Refs []domain.ExtRef
	// Kinds elige todas las extensiones copiables del usuario de esos tipos
	// (y las del Project, si se indica; el resto no se toca).
	Kinds []domain.ExtKind
	// Project es la carpeta de un proyecto cuyas extensiones también se
	// consideran (solo se exportan: no se pasan entre cuentas).
	Project string
}

// ExtCellState es el estado de una extensión en una columna de la matriz.
type ExtCellState string

// Estados de una celda de la matriz.
const (
	CellSame    ExtCellState = "same"    // está y es igual (mismo Hash) que en las demás
	CellDiffers ExtCellState = "differs" // está pero con otro contenido
	CellMissing ExtCellState = "missing" // no está
	CellInfo    ExtCellState = "info"    // solo se muestra (no se compara)
)

// ExtColumn es una columna de la matriz: una cuenta o, con ScopeMachine, lo
// que comparten todas las cuentas de una herramienta (una sola por
// herramienta).
type ExtColumn struct {
	Tool    domain.ToolID
	Account string // "" si Scope es ScopeMachine
	Scope   domain.ExtScope
}

// ExtCell es lo que hay en una columna para una extensión. Ext es nil si
// State es CellMissing.
type ExtCell struct {
	State ExtCellState
	Ext   *domain.Extension
}

// ExtMatrixRow es una extensión (misma Key, origen y proyecto) y su celda en
// cada columna: Cells[i] es la de ExtMatrix.Columns[i].
type ExtMatrixRow struct {
	Key     string
	Kind    domain.ExtKind
	Name    string
	Origin  domain.ExtOrigin
	Scope   domain.ExtScope
	Project string
	Cells   []ExtCell
}

// ExtMatrix compara las extensiones de varias cuentas.
type ExtMatrix struct {
	Columns  []ExtColumn
	Rows     []ExtMatrixRow
	Warnings []domain.Warning
}

// ExtTransferRequest pide pasar extensiones de una cuenta a otra (de la
// misma herramienta o de otra distinta). To.Tool vacío = la de From.
type ExtTransferRequest struct {
	From, To Target
	Select   ExtSelection
	Install  ExtInstallRequest
	DryRun   bool
}

// ExtExportRequest pide guardar extensiones en un paquete .copysse.
type ExtExportRequest struct {
	From   Target
	Select ExtSelection
	// WithSecrets lleva los valores secretos (cifrados con SecretVault). Sin
	// él, los secretos no entran y quedan como ${NOMBRE}.
	WithSecrets bool
	Output      string // "" = DefaultExtBundleName
}

// ExtImportRequest pide instalar las extensiones de un paquete. To.Tool
// vacío = la herramienta de la que salió el paquete.
type ExtImportRequest struct {
	Path string
	To   Target
	// Select limita lo que se instala (vacío = todo lo del paquete).
	Select  ExtSelection
	Install ExtInstallRequest
	DryRun  bool
}

// ExtAction es la operación de extensiones que se previsualiza.
type ExtAction string

// Operaciones de extensiones.
const (
	ExtActionTransfer ExtAction = "transfer"
	ExtActionExport   ExtAction = "export"
	ExtActionImport   ExtAction = "import"
)

// ExtEnd es un extremo de la operación: la herramienta y la cuenta.
type ExtEnd struct {
	Tool    domain.ToolID
	Account domain.Account
}

// ExtCodeLine es lo que ejecuta una extensión con RunsCode, para mostrarlo
// antes de confirmar (sin secretos: los valores se sustituyen por ${NOMBRE}).
type ExtCodeLine struct {
	Key    string
	Detail string
}

// ExtPreview es lo que se va a hacer con las extensiones, listo para
// mostrarse (present.ExtPlan) antes de confirmar. Nunca lleva valores
// secretos, solo sus nombres.
type ExtPreview struct {
	Action ExtAction
	From   *ExtEnd // nil al importar
	To     *ExtEnd // nil al exportar
	// Items es lo elegido en el origen (sin contenido).
	Items []domain.Extension
	// Plan es lo que instalará el destino; nil al exportar.
	Plan *ExtInstallPlan
	// Warnings son los avisos de app y de la lectura (los del plan están en
	// Plan.Warnings).
	Warnings []domain.Warning
	// Confirmations son todas las preguntas que se harán, en orden.
	Confirmations []domain.Confirmation
	// Code es lo que ejecutarán las extensiones que lo hacen.
	Code []ExtCodeLine
	// SecretNames son las variables con secreto (solo nombres).
	SecretNames []string
	// WithSecrets: los valores secretos viajan o se instalan.
	WithSecrets bool
	// Encrypted: el paquete lleva los valores secretos cifrados.
	Encrypted bool
	Output    string    // exportar: archivo de salida
	Manifest  *Manifest // importar: manifiesto del paquete
	DryRun    bool
}

func (*ExtPreview) isPreview() {}

// ExtTransferResult es el resultado de Transfer y de Import. Install es nil
// si no había nada que escribir; con error puede traer lo que llegó a
// hacerse (fallo a mitad).
type ExtTransferResult struct {
	Preview *ExtPreview
	Install *fsplan.Result
	DryRun  bool
}

// ExtExportResult es el resultado de Export.
type ExtExportResult struct {
	Preview *ExtPreview
	Bundle  *BundleInfo
}
