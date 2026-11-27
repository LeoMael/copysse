package present

import (
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestHandoffKeepAuthAndMemoryText (B1, M1): con --keep-auth la vista
// previa lo marca como peligro y el resultado no dice «sin llave»; la
// memoria nueva sale como peligro; un traspaso Kept se ve en status.
func TestHandoffKeepAuthAndMemoryText(t *testing.T) {
	rec := domain.HandoffRecord{ID: "h-1", Server: "vps", RemoteAccount: "default", Kept: true}
	pv := &app.HandoffBackPreview{Record: rec, Server: domain.Server{Name: "vps"}, Clean: true, KeepAuth: true,
		Memory: &app.HandoffMemory{Dir: "/m", Lines: 2, Files: []string{"notas.md"}}}
	var danger []string
	for _, l := range HandoffBackPreview(pv) {
		if l.Kind == KindDanger {
			danger = append(danger, l.Text)
		}
	}
	if d := strings.Join(danger, "\n"); !strings.Contains(d, "llave de acceso se queda instalada") ||
		!strings.Contains(d, "2 líneas nuevas") || !strings.Contains(d, "notas.md") {
		t.Errorf("peligros de la vuelta:\n%s", d)
	}
	res := &app.HandoffBackResult{Record: rec, Cleaned: true, Preview: pv, Memory: domain.MemorySkipped}
	if s := handoffText(HandoffBackResult(res)); strings.Contains(s, "sin llave") || !strings.Contains(s, "copysse auth forget") ||
		!strings.Contains(s, "no se trajo") {
		t.Errorf("resultado con --keep-auth:\n%s", s)
	}
	ls := []app.HandoffLine{{Record: rec, Attach: []string{"ssh"}}}
	if s := handoffText(HandoffStatus(ls, rec.StartedAt)); !strings.Contains(s, "se quedó como estaba") {
		t.Errorf("status de un traspaso Kept:\n%s", s)
	}
}

// TestHandoffHeldAndHistoryText (M2, M5): lo que el servidor trajo y no se
// escribió aquí se nombra con su rama, la revisión es con git diff (no con
// git status, que no enseña lo ignorado) y la vista previa dice si va la
// historia de la rama.
func TestHandoffHeldAndHistoryText(t *testing.T) {
	id := "h-20261126-1000-ab12"
	res := &app.HandoffBackResult{Record: domain.HandoffRecord{ID: id}, Chat: app.ChatReplaced,
		Merge: domain.MergeResult{Applied: 2, Branch: "copysse/vuelta-" + id, Backup: "refs/copysse/antes-de-volver/" + id,
			Held: []string{"node_modules/.bin/jest", ".npmrc"}}}
	s := handoffText(HandoffBackResult(res))
	for _, want := range []string{"No se escribieron aquí", "node_modules/.bin/jest, .npmrc", "copysse/vuelta-" + id,
		"git diff copysse/antes-de-volver/" + id} {
		if !strings.Contains(s, want) {
			t.Errorf("falta %q en:\n%s", want, s)
		}
	}
	if strings.Contains(s, "git status") {
		t.Errorf("sigue mandando a git status:\n%s", s)
	}
	res.Merge.Held = nil
	if s := handoffText(HandoffBackResult(res)); strings.Contains(s, "No se escribieron") {
		t.Errorf("sin Held no hay aviso:\n%s", s)
	}
	pv := &app.HandoffPreview{Server: domain.Server{Name: "vps"}, Snapshot: domain.SnapshotGit, Changes: 1}
	if s := handoffText(HandoffPreview(pv)); !strings.Contains(s, "sin historia") || strings.Contains(s, "historia de la rama") {
		t.Errorf("sin --history:\n%s", s)
	}
	pv.History = true
	if s := handoffText(HandoffPreview(pv)); !strings.Contains(s, "la historia de la rama") {
		t.Errorf("con --history:\n%s", s)
	}
}
