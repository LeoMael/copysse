// Package fsx es la única implementación de escritura transaccional de
// copysse: los adaptadores describen *qué* instalar con un fsplan.Plan (Put,
// PutTree, AppendMissingLines, MoveToBackup; el vocabulario puro vive en
// internal/fsplan) y Apply decide *cómo*:
//
//  1. valida el plan y prepara cada salida en una carpeta temporal junto a su
//     destino (mismo sistema de archivos): todavía no se ve nada;
//  2. respalda todos los destinos existentes que van a cambiar (mover con
//     reserva copiar+borrar si el respaldo está en otro sistema de archivos);
//  3. instala con renombrados; si alguno falla, deshace todo desde los
//     respaldos y devuelve el resultado parcial junto con el error;
//  4. pone la fecha actual a lo escrito (las herramientas purgan sesiones
//     viejas por mtime).
//
// También ofrece las primitivas de escritura atómica (WriteAtomic),
// exclusiva (WriteExclusive) y de respaldo (MoveAside) que usan el resto de
// paquetes. En Windows los renombrados se reintentan ante bloqueos
// transitorios (antivirus, indexador) y los permisos solo se aplican en Unix.
//
// No hay estado global: los renombrados los hace un Mover, que Applier lleva
// como campo. Las funciones del paquete (Apply, MoveAside, WriteAtomic…) usan
// el valor cero, que es el comportamiento real; las pruebas inyectan fallos
// con Applier{Mover: Mover{Rename: …}}.
package fsx
