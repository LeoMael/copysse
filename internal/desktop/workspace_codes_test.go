package desktop

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
)

// TestWorkspaceCodes: el código de emparejar llega solo en secretCode; el de
// recuperación, solo al archivo.
func TestWorkspaceCodes(t *testing.T) {
	const pair, rec = "7K3Q-9VXM-2TAB", "7K3Q9VXM2TAB7K3Q9VXM2TABZZ"
	h := newHarness(t)
	h.ws.pair = func(r app.WorkspacePairRequest) (*app.WorkspacePairResult, error) {
		return &app.WorkspacePairResult{Server: r.Server, Name: r.Name, Code: pair}, nil
	}
	if _, err := h.api.StartWorkspacePair("vps", "trabajo"); err != nil {
		t.Fatal(err)
	}
	done := h.ev.next(t, EventDone).payload.(DoneEvent)
	if done.SecretCode != pair || strings.Contains(jsonOf(t, done.Lines), pair) || strings.Contains(jsonOf(t, done.Lines), "copysse space") {
		t.Fatalf("emparejar: %+v", done)
	}

	h.ws.open = func(ctx context.Context, r app.WorkspaceOpenRequest) (*app.WorkspaceResult, error) {
		if p, err := h.phrases.Passphrase(ctx, app.PassPair, false); err != nil || p != pair || !r.Code {
			t.Errorf("abrir con código: %q %v %+v", p, err, r)
		}
		return &app.WorkspaceResult{Server: r.Server, Name: r.Name, Encrypted: true, Opened: true}, nil
	}
	if _, err := h.api.StartWorkspaceOpenCode("vps", "trabajo", "mal"); err == nil {
		t.Error("un código mal escrito no empieza nada")
	}
	if _, err := h.api.StartWorkspaceOpenCode("vps", "trabajo", pair); err != nil {
		t.Fatal(err)
	}
	if done := h.ev.next(t, EventDone).payload.(DoneEvent); done.SecretCode != "" || strings.Contains(jsonOf(t, done), pair) {
		t.Fatalf("abrir: %+v", done)
	}

	path := filepath.Join(t.TempDir(), "recuperacion.txt")
	h.ws.make = func(_ context.Context, r app.WorkspaceNewRequest, _ app.Confirmer) (*app.WorkspaceResult, error) {
		if err := r.Recovery(rec); err != nil {
			return nil, err
		}
		return &app.WorkspaceResult{Server: r.Server, Name: r.Name, Encrypted: r.Encrypted, Created: true}, nil
	}
	if _, err := h.api.StartWorkspaceNewRecovery("vps", "trabajo", path); err != nil {
		t.Fatal(err)
	}
	if done := h.ev.next(t, EventDone).payload.(DoneEvent); strings.Contains(jsonOf(t, done), rec) || !strings.Contains(jsonOf(t, done), "recuperacion.txt") {
		t.Fatalf("recuperación: %+v", done)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != rec+"\n" {
		t.Fatalf("archivo: %q %v", b, err)
	}
	if _, err := h.api.StartWorkspaceNewRecovery("vps", "otro", path); err == nil {
		t.Error("nunca pisa un archivo")
	}
}
