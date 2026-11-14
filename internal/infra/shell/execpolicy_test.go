//go:build !windows

package shell

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakePowerShell responde a Get-ExecutionPolicy con lo que haya en state y
// Set-ExecutionPolicy lo cambia; anota los argumentos.
const fakePowerShell = `#!/bin/sh
d=$(dirname "$0")
echo "$@" >> "$d/args"
case "$4" in
  Get-ExecutionPolicy) cat "$d/state" ;;
  Set-ExecutionPolicy*) printf 'RemoteSigned\n' > "$d/state" ;;
esac
`

func TestExecPolicy(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "powershell.exe")
	if err := os.WriteFile(bin, []byte(fakePowerShell), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "state"), []byte("Restricted\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := ExecPolicy{Bin: bin}
	ctx := context.Background()
	if got, err := p.ExecutionPolicy(ctx); err != nil || got != "Restricted" {
		t.Fatalf("Get: %q %v", got, err)
	}
	if err := p.AllowLocalScripts(ctx); err != nil {
		t.Fatal(err)
	}
	if got, _ := p.ExecutionPolicy(ctx); got != "RemoteSigned" {
		t.Errorf("tras Set: %q", got)
	}
	args, _ := os.ReadFile(filepath.Join(dir, "args"))
	for _, l := range strings.Split(strings.TrimSpace(string(args)), "\n") {
		if !strings.HasPrefix(l, "-NoProfile -NonInteractive -Command ") {
			t.Errorf("sin -NoProfile: %s", l)
		}
	}
	if !strings.Contains(string(args), "Set-ExecutionPolicy -Scope CurrentUser -ExecutionPolicy RemoteSigned -Force") {
		t.Errorf("argumentos: %s", args)
	}
	// Una directiva de grupo que no deja cambiarla es un error.
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho AllSigned\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := p.AllowLocalScripts(ctx); err == nil || !strings.Contains(err.Error(), "AllSigned") {
		t.Errorf("directiva de grupo: %v", err)
	}
	if _, err := (ExecPolicy{Bin: filepath.Join(dir, "no-existe")}).ExecutionPolicy(ctx); err == nil {
		t.Error("sin powershell")
	}
}
