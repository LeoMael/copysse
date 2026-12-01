// Package jsonlog lee registros JSONL de conversaciones sin confiar en ellos:
// líneas con tope (una enorme se cuenta y se salta, sin cargarla) y muestras
// del principio y del final, para describir un registro de cientos de MB sin
// leerlo entero. No sabe nada de ninguna herramienta.
package jsonlog
