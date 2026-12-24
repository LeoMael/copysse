package app

import (
	"errors"
	"fmt"

	"copysse/internal/domain"
)

// ErrSpaceDowngrade: este equipo vio cifrado un workspace que el servidor da
// ahora sin cifrar. Alguien pudo cambiarlo para que subas en claro.
var ErrSpaceDowngrade = fmt.Errorf("%w: un workspace con frase ahora sale sin cifrar", ErrIntegrity)

// ErrUploadRejected: el servidor no aceptó la subida. O llegó a medias, o el
// workspace ya no va como cuando se leyó (con frase o sin cifrar).
var ErrUploadRejected = errors.New("la subida llegó incompleta al servidor; no se cambió nada")

func spaceDowngrade(srv domain.Server, space string) error {
	return fmt.Errorf("%w (%s en %s): no se usa. Si lo borraste y lo volviste a crear sin cifrar, dale otro nombre; si no, "+
		"alguien lo cambió en el servidor", ErrSpaceDowngrade, space, srv.Name)
}

// spaceLocked: el workspace va con frase y este equipo no lo ha abierto.
func spaceLocked(srv domain.Server, space string) error {
	base := fmt.Sprintf("el workspace %s de %s va con frase y no está abierto en este equipo", space, srv.Name)
	return WithSteps(fmt.Errorf("%w: %s: ábrelo con «copysse space open %s»", ErrNotConnected, base, space), base, StepServers)
}

func spaceMissing(srv domain.Server, space string) error {
	base := fmt.Sprintf("no hay ningún workspace %s en %s", space, srv.Name)
	return WithSteps(fmt.Errorf("%w: %s (míralos con «copysse space ls»)", ErrHubMissing, base), base, StepServers)
}

func noWorkspace(srv domain.Server) error {
	return usageHint("elige un workspace de "+srv.Name+" o crea uno", ": --space NOMBRE, o «copysse space new NOMBRE»; si ya usabas "+
		"copysse con este servidor, abre el tuyo con «copysse space open personal»", StepServers)
}
