// Package shell genera las funciones de shell de las cuentas (zsh, bash y
// PowerShell) y las enlaza desde el archivo de arranque del usuario
// (~/.zshrc, ~/.bashrc o el $PROFILE de PowerShell). Implementa
// app.ShellIntegration con Integration.
//
// Es genérico sobre las herramientas: cada cuenta que no es la principal
// lleva una función (por defecto <herramienta>-<nombre>) que fija la variable
// de su carpeta (AccountLayout.EnvVar) y ejecuta el binario de la
// herramienta del PATH. Si la herramienta recibe un token de copysse
// (app.TokenEnvVarer), la función lo lee en cada llamada y, si no existe,
// quita el heredado. La cuenta activa de cada herramienta (copysse account
// use) lleva además la función con el nombre de la herramienta a secas. La
// instalación en el rc se divide en PlanRC (sin escribir) y ApplyRC: la
// confirmación la hace quien llama.
package shell
