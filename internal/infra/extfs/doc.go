// Package extfs es la parte de extkit que toca el disco: leer una carpeta de
// extensión en forma canónica (ReadTree) y leer archivos con límite de
// tamaño (ReadLimited). Solo lee: escribir es cosa de infra/fsx, a través de
// un fsplan.Plan.
//
// Vive aparte de extkit para que app dependa solo de lo puro (nombres,
// frontmatter, hash, análisis de contenido) y la E/S quede en los adaptadores
// (docs/ARQUITECTURA.md §1, docs/EXTENSIONES.md §11).
package extfs
