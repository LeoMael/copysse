package domain

// Credential es una credencial nativa de una cuenta (un proveedor o perfil
// con sesión iniciada). Nunca lleva el secreto.
type Credential struct {
	Provider string // proveedor o servicio (p. ej. "anthropic", "openai")
	ID       string // identificador estable dentro del proveedor
	Label    string // nombre para mostrar (correo, perfil…)
	Method   string // método de inicio de sesión (oauth, api key…)
	Active   bool   // es la que usa la herramienta ahora
}
