package domain

// MCPTransport es cómo habla un servidor MCP.
type MCPTransport string

// Transportes de MCP.
const (
	MCPStdio MCPTransport = "stdio" // proceso local (Command, Args)
	MCPHTTP  MCPTransport = "http"  // servidor remoto (URL)
)

// Valid indica si t es un transporte conocido.
func (t MCPTransport) Valid() bool { return t == MCPStdio || t == MCPHTTP }

// MCPServer es un servidor MCP en forma canónica, común a todas las
// herramientas. Los valores sensibles de Env, Headers, Args o URL se
// sustituyen por ${NOMBRE} antes de exportar (ver SecretRef).
type MCPServer struct {
	Name      string
	Transport MCPTransport
	Command   string // stdio
	Args      []string
	Env       map[string]string
	Cwd       string
	URL       string // http
	Headers   map[string]string
	Disabled  bool
	// Extra son claves que la herramienta de origen tiene y el modelo canónico
	// no (timeouts, listas de herramientas…): se conservan para avisar de lo
	// que se pierde al traducir.
	Extra map[string]any
}

// SecretRef es un valor sensible de un MCP: Name es la variable ${NOMBRE}
// que lo sustituye en el paquete y Value, el valor real. Value nunca se
// muestra: String y GoString lo ocultan.
type SecretRef struct {
	Name  string
	Value string
}

// String devuelve solo el nombre, nunca el valor.
func (s SecretRef) String() string { return "${" + s.Name + "}" }

// GoString impide que %#v (y los registros de pruebas) vuelquen el valor.
func (s SecretRef) GoString() string { return "SecretRef{Name:" + s.Name + "}" }

// PluginRef es un plugin por referencia: en el destino lo instala la CLI
// nativa. Nunca lleva archivos.
type PluginRef struct {
	ID          string // plugin@marketplace
	Marketplace string
	Source      string // origen del marketplace (github, git, directory…)
	Version     string
	SHA         string
	Scope       string // alcance nativo del plugin (user, project, local…)
	Enabled     bool
}
