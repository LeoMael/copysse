// Package transport implementa app.Transport con ssh: la carga secreta viaja
// por la entrada estándar del ssh (cifrada por el propio ssh), nunca en la
// línea de comandos ni en archivos temporales. En el otro equipo la recibe
// `copysse auth receive`, que la lee de su entrada estándar (Receive).
package transport
