package app_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/gitsnap"
	"copysse/internal/infra/handoff"
	"copysse/internal/infra/hubstate"
	"copysse/internal/present"
)

// Pruebas de regresión de la revisión independiente de la corrección de la
// auditoría de la fase 3 (docs/AUDITORIA_FASE3.md: B-3, B-5, B-7, B4 y la
// nota de M3), con los dobles de handoff_flow_test.go.

// withSpace rehace el servidor del traspaso con otro HandoffSpace.
func (hf *handoffFlow) withSpace(sp app.HandoffSpace) {
	gs := hf.s.graph()
	srv, err := app.NewHandoffServer(app.HandoffServerDeps{Space: sp, Wire: handoff.Wire{}, Snapshots: gitsnap.Snapshots{},
		Tmux: hf.tmux, Exec: hf.exec, Runtimes: fakeRuntimes{}, Sessions: gs.Sessions, Auth: gs.Auth, Tools: gs.Tools,
		Accounts: gs.Resolver, Logs: hubstate.Logs{}, Version: "test", Sleep: func(time.Duration) {}})
	mustDo(hf.t, err)
	hf.server = srv
}

// orderSpace anota si, al guardar la llave, el estado ya estaba guardado.
type orderSpace struct {
	handoff.Space
	stateFirst *bool
}

func (s orderSpace) PutToken(hubDir, id, src string) error {
	_, err := s.Space.Load(hubDir, id)
	*s.stateFirst = err == nil
	return s.Space.PutToken(hubDir, id, src)
}

// TestAcceptStateBeforeToken (B-7): accept guarda el estado antes que la
// llave; si muere entre los dos, no queda una llave sin estado.
func TestAcceptStateBeforeToken(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.project()
	hf.localToken()
	stateFirst := false
	hf.withSpace(orderSpace{Space: hf.space, stateFirst: &stateFirst})
	hf.start(app.HandoffRequest{Auth: domain.HandoffAuthToken}, domain.ConfirmHandoffToken)
	if !stateFirst {
		t.Fatal("la llave se guardó antes que el estado")
	}
}

// TestKeepAuthRepeat (B-3): si una vuelta con --keep-auth no termina de
// limpiar, la repetición (sin --keep-auth ni volver a aceptar keep_auth)
// deja la llave instalada allí y lo dice; no dice «sin llave».
func TestKeepAuthRepeat(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.project()
	hf.localToken()
	rec := hf.start(app.HandoffRequest{Auth: domain.HandoffAuthToken}, domain.ConfirmHandoffToken)
	hf.tmux.killErr = errors.New("tmux no responde")
	if _, err := hf.back(app.HandoffBackRequest{ID: rec.ID, KeepAuth: true}, domain.ConfirmKeepAuth); err == nil ||
		!strings.Contains(err.Error(), "repite") {
		t.Fatalf("primera vuelta: %v", err)
	}
	hf.tmux.killErr = nil
	res, err := hf.back(app.HandoffBackRequest{ID: rec.ID})
	if err != nil || !res.Cleaned || res.Preview == nil || !res.Preview.KeepAuth {
		t.Fatalf("repetir: %+v %v", res, err)
	}
	if !hf.inServer(hoToken) {
		t.Fatal("la llave no está instalada en la cuenta del servidor")
	}
	text := present.Join(present.HandoffBackResult(res))
	if !strings.Contains(text, "sigue instalada") || strings.Contains(text, "sin llave") {
		t.Fatalf("texto de la repetición: %s", text)
	}
}

// TestCleanLinkedHistoryWarns (B-5): un history.jsonl del servidor que es
// un enlace (dotfiles) no se toca ni impide terminar la limpieza: la vuelta
// limpia y avisa (handoff_skipped).
func TestCleanLinkedHistoryWarns(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.project()
	rec := hf.start(app.HandoffRequest{Auth: domain.HandoffAuthNone})
	dots := filepath.Join(hf.s.home, "dotfiles", "history.jsonl")
	body := `{"display":"x","project":"` + rec.WorkDir + `"}` + "\n"
	mustDo(t, os.MkdirAll(filepath.Dir(dots), 0o700), os.WriteFile(dots, []byte(body), 0o600),
		os.Symlink(dots, filepath.Join(hf.s.home, ".claude", "history.jsonl")))
	res, err := hf.back(app.HandoffBackRequest{ID: rec.ID})
	if err != nil || !res.Cleaned {
		t.Fatalf("back: %+v %v", res, err)
	}
	if len(res.Warnings) != 1 || res.Warnings[0].Code != domain.WarnHandoffSkipped ||
		!strings.Contains(res.Warnings[0].Text, "history.jsonl") {
		t.Fatalf("sin aviso de lo que no se tocó: %+v", res.Warnings)
	}
	if b, _ := os.ReadFile(dots); string(b) != body {
		t.Fatal("se siguió el enlace")
	}
}

// TestCleanLeftoversByID (B4 y nota de M3): la limpieza borra los restos
// por id de las conversaciones de la carpeta de trabajo (todos,
// session-env, debug y file-history), pero no los de una conversación que
// también está en otro proyecto del servidor.
func TestCleanLeftoversByID(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.project()
	rec := hf.start(app.HandoffRequest{Auth: domain.HandoffAuthNone})
	cl := filepath.Join(hf.s.home, ".claude")
	hf.s.chatAt(hoOther, rec.WorkDir, "empezada allí")
	hf.s.chatAt(hoOther, filepath.Join(hf.s.home, "src", "web"), "copia en otro proyecto")
	mine := []string{filepath.Join(cl, "todos", hoID+"-agent-"+hoID+".json"), filepath.Join(cl, "session-env", hoID, "hook-0.sh"),
		filepath.Join(cl, "debug", hoID+".txt"), filepath.Join(cl, "file-history", hoID, "x@v1")}
	shared := []string{filepath.Join(cl, "debug", hoOther+".txt"), filepath.Join(cl, "file-history", hoOther, "y@v1"),
		filepath.Join(cl, "todos", hoOther+"-agent-1.json")}
	for _, p := range append(append([]string{}, mine...), shared...) {
		mustDo(t, os.MkdirAll(filepath.Dir(p), 0o700), os.WriteFile(p, []byte("salida de una orden"), 0o600))
	}
	if res, err := hf.back(app.HandoffBackRequest{ID: rec.ID}); err != nil || !res.Cleaned {
		t.Fatalf("back: %+v %v", res, err)
	}
	for _, p := range mine {
		if _, err := os.Lstat(p); err == nil {
			t.Errorf("queda %s", p)
		}
	}
	if _, err := os.Lstat(filepath.Join(cl, "session-env", hoID)); err == nil {
		t.Error("queda session-env de la conversación")
	}
	for _, p := range shared {
		if _, err := os.Lstat(p); err != nil {
			t.Errorf("se borró %s, que también es de otro proyecto", p)
		}
	}
}
