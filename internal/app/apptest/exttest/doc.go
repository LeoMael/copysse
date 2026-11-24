// Package exttest tiene los dobles de prueba de extensiones: una herramienta
// con catálogo, lector y escritor en memoria, un BundleIO que guarda los
// paquetes en memoria, el registro de cuentas, la bóveda y el confirmador
// que anota las revisiones.
//
// Vive aparte de apptest porque necesita los tipos de internal/app (apptest
// no puede importarlos): solo lo usan pruebas de paquetes externos a app
// (package app_test) y de otros paquetes. Es solo para pruebas.
package exttest
