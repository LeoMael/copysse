package installer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"copysse/internal/fsplan"
)

func sandbox(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "state"))
	return home
}

func write(t *testing.T, p, s string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
		t.Fatal(err)
	}
}

func backups(t *testing.T, home string) []string {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(home, "state", "copysse", "backups", "*"))
	return m
}

func TestApplyFillsBackupRoot(t *testing.T) {
	home := sandbox(t)
	src, dst := filepath.Join(home, "src"), filepath.Join(home, "dst")
	write(t, src, "nuevo")
	plan := fsplan.Plan{Ops: []fsplan.Op{fsplan.Put{Dst: dst, Src: src, Policy: fsplan.Replace}}}
	ctx := context.Background()

	// Sin nada que respaldar: la carpeta creada se borra.
	res, err := Installer{}.Apply(ctx, plan, fsplan.ApplyOptions{})
	if err != nil || len(res.Written) != 1 || res.BackupDir != "" {
		t.Fatalf("primera: %+v %v", res, err)
	}
	if b := backups(t, home); len(b) != 0 {
		t.Fatalf("quedó una carpeta de respaldo vacía: %v", b)
	}

	// Con algo que respaldar: queda en una carpeta nueva de copysse.
	write(t, src, "otro")
	res, err = Installer{}.Apply(ctx, plan, fsplan.ApplyOptions{})
	if err != nil || len(res.MovedToBackup) != 1 {
		t.Fatalf("segunda: %+v %v", res, err)
	}
	b := backups(t, home)
	if len(b) != 1 || res.BackupDir != b[0] {
		t.Fatalf("respaldo: %v / %s", b, res.BackupDir)
	}

	// Simulacro: no crea nada y muestra la carpeta de respaldos.
	write(t, src, "tercero")
	res, err = Installer{}.Apply(ctx, plan, fsplan.ApplyOptions{DryRun: true})
	if err != nil || res.BackupDir != filepath.Join(home, "state", "copysse", "backups") {
		t.Fatalf("simulacro: %+v %v", res, err)
	}
	if len(backups(t, home)) != 1 {
		t.Fatal("el simulacro creó un respaldo")
	}

	// BackupRoot explícito: se respeta.
	mine := filepath.Join(home, "mio")
	res, err = Installer{}.Apply(ctx, plan, fsplan.ApplyOptions{BackupRoot: mine})
	if err != nil || res.BackupDir != mine {
		t.Fatalf("explícito: %+v %v", res, err)
	}
}

func TestApplyBackupDirError(t *testing.T) {
	boom := errors.New("boom")
	in := Installer{NewBackupDir: func() (string, error) { return "", boom }}
	if _, err := in.Apply(context.Background(), fsplan.Plan{}, fsplan.ApplyOptions{}); !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	in = Installer{BackupsDir: func() (string, error) { return "", boom }}
	if _, err := in.Apply(context.Background(), fsplan.Plan{}, fsplan.ApplyOptions{DryRun: true}); !errors.Is(err, boom) {
		t.Fatalf("simulacro: err = %v", err)
	}
}
