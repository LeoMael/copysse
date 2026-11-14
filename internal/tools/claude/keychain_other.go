//go:build !darwin

package claude

// Fuera de macOS Claude Code usa solo <configDir>/.credentials.json.
const nativeKeychain = false
