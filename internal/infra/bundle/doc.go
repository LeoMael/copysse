// Package bundle implementa app.BundleIO: el paquete .copysse es un tar.gz
// con los archivos y, al final, un manifest.json que lista cada archivo con
// su sha256 (formato 1, compatible byte a byte con las versiones anteriores).
//
// Write empaqueta las entradas de un app.ExportPlan y traduce app.Manifest al
// formato en disco. Extract descomprime en una carpeta temporal nueva con
// límites (bomba de descompresión), rechaza enlaces, rutas que salen de la
// carpeta o no portables a Windows, archivos no listados y sha256 distintos,
// y si algo falla no deja nada escrito.
package bundle
