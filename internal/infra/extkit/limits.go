package extkit

// Límites por defecto de una extensión: de sobra para una skill. Los usa
// extfs al leer una carpeta y app al leer los archivos de un paquete, para
// que ambos acepten lo mismo.
const (
	DefaultMaxFiles     = 2000     // número de archivos
	DefaultMaxFileBytes = 8 << 20  // tamaño de un archivo
	DefaultMaxTreeBytes = 64 << 20 // tamaño total
)
