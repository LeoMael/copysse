//go:build darwin

package claude

// En macOS Claude Code guarda las credenciales en el Llavero (ver keychain.go).
const nativeKeychain = true
