package present

import (
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// CLIFlags son las opciones " -t HERRAMIENTA --account NOMBRE" que repiten
// en la CLI la herramienta y la cuenta, omitiendo las de por defecto
// (domain.DefaultTool, "" y la principal). Lo usan la CLI, la TUI y los
// textos de present; los valores van saneados y citados para el shell.
func CLIFlags(tool domain.ToolID, account string) string {
	out := ""
	if tool != "" && tool != domain.DefaultTool {
		out += " -t " + text.QuoteSh(san(string(tool)))
	}
	if account != "" && account != domain.DefaultAccount {
		out += " --account " + text.QuoteSh(san(account))
	}
	return out
}

// accountCLIFlags son las de la cuenta acc.
func accountCLIFlags(acc domain.Account) string {
	name := acc.Name
	if acc.IsMain() {
		name = ""
	}
	return CLIFlags(acc.Tool, name)
}

// toolFlag es " -t <herramienta>" salvo para la de por defecto.
func toolFlag(id domain.ToolID) string { return CLIFlags(id, "") }

// accountFlag es " --account <cuenta>" salvo para la principal.
func accountFlag(a domain.Account) string {
	if a.IsMain() {
		return ""
	}
	return CLIFlags("", a.Name)
}
