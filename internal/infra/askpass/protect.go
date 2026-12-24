package askpass

import "copysse/internal/infra/secret"

// protect deja la carpeta del socket solo para este usuario (0700; en
// Windows, su ACL).
func protect(dir string) error { return secret.RestrictDir(dir) }
