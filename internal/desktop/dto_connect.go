package desktop

// Tipos de conectar un servidor (DESKTOP_BRIDGE.md, «Ampliación: conectar y
// workspaces»), con los mismos campos JSON que bridge/serverTypes.ts. Las
// contraseñas entran como argumento suelto de Start* o por op:input.

// SSHDest es a dónde lleva un servidor según ssh.
type SSHDest struct {
	User string `json:"user"`
	Host string `json:"host"`
	Port int    `json:"port"`
}

// LocalKey es una llave privada de ~/.ssh.
type LocalKey struct {
	Path        string `json:"path"`
	Name        string `json:"name"`
	Type        string `json:"type"`        // "" sin .pub
	Fingerprint string `json:"fingerprint"` // SHA256:… ("" sin .pub)
	Dedicated   bool   `json:"dedicated"`   // la de copysse
}

// SSHHost es un alias de ~/.ssh/config.
type SSHHost struct {
	Alias      string   `json:"alias"`
	User       string   `json:"user"`
	Host       string   `json:"host"`
	Port       int      `json:"port"`
	Identity   []string `json:"identity"`
	ProxyJump  string   `json:"proxyJump"`
	Resolved   bool     `json:"resolved"`
	Registered string   `json:"registered"` // el servidor de copysse que ya lo usa
}

// ServerConnectReq es la petición de StartServerConnect.
type ServerConnectReq struct {
	Name     string `json:"name"`
	Target   string `json:"target"` // usuario@equipo o alias; "" si Name ya está registrado
	Port     int    `json:"port"`   // 0 = el de ssh
	Identity string `json:"identity"`
}
