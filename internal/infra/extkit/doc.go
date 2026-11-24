// Package extkit reúne las utilidades comunes a todos los adaptadores de
// extensiones (docs/EXTENSIONES.md §8): validación y normalización de
// nombres, frontmatter YAML, hash de árbol, lectura de carpetas sin seguir
// enlaces simbólicos que salgan de la raíz y manejo de ${VAR}.
//
// No conoce ninguna herramienta y solo lee del disco: escribir es cosa de
// infra/fsx, a través de un fsplan.Plan.
package extkit
