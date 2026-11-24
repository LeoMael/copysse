package shell

import (
	"fmt"
	"strings"

	"copysse/internal/infra/text"
)

// renderPS genera shell.ps1. Cada función:
//   - fija la variable de la carpeta solo si la cuenta lo necesita (setsHomePS);
//   - si la herramienta usa token, lo lee en cada llamada; si el archivo no
//     existe o está vacío, quita el heredado (sería el de otra cuenta);
//   - llama al ejecutable real (Get-Command -CommandType Application: nunca a
//     una función, así que no hay recursión aunque se llame igual);
//   - restaura en finally los valores anteriores (también con Ctrl+C).
func renderPS(fns []Function) string {
	var b strings.Builder
	b.WriteString("# shell.ps1: generado por copysse, no editar.\n")
	b.WriteString("# Se regenera con `copysse shell-init` y con `copysse account add/remove/use`.\n")
	b.WriteString("# Se carga desde $PROFILE (copysse shell-init --install).\n")
	b.WriteString("# El token de copysse (si existe) se lee en cada llamada y solo va al entorno de su herramienta.\n")
	b.WriteString("# Sin token propio se quita el token heredado (sería el de otra cuenta).\n")
	b.WriteString("# La principal (o la cuenta activa) no pasa su token si la variable de su carpeta apunta a otra cuenta.\n")
	b.WriteString("# Se ejecuta la herramienta del PATH, nunca estas funciones (no hay recursión), y el\n")
	b.WriteString("# entorno anterior se restaura al terminar.\n")
	for _, f := range fns {
		writePSFunction(&b, f)
	}
	return b.String()
}

func writePSFunction(b *strings.Builder, f Function) {
	if len(f.Launch.Args)+len(f.Launch.Env)+len(f.Launch.Unset) > 0 {
		writeConfiguredPS(b, f)
		return
	}
	setDir := f.setsHomePS()
	b.WriteString(accountComment(f))
	fmt.Fprintf(b, "function %s {\n", f.Command)
	if f.TokenVar != "" {
		fmt.Fprintf(b, "  $copysseTokFile = %s\n", text.QuotePS(f.TokenFile))
	}
	if setDir {
		fmt.Fprintf(b, "  $copysseOldDir = $env:%s\n", f.HomeVar)
	}
	if f.TokenVar != "" {
		fmt.Fprintf(b, "  $copysseOldTok = $env:%s\n", f.TokenVar)
	}
	b.WriteString("  try {\n")
	if f.Active {
		writePSActive(b, f)
	} else if setDir {
		fmt.Fprintf(b, "    $env:%s = %s\n", f.HomeVar, text.QuotePS(f.Home))
	}
	writePSToken(b, f)
	writePSRun(b, f)
	b.WriteString("  } finally {\n")
	if setDir {
		fmt.Fprintf(b, "    $env:%s = $copysseOldDir\n", f.HomeVar)
	}
	if f.TokenVar != "" {
		fmt.Fprintf(b, "    $env:%s = $copysseOldTok\n", f.TokenVar)
	}
	b.WriteString("  }\n")
	b.WriteString("}\n")
}

func writeConfiguredPS(b *strings.Builder, f Function) {
	b.WriteString(accountComment(f))
	fmt.Fprintf(b, "function %s {\n", f.Command)
	if f.Active {
		fmt.Fprintf(b, "  if ($env:%s -and $env:%s.TrimEnd([char[]]@('/', '\\')) -ne %s) { throw 'copysse: quita %s del entorno antes de usar la cuenta activa.' }\n", f.HomeVar, f.HomeVar, text.QuotePS(f.mainHome()), f.HomeVar)
	}
	env := append([]string{f.HomeVar + "=" + f.Home}, f.Launch.Env...)
	keys := append([]string{}, f.Launch.Unset...)
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		keys = append(keys, k)
	}
	b.WriteString("  $copysseOldEnv = @{}\n")
	for _, k := range keys {
		fmt.Fprintf(b, "  $copysseOldEnv[%s] = [Environment]::GetEnvironmentVariable(%s, 'Process')\n", text.QuotePS(k), text.QuotePS(k))
	}
	b.WriteString("  try {\n")
	for _, k := range f.Launch.Unset {
		fmt.Fprintf(b, "    [Environment]::SetEnvironmentVariable(%s, $null, 'Process')\n", text.QuotePS(k))
	}
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		fmt.Fprintf(b, "    [Environment]::SetEnvironmentVariable(%s, %s, 'Process')\n", text.QuotePS(k), text.QuotePS(v))
	}
	fmt.Fprintf(b, "    $copysseBin = Get-Command -Name %s -CommandType Application -ErrorAction Stop | %s | Select-Object -First 1\n", f.Bin, psExeFilter)
	b.WriteString("    $copysseExe = $copysseBin.Source\n    & $copysseExe")
	for _, arg := range f.Launch.Args {
		fmt.Fprintf(b, " %s", text.QuotePS(arg))
	}
	b.WriteString(" @args\n  } finally {\n    foreach ($k in $copysseOldEnv.Keys) { [Environment]::SetEnvironmentVariable($k, $copysseOldEnv[$k], 'Process') }\n  }\n}\n")
}

// writePSActive, en la función de la cuenta activa, fija su carpeta salvo
// que la variable ya apunte a otra (entonces avisa y la respeta, sin token).
// Deja $copysseUseTok a $false si no hay que leer el token.
func writePSActive(b *strings.Builder, f Function) {
	b.WriteString("    $copysseUseTok = $true\n")
	cond := fmt.Sprintf("$env:%s -and $env:%s.TrimEnd([char[]]@('/', '\\')) -ne %s", f.HomeVar, f.HomeVar, text.QuotePS(f.mainHome()))
	fmt.Fprintf(b, "    if (%s) {\n", cond)
	fmt.Fprintf(b, "      [Console]::Error.WriteLine(%s)\n", text.QuotePS(f.foreignNotice()))
	b.WriteString("      $copysseUseTok = $false\n")
	b.WriteString("    } else {\n")
	fmt.Fprintf(b, "      $env:%s = %s\n", f.HomeVar, text.QuotePS(f.Home))
	b.WriteString("    }\n")
}

// writePSToken lee el token en cada llamada o quita el heredado.
func writePSToken(b *strings.Builder, f Function) {
	if f.TokenVar == "" {
		return
	}
	if f.Active {
		b.WriteString("    $copysseTok = ''\n")
		b.WriteString("    if ($copysseUseTok -and (Test-Path -LiteralPath $copysseTokFile -PathType Leaf)) {\n")
		b.WriteString("      $copysseTok = [System.IO.File]::ReadAllText($copysseTokFile).Trim()\n")
		b.WriteString("    }\n")
		writePSTokenSet(b, f)
		return
	}
	b.WriteString("    $copysseTok = ''\n")
	if f.guardsForeignHome(f.setsHomePS()) {
		writePSForeignGuard(b, f)
		b.WriteString("    } elseif (Test-Path -LiteralPath $copysseTokFile -PathType Leaf) {\n")
	} else {
		b.WriteString("    if (Test-Path -LiteralPath $copysseTokFile -PathType Leaf) {\n")
	}
	b.WriteString("      $copysseTok = [System.IO.File]::ReadAllText($copysseTokFile).Trim()\n")
	b.WriteString("    }\n")
	writePSTokenSet(b, f)
}

// writePSTokenSet pone el token leído o quita el heredado.
func writePSTokenSet(b *strings.Builder, f Function) {
	b.WriteString("    if ($copysseTok) {\n")
	fmt.Fprintf(b, "      $env:%s = $copysseTok\n", f.TokenVar)
	b.WriteString("    } else {\n")
	fmt.Fprintf(b, "      Remove-Item -LiteralPath Env:%s -ErrorAction SilentlyContinue\n", f.TokenVar)
	b.WriteString("    }\n")
}

// psExeFilter, en Windows, deja solo los ejecutables que Windows sabe
// lanzar (.exe, .cmd, .bat, .com): Get-Command también devuelve, como
// Application, archivos sin extensión (el script sh que instala npm junto a
// claude.cmd) que no se pueden ejecutar. Fuera de Windows no filtra.
const psExeFilter = "Where-Object { $env:OS -ne 'Windows_NT' -or @('.exe', '.cmd', '.bat', '.com') -contains $_.Extension }"

// writePSRun busca el ejecutable real en el PATH y lo ejecuta.
func writePSRun(b *strings.Builder, f Function) {
	fmt.Fprintf(b, "    $copysseBin = Get-Command -Name %s -CommandType Application -ErrorAction SilentlyContinue | %s | Select-Object -First 1\n", f.Bin, psExeFilter)
	fmt.Fprintf(b, "    if (-not $copysseBin) { throw 'copysse: no encontré %s en el PATH' }\n", f.Bin)
	b.WriteString("    $copysseExe = $copysseBin.Source\n")
	b.WriteString("    & $copysseExe @args\n")
}

// writePSForeignGuard abre el if que, si la variable de la carpeta apunta a
// otra cuenta, avisa por stderr y deja $copysseTok vacío (así se quita
// también el heredado).
func writePSForeignGuard(b *strings.Builder, f Function) {
	cond := "$env:" + f.HomeVar
	if h := f.mainHome(); h != "" {
		cond += fmt.Sprintf(" -and $env:%s.TrimEnd([char[]]@('/', '\\')) -ne %s", f.HomeVar, text.QuotePS(h))
	}
	fmt.Fprintf(b, "    if (%s) {\n", cond)
	fmt.Fprintf(b, "      [Console]::Error.WriteLine(%s)\n", text.QuotePS(f.foreignNotice()))
}
