// Package accountsrepo guarda el registro de cuentas de copysse
// (accounts.json en sys.ConfigDir()) e implementa app.AccountRepo (Repo) y
// app.HomeStore (Homes).
//
// Reglas del registro:
//   - cada entrada se valida al cargar (herramienta registrada, nombre, comando
//     de shell y carpeta absoluta); las inválidas se omiten con un aviso y
//     nunca llegan a las funciones de shell, pero se conservan al guardar;
//   - la carpeta de la cuenta principal nunca se guarda ni se lee del
//     registro: se calcula en tiempo de ejecución con el AccountLayout de la
//     herramienta;
//   - si la variable de la herramienta (AccountLayout.EnvVar) apunta a otra
//     cuenta registrada, la principal no se resuelve: estamos dentro de esa
//     cuenta (se lista con AccountLayout.MainHome);
//   - "active" guarda la cuenta activa de cada herramienta (copysse account
//     use); solo puede ser una cuenta registrada que no sea la principal.
//
// No sabe nada de ninguna herramienta concreta: todo sale de sus puertos.
// La copia de configuración al crear una cuenta es de cada adaptador
// (app.AccountProvisioner).
package accountsrepo
