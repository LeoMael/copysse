package shell

import (
	"fmt"
	"strings"

	"copysse/internal/infra/text"
)

// renderSh genera shell.zsh o shell.bash (las funciones son iguales; solo
// cambia la cabecera).
func renderSh(fns []Function, sh string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# shell.%s: generado por copysse, no editar.\n", sh)
	b.WriteString("# Se regenera con `copysse shell-init` y con `copysse account add/remove/use`.\n")
	b.WriteString("# El token de copysse (si existe) se lee en cada llamada y solo va al entorno de su herramienta.\n")
	b.WriteString("# Sin token propio se quita el token heredado (sería el de otra cuenta);\n")
	b.WriteString("# env ejecuta la herramienta del PATH, nunca estas funciones (no hay recursión).\n")
	b.WriteString("# La principal (o la cuenta activa) no pasa su token si la variable de su carpeta apunta a otra cuenta.\n")
	for _, f := range fns {
		writeShFunction(&b, f)
	}
	return b.String()
}

// accountComment es el comentario que precede a cada función.
func accountComment(f Function) string {
	if f.Active {
		return fmt.Sprintf("\n# cuenta %s (%s): la activa, `%s` a secas la abre\n", f.Account.Name, f.Account.Tool, f.Bin)
	}
	return fmt.Sprintf("\n# cuenta %s (%s)\n", f.Account.Name, f.Account.Tool)
}

// writeShFunction escribe una función. "function NOMBRE {" en lugar de
// "NOMBRE() {": así un alias con el mismo nombre no rompe la definición al
// cargar el archivo. "command" ejecuta el binario del PATH, nunca la función
// (no hay recursión aunque se llame igual).
func writeShFunction(b *strings.Builder, f Function) {
	if len(f.Launch.Args)+len(f.Launch.Env)+len(f.Launch.Unset) > 0 {
		writeConfiguredSh(b, f)
		return
	}
	envDir := ""
	if f.setsHomeSh() {
		envDir = f.HomeVar + "=" + text.QuoteShAlways(f.Home) + " "
	}
	b.WriteString(accountComment(f))
	fmt.Fprintf(b, "function %s {\n", f.Command)
	if f.TokenVar == "" {
		if f.guardsForeignHome(f.setsHomeSh()) {
			writeShForeignGuard(b, f)
			b.WriteString("  else\n")
			fmt.Fprintf(b, "    %scommand %s \"$@\"\n", envDir, f.Bin)
			b.WriteString("  fi\n")
		} else {
			fmt.Fprintf(b, "  %scommand %s \"$@\"\n", envDir, f.Bin)
		}
		b.WriteString("}\n")
		return
	}
	fmt.Fprintf(b, "  local _tok=%s\n", text.QuoteShAlways(f.TokenFile))
	if f.guardsForeignHome(f.setsHomeSh()) {
		writeShForeignGuard(b, f)
		b.WriteString("  elif [[ -r \"$_tok\" && -s \"$_tok\" ]]; then\n")
	} else {
		b.WriteString("  if [[ -r \"$_tok\" && -s \"$_tok\" ]]; then\n")
	}
	fmt.Fprintf(b, "    %s%s=\"$(<\"$_tok\")\" command %s \"$@\"\n", envDir, f.TokenVar, f.Bin)
	b.WriteString("  else\n")
	fmt.Fprintf(b, "    command env -u %s %s%s \"$@\"\n", f.TokenVar, envDir, f.Bin)
	b.WriteString("  fi\n")
	b.WriteString("}\n")
}

func writeConfiguredSh(b *strings.Builder, f Function) {
	b.WriteString(accountComment(f))
	fmt.Fprintf(b, "function %s {\n", f.Command)
	if f.Active {
		fmt.Fprintf(b, "  if [[ -n \"${%s-}\" && \"${%s%%/}\" != %s ]]; then\n", f.HomeVar, f.HomeVar, text.QuoteShAlways(f.mainHome()))
		fmt.Fprintf(b, "    printf '%%s\\n' %s >&2\n    return 1\n  fi\n", text.QuoteShAlways("copysse: quita "+f.HomeVar+" del entorno antes de usar la cuenta activa."))
	}
	b.WriteString("  command env")
	for _, k := range f.Launch.Unset {
		fmt.Fprintf(b, " -u %s", k)
	}
	if f.setsHomeSh() {
		fmt.Fprintf(b, " %s=%s", f.HomeVar, text.QuoteShAlways(f.Home))
	}
	for _, kv := range f.Launch.Env {
		fmt.Fprintf(b, " %s", text.QuoteShAlways(kv))
	}
	fmt.Fprintf(b, " %s", f.Bin)
	for _, arg := range f.Launch.Args {
		fmt.Fprintf(b, " %s", text.QuoteShAlways(arg))
	}
	b.WriteString(" \"$@\"\n}\n")
}

// writeShForeignGuard abre el if que, si la variable de la carpeta apunta a
// otra cuenta, avisa por stderr y ejecuta sin el token (ni el heredado).
func writeShForeignGuard(b *strings.Builder, f Function) {
	cond := fmt.Sprintf("-n \"${%s-}\"", f.HomeVar)
	if h := f.mainHome(); h != "" {
		cond += fmt.Sprintf(" && \"${%s%%/}\" != %s", f.HomeVar, text.QuoteShAlways(h))
	}
	fmt.Fprintf(b, "  if [[ %s ]]; then\n", cond)
	fmt.Fprintf(b, "    printf '%%s\\n' %s >&2\n", text.QuoteShAlways(f.foreignNotice()))
	if f.TokenVar == "" {
		fmt.Fprintf(b, "    command %s \"$@\"\n", f.Bin)
		return
	}
	fmt.Fprintf(b, "    command env -u %s %s \"$@\"\n", f.TokenVar, f.Bin)
}
