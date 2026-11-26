package app

import (
	"fmt"

	"copysse/internal/domain"
)

// As descubre un puerto opcional de un adaptador (ISP).
func As[T any](t Tool) (T, bool) {
	v, ok := t.(T)
	return v, ok
}

// Capabilities describe qué puertos implementa t.
func Capabilities(t Tool) domain.Capabilities {
	_, sessions := As[SessionCatalog](t)
	_, export := As[SessionExporter](t)
	_, imp := As[SessionImporter](t)
	_, native := As[NativeImporter](t)
	_, auth := As[AuthProvider](t)
	_, creds := As[CredentialSwitcher](t)
	_, guide := As[LoginGuider](t)
	_, extCat := As[ExtensionCatalog](t)
	_, extWrite := As[ExtensionWriter](t)
	l := t.Layout()
	return domain.Capabilities{
		Sessions:     sessions,
		Export:       export,
		Import:       imp || native,
		Auth:         auth,
		Accounts:     l != nil && l.EnvVar() != "",
		NativeImport: native && !imp,
		Credentials:  creds,
		LoginGuide:   guide,
		Extensions:   extCat,
		ExtInstall:   extWrite,
		Hub:          hubTool(t),
	}
}

// lookupTool busca la herramienta en src.
func lookupTool(src ToolSource, id domain.ToolID) (Tool, error) {
	if src == nil {
		return nil, fmt.Errorf("%w: falta el registro de herramientas", ErrMisconfig)
	}
	t, ok := src.Get(id)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnknownTool, id)
	}
	return t, nil
}

// port busca la herramienta y su puerto T; what describe la operación en el error.
func port[T any](src ToolSource, id domain.ToolID, what string) (Tool, T, error) {
	var zero T
	t, err := lookupTool(src, id)
	if err != nil {
		return nil, zero, err
	}
	p, ok := As[T](t)
	if !ok {
		return nil, zero, fmt.Errorf("%s con %s: %w", what, id, ErrUnsupported)
	}
	return t, p, nil
}

// toolName es el nombre para mostrar de la herramienta id (Describe; el
// id si no está registrada).
func toolName(src ToolSource, id domain.ToolID) string {
	if t, err := lookupTool(src, id); err == nil {
		name, _ := Describe(t)
		return name
	}
	return string(id)
}
