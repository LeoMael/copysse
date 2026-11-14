// Package secret guarda secretos en disco con permisos restringidos (0600 y
// carpetas 0700; en Windows, ACL solo para el usuario actual), lee secretos
// sin eco por la terminal y cifra cargas con age y frase de paso.
//
// Implementa app.TokenStore (TokenStore) y app.SecretVault (Vault). Nada de
// este paquete escribe secretos en argv, logs ni el portapapeles, y los
// errores nunca muestran el contenido de un secreto.
package secret
