package hubstate

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"copysse/internal/domain"
)

func TestWorkspaceMemo(t *testing.T) {
	ctx, s := context.Background(), Store{Dir: t.TempDir()}
	if m, err := s.LoadMemo(ctx, "vps"); err != nil || m.Last != "" || m.Known == nil {
		t.Fatalf("vacío: %+v %v", m, err)
	}
	if err := s.UpdateMemo(ctx, "vps", func(m *domain.WorkspaceMemo) {
		m.Last, m.Known["notas"] = "notas", domain.WorkspaceSeen{PlainOK: true}
	}); err != nil {
		t.Fatal(err)
	}
	if m, err := s.LoadMemo(ctx, "vps"); err != nil || m.Last != "notas" || !m.Known["notas"].PlainOK {
		t.Fatalf("guardado: %+v %v", m, err)
	}
	if err := s.SaveKey(ctx, "vps", "notas", "llave"); err != nil {
		t.Fatal(err)
	}
	if known, err := s.KnownSpaces(ctx, "vps"); err != nil || len(known) != 1 {
		t.Fatalf("workspaces.json no es un espacio con llave: %v %v", known, err)
	}
	if err := s.SaveKey(ctx, "vps", domain.LooseSpace, "x"); err == nil {
		t.Error("lo suelto no tiene llave")
	}
	for i, want := range []bool{true, false} {
		if had, err := s.ForgetSpace(ctx, "vps", "notas"); err != nil || had != want {
			t.Fatalf("olvidar %d: %v %v", i, had, err)
		}
	}
	if err := os.WriteFile(filepath.Join(s.Dir, "vps", memoFile), []byte("{roto"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadMemo(ctx, "vps"); err == nil {
		t.Error("dañado tiene que ser un error: ahí está si se vio cifrado")
	}
}
