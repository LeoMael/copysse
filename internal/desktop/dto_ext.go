package desktop

// Tipos de Gestión → Skills y de las subidas a tu espacio personal, con los
// mismos campos JSON que desktop/frontend/src/bridge/extTypes.ts. Ninguno
// lleva valores secretos; el contenido es texto plano ya saneado.

// ExtRef nombra una extensión de este equipo (Account "" = es del equipo).
type ExtRef struct {
	Tool    string `json:"tool"`
	Account string `json:"account"`
	Scope   string `json:"scope"` // account | machine | project
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	Origin  string `json:"origin"`
	Project string `json:"project"`
}

// ExtItem es una extensión de este equipo.
type ExtItem struct {
	ExtRef
	Key         string `json:"key"` // «tipo:nombre» normalizado
	Version     string `json:"version"`
	Description string `json:"description"`
	Path        string `json:"path"`
	Size        int64  `json:"size"`
	Hash        string `json:"hash"`
	RunsCode    bool   `json:"runsCode"`
	Plugin      bool   `json:"plugin"` // ejecuta código al abrir una sesión, sin usarla
	HasSecrets  bool   `json:"hasSecrets"`
	Copyable    bool   `json:"copyable"`  // se puede copiar y subir
	Removable   bool   `json:"removable"` // se puede borrar: solo lo tuyo
	Favorite    bool   `json:"favorite"`
	Warnings    []Line `json:"warnings"`
}

// ExtAccount es una cuenta que se miró.
type ExtAccount struct {
	Tool    string `json:"tool"`
	Account string `json:"account"`
}

// ExtInventory son las extensiones de todas las herramientas y cuentas.
type ExtInventory struct {
	Items    []ExtItem    `json:"items"`
	Accounts []ExtAccount `json:"accounts"`
	Warnings []Line       `json:"warnings"`
}

// ExtColumn es una columna de la matriz.
type ExtColumn struct {
	Tool    string `json:"tool"`
	Account string `json:"account"`
	Scope   string `json:"scope"`
}

// ExtCell es lo que hay en una columna (Item nil = falta).
type ExtCell struct {
	State string   `json:"state"` // same | differs | missing | info
	Item  *ExtItem `json:"item"`
}

// ExtMatrixRow es una extensión y su celda en cada columna.
type ExtMatrixRow struct {
	Key     string    `json:"key"`
	Kind    string    `json:"kind"`
	Name    string    `json:"name"`
	Origin  string    `json:"origin"`
	Scope   string    `json:"scope"`
	Project string    `json:"project"`
	Cells   []ExtCell `json:"cells"`
}

// ExtMatrix compara las extensiones de todas las cuentas.
type ExtMatrix struct {
	Columns  []ExtColumn    `json:"columns"`
	Rows     []ExtMatrixRow `json:"rows"`
	Warnings []Line         `json:"warnings"`
}

// ExtFile es un archivo de una extensión.
type ExtFile struct {
	Path       string `json:"path"`
	Size       int64  `json:"size"`
	Executable bool   `json:"executable"`
	Binary     bool   `json:"binary"`
}

// ExtContent es el contenido de un archivo, con los posibles secretos tapados.
type ExtContent struct {
	Path      string `json:"path"`
	Text      string `json:"text"` // texto plano saneado
	Binary    bool   `json:"binary"`
	Truncated bool   `json:"truncated"`
	Redacted  bool   `json:"redacted"`
}

// ExtDetail son los datos, los archivos y el contenido de una extensión.
type ExtDetail struct {
	Item     ExtItem     `json:"item"`
	Files    []ExtFile   `json:"files"`
	Content  *ExtContent `json:"content"`
	Code     []string    `json:"code"`
	Remote   *RemoteExt  `json:"remote"`
	Warnings []Line      `json:"warnings"`
}

// ExtCopyReq es la petición de StartExtCopy.
type ExtCopyReq struct {
	Refs        []ExtRef `json:"refs"` // de una sola cuenta
	ToTool      string   `json:"toTool"`
	ToAccount   string   `json:"toAccount"` // "" = la principal
	Replace     bool     `json:"replace"`
	WithSecrets bool     `json:"withSecrets"`
	AllowPlugin bool     `json:"allowPlugin"` // también las que son plugins (ext_plugin, de peligro)
}

// ExtExportReq es la petición de StartExtExport.
type ExtExportReq struct {
	Refs        []ExtRef `json:"refs"` // de una sola cuenta
	WithSecrets bool     `json:"withSecrets"`
	Out         string   `json:"out"` // "" = DefaultExtExportPath
}

// ExtImportReq es la petición de StartExtImport.
type ExtImportReq struct {
	Path        string `json:"path"`
	ToTool      string `json:"toTool"` // "" = la del paquete
	ToAccount   string `json:"toAccount"`
	Replace     bool   `json:"replace"`
	WithSecrets bool   `json:"withSecrets"`
	AllowPlugin bool   `json:"allowPlugin"`
}

// TrashedExt es una extensión en la papelera.
type TrashedExt struct {
	ID          string `json:"id"`
	Tool        string `json:"tool"`
	Account     string `json:"account"` // "" si era del equipo
	Scope       string `json:"scope"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Key         string `json:"key"`
	Description string `json:"description"`
	Size        int64  `json:"size"`
	Path        string `json:"path"`
	DeletedAt   string `json:"deletedAt"`
	ExpiresAt   string `json:"expiresAt"`
	// Problem dice que no está como se guardó ("" = sí lo está): se devuelve
	// con StartExtTrashRecover y no caduca sola.
	Problem string `json:"problem"`
}

// ExtTrash es la papelera de extensiones.
type ExtTrash struct {
	Entries  []TrashedExt `json:"entries"`
	Size     int64        `json:"size"`
	Broken   int          `json:"broken"` // las que no se pueden leer: solo se borran al vaciar
	Warnings []Line       `json:"warnings"`
}

// ExtFavorite es una favorita.
type ExtFavorite struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
	Key  string `json:"key"`
}

// RemoteExt es una extensión del espacio personal.
type RemoteExt struct {
	Space       string `json:"space"` // el workspace donde está
	Tool        string `json:"tool"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Key         string `json:"key"` // «herramienta:tipo:nombre»
	Ref         string `json:"ref"` // key@versión: la que se ve
	Description string `json:"description"`
	Status      string `json:"status"`
	StatusLabel string `json:"statusLabel"`
	Note        string `json:"note"`
	Account     string `json:"account"` // la de este equipo donde está ("" = ninguna o del equipo)
	Scope       string `json:"scope"`   // "" = no está aquí
	Bytes       int64  `json:"bytes"`
	Files       int    `json:"files"`
	RunsCode    bool   `json:"runsCode"`
	Plugin      bool   `json:"plugin"`
	WithSecrets bool   `json:"withSecrets"`
	Rev         int    `json:"rev"`
	Versions    int    `json:"versions"`
	Size        int64  `json:"size"`
	StoredSize  int64  `json:"storedSize"`
	Author      string `json:"author"`
	By          string `json:"by"`
	PushedAt    string `json:"pushedAt"`
	Favorite    bool   `json:"favorite"`
}

// RemoteExtList son las extensiones del espacio personal.
type RemoteExtList struct {
	Server string      `json:"server"`
	Size   int64       `json:"size"`
	Exts   []RemoteExt `json:"exts"`
}

// ExtPushReq es la petición de StartExtPush.
type ExtPushReq struct {
	Space       string   `json:"space"` // el workspace ("" = el último usado)
	Server      string   `json:"server"`
	Refs        []ExtRef `json:"refs"` // de una sola cuenta; vacío con fav
	Fav         bool     `json:"fav"`
	FromTool    string   `json:"fromTool"` // con fav
	FromAccount string   `json:"fromAccount"`
	Replace     bool     `json:"replace"`
	WithSecrets bool     `json:"withSecrets"`
}

// ExtPullReq es la petición de StartExtPull.
type ExtPullReq struct {
	Space       string   `json:"space"` // el workspace ("" = el último usado)
	Server      string   `json:"server"`
	Refs        []string `json:"refs"` // RemoteExt.Ref
	Fav         bool     `json:"fav"`
	All         bool     `json:"all"`
	ToTool      string   `json:"toTool"`    // "" = la de cada una
	ToAccount   string   `json:"toAccount"` // "" = la principal
	Replace     bool     `json:"replace"`
	AllowPlugin bool     `json:"allowPlugin"`
}

// ExtRemoteRemoveReq es la petición de StartExtRemoteRemove.
type ExtRemoteRemoveReq struct {
	Space  string   `json:"space"` // el workspace ("" = el último usado)
	Server string   `json:"server"`
	Refs   []string `json:"refs"` // RemoteExt.Ref
}

// ExtBundleItem es una extensión de un archivo.
type ExtBundleItem struct {
	Index       int      `json:"index"` // su número, desde 1 (ExtInspect)
	Kind        string   `json:"kind"`
	Name        string   `json:"name"`
	Key         string   `json:"key"`
	Description string   `json:"description"`
	Size        int64    `json:"size"`
	Files       int      `json:"files"`
	RunsCode    bool     `json:"runsCode"`
	Plugin      bool     `json:"plugin"`
	Code        []string `json:"code"`        // qué ejecuta
	SecretNames []string `json:"secretNames"` // solo nombres
}

// ExtBundle es lo que trae un archivo de extensiones.
type ExtBundle struct {
	Path      string          `json:"path"`
	Tool      string          `json:"tool"`
	Host      string          `json:"host"`
	CreatedAt string          `json:"createdAt"`
	Encrypted bool            `json:"encrypted"` // trae valores secretos, cifrados
	Items     []ExtBundleItem `json:"items"`
	Detail    *ExtDetail      `json:"detail"` // la elegida
	Warnings  []Line          `json:"warnings"`
}

// ExtCode es lo que ejecuta una extensión (confirmaciones runs_code y ext_plugin).
type ExtCode struct {
	Key    string `json:"key"`
	Detail string `json:"detail"`
}
