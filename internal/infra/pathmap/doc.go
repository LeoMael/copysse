// Package pathmap traduce rutas de un equipo a otro (Unix↔Windows, con o sin
// URI file://) y reescribe archivos JSONL cambiando solo los valores de texto
// que están en rutas de clave concretas, preservando byte a byte todo lo
// demás. Es la única reescritura de rutas de copysse: los adaptadores
// (tools/claude, tools/codex…) solo declaran sus KeyPath y su Mapper, y
// pathmap.JSONL los convierte en el fsplan.Transform del plan.
package pathmap
