package app

import (
	"fmt"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// setupWarnings son los avisos del resultado de `server setup`.
func setupWarnings(f *ProvisionFacts, user string) []domain.Warning {
	var out []domain.Warning
	if !f.PasswordLocked {
		out = append(out, setupWarn("no se pudo comprobar que %s no tenga contraseña: revísalo con «sudo passwd -S %s»", user, user))
	}
	switch f.Linger {
	case "failed":
		out = append(out, setupWarn("no se pudo activar «loginctl enable-linger»: tmux podría cerrarse al salir (hará falta "+
			"para pasar el trabajo)"))
	case "na":
		out = append(out, setupWarn("el servidor no tiene loginctl: no se activó linger (si usa systemd-logind, tmux podría "+
			"cerrarse al salir)"))
	}
	return out
}

// teamSetupWarnings son los avisos de más de `server setup --team`: lo que
// no se pudo limpiar en la cuenta del grupo, lo que sshd haría por fuera de
// la puerta y el disco que comparte el almacén.
func teamSetupWarnings(f *ProvisionFacts, user string) []domain.Warning {
	var out []domain.Warning
	if f.Uncut {
		out = append(out, setupWarn("el servidor no tiene pkill: no se cortaron las sesiones abiertas de %s, y quien acabas de "+
			"quitar o cambiar de llave podría seguir dentro mientras mantenga una conexión ssh abierta. Ciérralas en el "+
			"servidor («sudo pkill -KILL -u %s»)", user, user))
	}
	if f.Dropped > 0 {
		out = append(out, setupWarn("se quitaron %d líneas de authorized_keys de %s que no pasaban por la puerta del grupo: "+
			"solo pueden entrar los miembros", f.Dropped, user))
	}
	if f.Keys2Moved {
		out = append(out, setupWarn("se apartó ~/.ssh/authorized_keys2 de %s: sshd también lo lee, y una llave sin limitar ahí "+
			"daría una shell en el servidor", user))
	}
	if f.LingerOffFailed {
		out = append(out, setupWarn("%s sigue con «loginctl enable-linger» y no se pudo quitar: sus servicios de usuario podrían "+
			"arrancar solos. Quítalo en el servidor («sudo loginctl disable-linger %s»)", user, user))
	}
	out = append(out, sshdWarnings(f.SSHD, user)...)
	if f.MaxStore >= 0 {
		out = append(out, teamDiskWarning(user, storeCapText(f.MaxStore), f.MaxStore))
	}
	return out
}

// sshdTexts explican lo que `sshd -T` dice que rodearía la puerta.
var sshdTexts = map[string]string{
	SSHDKeysFile: "sshd no lee solo ~/.ssh/authorized_keys de %s (AuthorizedKeysFile; en Debian y Ubuntu, también " +
		"authorized_keys2): copysse aparta authorized_keys2 en cada preparación, pero una llave en otro archivo no " +
		"pasaría por la puerta. Deja «AuthorizedKeysFile .ssh/authorized_keys» en /etc/ssh/sshd_config",
	SSHDKeysCommand: "sshd saca llaves de %s de un programa (AuthorizedKeysCommand): esas no pasan por la puerta del grupo",
	SSHDUserCA: "sshd acepta certificados de una autoridad para %s (TrustedUserCAKeys): con un certificado se entraría " +
		"sin pasar por la puerta del grupo",
	SSHDUserEnv: "sshd deja que %s ponga sus variables de entorno (PermitUserEnvironment): ponlo en «no»",
}

func sshdWarnings(sshd, user string) []domain.Warning {
	if sshd == "" || sshd == "na" {
		return []domain.Warning{setupWarn("no se pudo comprobar con «sshd -T» cómo trata sshd a %s: revisa que solo use "+
			"~/.ssh/authorized_keys y que no tenga AuthorizedKeysCommand, TrustedUserCAKeys ni PermitUserEnvironment", user)}
	}
	var out []domain.Warning
	for _, k := range strings.Split(sshd, ",") {
		if t, ok := sshdTexts[k]; ok {
			out = append(out, setupWarn(t, user))
		}
	}
	return out
}

// teamPreviewWarnings son los avisos de la vista previa de un grupo.
func teamPreviewWarnings(preq ProvisionRequest) []domain.Warning {
	capText := fmt.Sprintf("el que ya tenga o, si aún no tiene ninguno, %s", text.HumanSize(preq.MaxStore))
	if preq.MaxStoreSet {
		capText = storeCapText(preq.MaxStore)
	}
	return []domain.Warning{teamDiskWarning(preq.User, capText, preq.MaxStore)}
}

func storeCapText(n int64) string {
	if n == 0 {
		return "ninguno (sin tope)"
	}
	return text.HumanSize(n)
}

// teamDiskWarning dice que el almacén del grupo comparte el disco con el resto
// del servidor, su tope y cómo poner una cuota del sistema (copysse no la
// pone).
func teamDiskWarning(user, capText string, capBytes int64) domain.Warning {
	if capBytes <= 0 {
		capBytes = domain.DefaultTeamMaxStore
	}
	return domain.Warning{Code: domain.WarnGeneric, Text: fmt.Sprintf("el almacén del grupo comparte el disco con el "+
		"resto del servidor: cada subida deja al menos 1 GiB libre, y el tope del almacén es %s (se elige con "+
		"--max-store; 0 = sin tope). Para un límite que imponga el sistema, pon una cuota a %s (copysse no la pone): "+
		"con ext4, «sudo setquota -u %s 0 %d 0 0 /home»; con XFS, «sudo xfs_quota -x -c 'limit -u bhard=%dm %s' /home» "+
		"(cambia /home por el sistema de archivos de su carpeta, con las cuotas activadas)",
		capText, user, user, capBytes>>10, capBytes>>20, user)}
}

func setupWarn(format string, a ...any) domain.Warning {
	return domain.Warning{Code: domain.WarnGeneric, Text: fmt.Sprintf(format, a...)}
}
