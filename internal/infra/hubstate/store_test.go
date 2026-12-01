package hubstate

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestStore(t *testing.T) {
	ctx := context.Background()
	s := Store{Dir: t.TempDir()}
	if _, err := s.LoadKey(ctx, "vps", "personal"); !errors.Is(err, app.ErrNotConnected) {
		t.Fatalf("sin llave: %v", err)
	}
	if st, err := s.Load(ctx, "vps", "personal"); err != nil || st.Chats == nil || st.MaxRev != 0 {
		t.Fatalf("estado vacío: %+v %v", st, err)
	}
	if err := s.SaveKey(ctx, "vps", "personal", "AGE-SECRET-KEY-1X"); err != nil {
		t.Fatal(err)
	}
	if k, err := s.LoadKey(ctx, "vps", "personal"); err != nil || k != "AGE-SECRET-KEY-1X" {
		t.Fatalf("llave: %q %v", k, err)
	}
	p := filepath.Join(s.Dir, "vps", "personal.key")
	if fi, _ := os.Stat(p); runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos de la llave: %v", fi.Mode())
	}
	st := domain.SyncState{MaxRev: 4, Chats: map[string]*domain.SyncBase{"claude:x": {Rev: 2, LogSize: 3, LogSHA: "a"}}}
	if err := s.Save(ctx, "vps", "personal", st); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load(ctx, "vps", "personal")
	if err != nil || got.MaxRev != 4 || got.Chats["claude:x"].Rev != 2 {
		t.Fatalf("estado: %+v %v", got, err)
	}
	if sp, _ := s.KnownSpaces(ctx, "vps"); len(sp) != 1 || sp[0] != "personal" {
		t.Fatalf("espacios: %v", sp)
	}
	if n, err := s.RemoveServer(ctx, "vps"); err != nil || n != 1 {
		t.Fatalf("rm: %d %v", n, err)
	}
	if sp, _ := s.KnownSpaces(ctx, "vps"); len(sp) != 0 {
		t.Fatal("quedan llaves")
	}
	// Nombres que podrían salir de la carpeta.
	if s.SaveKey(ctx, "../x", "personal", "k") == nil || s.SaveKey(ctx, "vps", "../x", "k") == nil {
		t.Fatal("nombres no válidos")
	}
	if err := os.MkdirAll(filepath.Join(s.Dir, "vps"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.Dir, "vps", "personal.state.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Load(ctx, "vps", "personal"); err == nil {
		t.Fatal("estado dañado")
	}
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.LoadKey(cctx, "vps", "personal"); err == nil {
		t.Fatal("contexto cancelado")
	}
}

func TestLogStat(t *testing.T) {
	p := filepath.Join(t.TempDir(), "log")
	if err := os.WriteFile(p, []byte("abc"), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := Logs{}.LogStat(p)
	if err != nil || st.Size != 3 || st.SHA != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("%+v %v", st, err)
	}
	if _, err := (Logs{}).LogStat(p + "x"); err == nil {
		t.Fatal("no existe")
	}
}

func TestDefaultDir(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	if err := (Store{}).SaveKey(context.Background(), "vps", "personal", "k"); err != nil {
		t.Fatal(err)
	}
}

// TestOwnDevices: los nombres con los que este equipo se unió a sus grupos,
// sin repetir; lo dañado se salta.
func TestOwnDevices(t *testing.T) {
	ctx := context.Background()
	s := Store{Dir: t.TempDir()}
	if got := s.OwnDevices(); len(got) != 0 {
		t.Fatalf("%v", got)
	}
	for space, dev := range map[string]string{"acme": "fedora", "otro": "fedora", "tres": "DA-B6", "personal": ""} {
		st := domain.SyncState{}
		if dev != "" {
			st.Team = &domain.TeamConsent{Member: domain.Member{Name: "mael", Device: dev}}
		}
		if err := s.Save(ctx, "vps", space, st); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(s.Dir, "vps", "roto.state.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := s.OwnDevices(); len(got) != 2 {
		t.Fatalf("%v", got)
	}
}

// Dos copysse a la vez: abrir un espacio en uno no pisa la base que el otro
// acaba de anotar.
func TestUpdate(t *testing.T) {
	ctx := context.Background()
	s := Store{Dir: t.TempDir()}
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Go(func() {
			if err := s.Update(ctx, "vps", "personal", func(st *domain.SyncState) {
				st.Chats[strconv.Itoa(i)] = &domain.SyncBase{Rev: i}
				st.MaxRev = max(st.MaxRev, i)
			}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	st, err := s.Load(ctx, "vps", "personal")
	if err != nil || len(st.Chats) != 16 || st.MaxRev != 15 {
		t.Fatalf("%d %+v %v", len(st.Chats), st, err)
	}
	if err := s.Update(ctx, "../x", "personal", func(*domain.SyncState) {}); err == nil {
		t.Error("servidor no válido")
	}
}
