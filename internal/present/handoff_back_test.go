package present

import (
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestHandoffBackReviewText (N-1, N-4, N-2, R2-2 y R2-7 de las revisiones
// de la fase 3): con git, la revisión es `git diff --stat L W` de esta
// vuelta y lo sensible se nombra en su referencia; con rsync, lo retenido
// se nombra con su carpeta, que hay que borrar a mano.
func TestHandoffBackReviewText(t *testing.T) {
	id := "h-20261126-1000-ab12"
	res := &app.HandoffBackResult{Record: domain.HandoffRecord{ID: id}, Chat: app.ChatReplaced,
		Merge: domain.MergeResult{Applied: 2, Branch: "copysse/vuelta-" + id, Backup: "refs/copysse/antes-de-volver/" + id + "/2",
			Written: "refs/copysse/escrito/" + id + "/2", Held: []string{".vscode/.gitignore"}}}
	s := handoffText(HandoffBackResult(res))
	for _, want := range []string{"git diff --stat copysse/antes-de-volver/" + id + "/2 copysse/escrito/" + id + "/2",
		".gitignore", "solo están en la rama copysse/vuelta-" + id} {
		if !strings.Contains(s, want) {
			t.Errorf("falta %q en:\n%s", want, s)
		}
	}
	res.Merge.Held, res.Merge.SensitiveRef = []string{".env.production", "node_modules/x.js"}, "refs/copysse/sensibles/"+id
	if s := handoffText(HandoffBackResult(res)); !strings.Contains(s, "secretos, solo en refs/copysse/sensibles/"+id) {
		t.Errorf("git con sensibles (R2-2):\n%s", s)
	}
	res.Merge = domain.MergeResult{Applied: 1, Backup: "/respaldo", Held: []string{".env.example"}, HeldDir: "/estado/retenidos/x"}
	if s := handoffText(HandoffBackResult(res)); !strings.Contains(s, "están en /estado/retenidos/x; bórrala") ||
		strings.Contains(s, "git diff") {
		t.Errorf("rsync con retenidos:\n%s", s)
	}
}
