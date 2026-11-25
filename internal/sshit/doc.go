// Package sshit son las pruebas de punta a punta del servidor propio
// (docs/SERVIDOR.md §11) contra un contenedor openssh-server de verdad:
// `make test-ssh` (etiqueta sshit). Usan el binario de copysse, el ssh del
// sistema con su known_hosts y dos HOME locales que simulan dos equipos.
// Sin podman (o sin la imagen), las pruebas se saltan con un mensaje.
package sshit
