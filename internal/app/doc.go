// Package app contiene los casos de uso de copysse y los puertos que
// implementan los adaptadores (internal/tools/*) y la infraestructura
// (internal/infra/*).
//
// Reglas: app solo depende de domain, del vocabulario declarativo de
// internal/fsplan y de interfaces (nunca de infra/fsx, el ejecutor). No
// llama al sistema operativo: todo lo que toca disco, procesos, red o
// terminal entra por un puerto inyectado.
//
// Puertos de adaptador (ports.go, ports_tool.go): Tool, SessionCatalog,
// SessionExporter, SessionImporter, AuthProvider, AccountLayout y los
// opcionales (Resumer, LoginGuider, TokenGenerator, AuthModesDescriber…).
// Una herramienta implementa solo los que soporta; la app los descubre con
// As (Capabilities).
//
// Puertos de caso de uso (ports_usecase.go, ports_shell.go,
// ports_doctor.go): ToolSource, BundleIO, OutputChecker, LocalHost,
// Installer, Confirmer (+ Reviewer opcional), AccountLookup, AccountRepo,
// RegistryWarner, ShellIntegration, ShellLister, ShellRC, ShellStatus,
// HomeStore, TokenStore, TokenPather, SecretVault y Transport. Los de
// infraestructura son dependencias explícitas: cada servicio se construye
// con su New… (NewSessions, NewAuth…), que comprueba que no falte ninguna.
//
// El Confirmer no es parte de ningún servicio: lo recibe, como último
// argumento, cada caso de uso que pregunta. Una vez confirmada la escritura,
// la fase que instala corre con context.WithoutCancel.
//
// Casos de uso: Sessions (sessions_*.go), Auth (auth_*.go),
// AccountResolver, Accounts, ShellSetup, Credentials y AccountOverview
// (accounts_*.go) y Doctor (doctor_*.go).
package app
