package shell

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// shRunner ejecuta las funciones generadas con zsh o bash de verdad.
type shRunner struct {
	t         *testing.T
	name      string
	file      string
	home, bin string
	inherited string   // CLAUDE_CODE_OAUTH_TOKEN exportado antes de llamar
	env       []string // variables extra exportadas antes de llamar
}

func shells(t *testing.T, home string) []*shRunner {
	t.Helper()
	var res []*shRunner
	for _, sh := range []string{"zsh", "bash"} {
		if _, err := exec.LookPath(sh); err == nil {
			f, _ := ShellFile(sh)
			res = append(res, &shRunner{t: t, name: sh, file: f, home: home, bin: filepath.Join(home, "bin")})
		}
	}
	if len(res) == 0 {
		t.Skip("no hay bash ni zsh")
	}
	return res
}

func (r *shRunner) run(script string) string {
	r.t.Helper()
	if out, err := exec.Command(r.name, "-n", r.file).CombinedOutput(); err != nil {
		r.t.Fatalf("%s -n: %v %s", r.name, err, out)
	}
	args := []string{"-c", ". " + text.QuoteShAlways(r.file) + "; " + script}
	if r.name == "zsh" {
		args = append([]string{"-f"}, args...)
	}
	cmd := exec.Command(r.name, args...)
	cmd.Env = []string{"HOME=" + r.home, "PATH=" + r.bin + ":/usr/bin:/bin"}
	if r.inherited != "" {
		cmd.Env = append(cmd.Env, "CLAUDE_CODE_OAUTH_TOKEN="+r.inherited)
	}
	cmd.Env = append(cmd.Env, r.env...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		r.t.Fatalf("%s: %v\n%s", r.name, err, out.String())
	}
	return out.String()
}

// fakeBin crea un ejecutable que imprime su entorno y argumentos.
func fakeBin(t *testing.T, dir, name string, vars ...string) {
	t.Helper()
	os.MkdirAll(dir, 0o755)
	s := "#!/bin/sh\n"
	for _, v := range vars {
		s += "echo \"" + v + "=${" + v + "-<unset>}\"\n"
	}
	s += "for a in \"$@\"; do echo \"ARG=$a\"; done\n"
	os.WriteFile(filepath.Join(dir, name), []byte(s), 0o755)
}

func TestRegenerateAndUpToDate(t *testing.T) {
	home := sandbox(t)
	accs := registry(home)
	in := newIntegration()
	ctx := context.Background()
	paths, err := in.Regenerate(ctx, accs)
	if err != nil || len(paths) != len(Shells) {
		t.Fatalf("%v %v", paths, err)
	}
	for _, p := range paths {
		fi, err := os.Stat(p)
		if err != nil || (runtime.GOOS != "windows" && fi.Mode().Perm() != 0o644) {
			t.Fatalf("%s: %v %v", p, fi, err)
		}
	}
	if di, _ := os.Stat(filepath.Dir(paths[0])); runtime.GOOS != "windows" && di.Mode().Perm() != 0o700 {
		t.Errorf("carpeta: %v", di.Mode())
	}
	if ok, err := in.UpToDate(ctx, accs); !ok || err != nil {
		t.Fatalf("UpToDate: %v %v", ok, err)
	}
	bad := append(append([]domain.Account(nil), accs...), claudeAcc("x", "/x", "x;y", ""))
	if _, err := in.Regenerate(ctx, bad); err == nil {
		t.Fatal("cuenta inválida aceptada")
	}
	if ok, _ := in.UpToDate(ctx, accs); !ok {
		t.Fatal("Regenerate con error no debe escribir nada")
	}
	setDefaultMode(accs, domain.AuthToken)
	if ok, _ := in.UpToDate(ctx, accs); ok {
		t.Fatal("con la principal en modo token no está al día")
	}
}

func TestGenerateAndRun(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("funciones zsh/bash")
	}
	home := sandbox(t)
	accs := registry(home)
	setDefaultMode(accs, domain.AuthToken)
	if _, err := newIntegration().Regenerate(context.Background(), accs); err != nil {
		t.Fatal(err)
	}
	fakeBin(t, filepath.Join(home, "bin"), "claude", "CLAUDE_CONFIG_DIR", "CLAUDE_CODE_OAUTH_TOKEN")
	tokDir := filepath.Join(home, ".config", "copysse", "tokens")
	dir2 := "CLAUDE_CONFIG_DIR=" + home + "/.claude-cuenta2\n"
	for _, sh := range shells(t, home) {
		t.Run(sh.name, func(t *testing.T) {
			sh.t = t
			os.RemoveAll(tokDir)
			sh.inherited = ""
			expect(t, sh.run(`claude2 uno "dos tres"; echo "DESPUES=${CLAUDE_CONFIG_DIR-<unset>}"`),
				dir2+"CLAUDE_CODE_OAUTH_TOKEN=<unset>\nARG=uno\nARG=dos tres\nDESPUES=<unset>\n")
			// Un token del entorno no se hereda en una cuenta sin token propio.
			sh.inherited = "sk-heredado"
			expect(t, sh.run(`claude2 a; echo "DESPUES=${CLAUDE_CODE_OAUTH_TOKEN-<unset>}"`),
				dir2+"CLAUDE_CODE_OAUTH_TOKEN=<unset>\nARG=a\nDESPUES=sk-heredado\n")
			// La principal en modo token sin archivo: tampoco, y sin recursión.
			expect(t, sh.run(`claude z`), "CLAUDE_CONFIG_DIR=<unset>\nCLAUDE_CODE_OAUTH_TOKEN=<unset>\nARG=z\n")
			sh.inherited = ""
			if out := sh.run(`claude-rara`); !strings.Contains(out, "CLAUDE_CONFIG_DIR="+home+"/con espacio/it's\n") {
				t.Fatalf("ruta rara: %s", out)
			}
			// Con token (instalado después de generar: no hace falta regenerar).
			os.MkdirAll(tokDir, 0o700)
			os.WriteFile(filepath.Join(tokDir, "claude-cuenta2"), []byte("sk-tok-2\n"), 0o600)
			os.WriteFile(filepath.Join(tokDir, "claude-default"), []byte("sk-tok-d\n"), 0o600)
			expect(t, sh.run(`claude2 x; echo "DESPUES=${CLAUDE_CODE_OAUTH_TOKEN-<unset>}"`),
				dir2+"CLAUDE_CODE_OAUTH_TOKEN=sk-tok-2\nARG=x\nDESPUES=<unset>\n")
			expect(t, sh.run(`claude y`), "CLAUDE_CONFIG_DIR=<unset>\nCLAUDE_CODE_OAUTH_TOKEN=sk-tok-d\nARG=y\n")
			// Token vacío: como si no hubiera.
			os.WriteFile(filepath.Join(tokDir, "claude-cuenta2"), nil, 0o600)
			if out := sh.run(`claude2`); !strings.Contains(out, "CLAUDE_CODE_OAUTH_TOKEN=<unset>") {
				t.Fatalf("token vacío: %s", out)
			}
		})
	}
}

// La principal en modo token no pasa su token si CLAUDE_CONFIG_DIR (exportado
// por el usuario) apunta a otra cuenta: esa cuenta se abriría con la sesión
// de la principal. Avisa en una línea por stderr y quita también el heredado.
func TestGenerateAndRunForeignConfigDir(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("funciones zsh/bash")
	}
	home := sandbox(t)
	accs := registry(home)
	setDefaultMode(accs, domain.AuthToken)
	if _, err := newIntegration().Regenerate(context.Background(), accs); err != nil {
		t.Fatal(err)
	}
	fakeBin(t, filepath.Join(home, "bin"), "claude", "CLAUDE_CONFIG_DIR", "CLAUDE_CODE_OAUTH_TOKEN")
	tokDir := filepath.Join(home, ".config", "copysse", "tokens")
	os.MkdirAll(tokDir, 0o700)
	os.WriteFile(filepath.Join(tokDir, "claude-default"), []byte("sk-tok-d\n"), 0o600)
	work := filepath.Join(home, ".claude-work")
	notice := "copysse: CLAUDE_CONFIG_DIR apunta a otra cuenta; claude se abre sin el token de la cuenta principal.\n"
	for _, sh := range shells(t, home) {
		t.Run(sh.name, func(t *testing.T) {
			sh.t = t
			sh.env = []string{"CLAUDE_CONFIG_DIR=" + work}
			sh.inherited = "sk-heredado"
			expect(t, sh.run(`claude a; echo "DESPUES=${CLAUDE_CODE_OAUTH_TOKEN-<unset>}"`),
				notice+"CLAUDE_CONFIG_DIR="+work+"\nCLAUDE_CODE_OAUTH_TOKEN=<unset>\nARG=a\nDESPUES=sk-heredado\n")
			sh.inherited = ""
			// La carpeta principal (con o sin barra final) sí lleva el token.
			main := filepath.Join(home, ".claude")
			for _, d := range []string{main, main + "/"} {
				sh.env = []string{"CLAUDE_CONFIG_DIR=" + d}
				expect(t, sh.run(`claude b`), "CLAUDE_CONFIG_DIR="+d+"\nCLAUDE_CODE_OAUTH_TOKEN=sk-tok-d\nARG=b\n")
			}
			// Definida pero vacía: Claude usa la principal.
			sh.env = []string{"CLAUDE_CONFIG_DIR="}
			expect(t, sh.run(`claude c`), "CLAUDE_CONFIG_DIR=\nCLAUDE_CODE_OAUTH_TOKEN=sk-tok-d\nARG=c\n")
			// Una cuenta extra fija su carpeta: el CLAUDE_CONFIG_DIR heredado no importa.
			sh.env = []string{"CLAUDE_CONFIG_DIR=" + work}
			if out := sh.run(`claude2 d`); strings.Contains(out, "copysse:") ||
				!strings.Contains(out, "CLAUDE_CONFIG_DIR="+home+"/.claude-cuenta2\n") {
				t.Fatalf("claude2: %s", out)
			}
			sh.env = nil
		})
	}
}

// Una cuenta de Codex abre codex con su CODEX_HOME y no toca el token de Claude.
func TestGenerateAndRunCodex(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("funciones zsh/bash")
	}
	home := sandbox(t)
	cx := filepath.Join(home, "codex it's")
	accs := append(registry(home), domain.Account{Tool: domain.ToolCodex, Name: "trabajo", Home: cx})
	if _, err := newIntegration().Regenerate(context.Background(), accs); err != nil {
		t.Fatal(err)
	}
	fakeBin(t, filepath.Join(home, "bin"), "codex", "CODEX_HOME", "CLAUDE_CODE_OAUTH_TOKEN")
	for _, sh := range shells(t, home) {
		t.Run(sh.name, func(t *testing.T) {
			sh.t = t
			sh.inherited = "sk-heredado"
			expect(t, sh.run(`codex-trabajo a "b c"; echo "DESPUES=${CODEX_HOME-<unset>}"`),
				"CODEX_HOME="+cx+"\nCLAUDE_CODE_OAUTH_TOKEN=sk-heredado\nARG=a\nARG=b c\nDESPUES=<unset>\n")
		})
	}
}

func expect(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("salida:\n%s\nesperaba:\n%s", got, want)
	}
}
