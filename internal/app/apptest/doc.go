// Package apptest tiene los dobles de prueba compartidos por las pruebas de
// app, ui, contracttest e infra: layout de cuentas, fuente de herramientas,
// registro de cuentas, instalador, almacén de tokens, bóveda, confirmador y
// reloj fijo. El subpaquete exttest tiene los dobles de extensiones, que sí
// necesitan tipos de app.
//
// Es solo para pruebas: ningún archivo de producción (que no acabe en
// _test.go) puede importarlo; lo comprueba TestOnlyImportedByTests.
//
// No importa internal/app a propósito, para que también lo usen las pruebas
// internas de app (package app) sin ciclo de importación. Por eso Source es
// genérico (apptest.Source[app.Tool] cumple app.ToolSource) y los dobles que
// necesitan tipos de app (herramientas, paquetes, vistas de paquete,
// revisores) viven en cada paquete de pruebas.
package apptest
