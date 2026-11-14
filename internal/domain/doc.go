// Package domain reúne los tipos puros de copysse: herramientas, sesiones,
// proyectos, cuentas, cargas secretas, avisos y confirmaciones.
//
// No hace E/S: no importa os, io, exec, net ni ningún paquete de copysse.
// Las reglas que contiene (validaciones de nombres y de cargas) son
// deterministas y se prueban sin disco.
package domain
