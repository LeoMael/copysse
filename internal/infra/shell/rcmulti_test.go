package shell

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// winIntegration es una Integration que se comporta como en Windows (con
// Documentos en el HOME del sandbox) y con las ediciones de PowerShell que
// diga lookPath.
func winIntegration(lookPath func(string) (string, error)) *Integration {
	in := newIntegration()
	in.goos, in.lookPath = "windows", lookPath
	return in
}

func bothEditions(f string) (string, error) { return "/x/" + f, nil }

type policyFake struct{ p string }

func (f policyFake) ExecutionPolicy(context.Context) (string, error) { return f.p, nil }
func (policyFake) AllowLocalScripts(context.Context) error           { return nil }

// En Windows la línea va al profile.ps1 de las dos ediciones; Installed solo
// es true si la cargan las presentes y la directiva lo permite.
func TestWindowsBothEditions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("en Windows la carpeta Documentos real depende del equipo")
	}
	home := sandbox(t)
	docs := filepath.Join(home, "Documents")
	ps7, ps5 := filepath.Join(docs, "PowerShell", "profile.ps1"), filepath.Join(docs, "WindowsPowerShell", "profile.ps1")
	in := winIntegration(bothEditions)
	ctx := context.Background()
	rc, err := in.DefaultRC()
	if err != nil || rc != ps7 {
		t.Fatalf("DefaultRC: %s %v", rc, err)
	}
	if ok, _ := in.Installed(ctx); ok {
		t.Fatal("instalado sin perfiles")
	}
	p, err := in.PlanRC(ctx, rc)
	if err != nil || p.Current || len(p.Files) != 2 || p.Files[0] != ps7 || p.Files[1] != ps5 || p.Shell != PowerShell {
		t.Fatalf("plan: %+v %v", p, err)
	}
	res, err := in.ApplyRC(ctx, p)
	if err != nil || !res.Changed {
		t.Fatalf("ApplyRC: %+v %v", res, err)
	}
	for _, f := range []string{ps7, ps5} {
		if b, err := os.ReadFile(f); err != nil || !strings.Contains(string(b), Marker) {
			t.Errorf("%s: %q %v", f, b, err)
		}
	}
	if ok, _ := in.Installed(ctx); !ok {
		t.Error("no instalado tras escribir los dos perfiles")
	}
	if p, _ := in.PlanRC(ctx, rc); !p.Current || len(p.Files) != 0 {
		t.Errorf("segunda vez: %+v", p)
	}
	// La directiva Restricted impide el perfil: no está instalado de verdad.
	in.Policy = policyFake{"Restricted"}
	if ok, _ := in.Installed(ctx); ok {
		t.Error("instalado con la directiva Restricted")
	}
	in.Policy = policyFake{"RemoteSigned"}
	if ok, _ := in.Installed(ctx); !ok {
		t.Error("no instalado con RemoteSigned")
	}
}

// Solo con Windows PowerShell 5.1 basta con que la cargue esa edición, y
// vale el perfil antiguo (Microsoft.PowerShell_profile.ps1).
func TestWindowsOnly51AndOldProfile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("en Windows la carpeta Documentos real depende del equipo")
	}
	home := sandbox(t)
	only := func(f string) (string, error) {
		if f == "powershell" {
			return "/x/powershell", nil
		}
		return "", errors.New("no")
	}
	in := winIntegration(only)
	old := filepath.Join(home, "Documents", "WindowsPowerShell", psCurrentHost)
	op, err := PlanRC(old)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyRC(op); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if ok, _ := in.Installed(ctx); !ok {
		t.Error("la línea en el perfil antiguo de 5.1 no cuenta")
	}
	rc, _ := in.DefaultRC()
	p, err := in.PlanRC(ctx, rc)
	if err != nil || !p.Current {
		t.Errorf("plan con 5.1 ya cargada: %+v %v", p, err)
	}
	// Un --rc explícito sigue siendo solo ese archivo.
	other := filepath.Join(home, "otro.ps1")
	if p, _ := in.PlanRC(ctx, other); len(p.Files) != 0 || p.RC != other {
		t.Errorf("rc explícito: %+v", p)
	}
}

// ShadowWarning no cuenta los lanzadores de copysse como programas tapados.
func TestShadowWarningIgnoresOwnLaunchers(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	if err := os.WriteFile(filepath.Join(dir, "claude2"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	in := newIntegration()
	if in.ShadowWarning("claude2") == "" {
		t.Fatal("sin OwnLauncher debería avisar")
	}
	in.OwnLauncher = func(p string) bool { return p == filepath.Join(dir, "claude2") }
	if w := in.ShadowWarning("claude2"); w != "" {
		t.Errorf("avisó de su propio lanzador: %s", w)
	}
}
