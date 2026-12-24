package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

const loosePass = "frase-de-lo-suelto-77"

// TestLooseWithPass: con frase, el servidor no sabe ni de qué va.
func TestLooseWithPass(t *testing.T) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.connect(t)
	b.connect(t)
	a.chat(flowID, "SECRETO suelto")
	ctx, req := context.Background(), app.LoosePushRequest{IDs: []string{flowID}, ProjectDir: a.proj}
	if _, err := a.graph("aaaaaaaaaaaaa").Loose.Push(ctx, req, gate(true)); err == nil {
		t.Fatal("frase débil")
	}
	r, err := a.graph(loosePass).Loose.Push(ctx, req, gate(true))
	if err != nil || len(r.Items) != 1 {
		t.Fatalf("subir: %+v %v", r, err)
	}
	x := r.Items[0]
	if x.Title != "" || x.ChatID != "" || x.By != "" || x.Tool != "" || x.Project != nil || x.Mode != domain.LoosePass {
		t.Fatalf("lo que se ve sin la frase: %+v", x)
	}
	for _, s := range []string{"SECRETO", flowID, "claude", "web"} {
		if dirHas(t, f.hub("loose"), s) {
			t.Fatalf("en el servidor se lee %q", s)
		}
	}
	list, err := b.graph().Loose.List(ctx, "")
	if err != nil || len(list.Items) != 1 || list.Items[0].ID != x.ID {
		t.Fatalf("lista: %+v %v", list, err)
	}
	pull := app.LoosePullRequest{ID: x.ID, Cwd: b.proj}
	if _, err := b.graph(wsPass).Loose.Pull(ctx, pull, gate(true)); !errors.Is(err, app.ErrWrongPassphrase) {
		t.Fatalf("otra frase: %v", err)
	}
	got, err := b.graph(loosePass).Loose.Pull(ctx, pull, gate(true))
	if err != nil || got.Chat == nil || !b.has("SECRETO suelto") || len(got.Warnings) != 0 {
		t.Fatalf("bajar: %+v %v", got, err)
	}
	if _, err := b.graph().Loose.Pull(ctx, app.LoosePullRequest{ID: "l-000000000000"}, gate(true)); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("no existe: %v", err)
	}
	testLooseRemove(t, f, a, x.ID)
}

func testLooseRemove(t *testing.T, f *flow, a *flowMachine, id string) {
	t.Helper()
	ctx, req := context.Background(), app.LooseRemoveRequest{IDs: []string{id, id}}
	var nc *app.NeedsConfirmation
	if _, err := a.graph().Loose.Remove(ctx, req, gate(true)); !errors.As(err, &nc) || nc.Missing[0].ID != domain.ConfirmLooseRm {
		t.Fatalf("sin --accept: %v", err)
	}
	if r, err := a.graph().Loose.Remove(ctx, req, gate(false, domain.ConfirmLooseRm)); err != nil || len(r.Removed) != 1 {
		t.Fatalf("borrar: %+v %v", r, err)
	}
	if left, _ := os.ReadDir(f.hub("loose", "objects")); len(left) != 0 {
		t.Fatalf("queda: %v", left)
	}
	if l, err := a.graph().Loose.List(ctx, ""); err != nil || len(l.Items) != 0 {
		t.Fatalf("lista: %+v %v", l, err)
	}
}

// TestLoosePlain: sin cifrar es de peligro, dice qué es y avisa al bajarlo.
func TestLoosePlain(t *testing.T) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.connect(t)
	b.connect(t)
	a.chat(flowID, "hola libre")
	a.skill("revisar", skillBody, "check.sh")
	ctx, req := context.Background(), app.LoosePushRequest{IDs: []string{flowID}, ProjectDir: a.proj, Plain: true, Label: "para casa"}
	var nc *app.NeedsConfirmation
	if _, err := a.graph().Loose.Push(ctx, req, gate(true)); !errors.As(err, &nc) || nc.Missing[0].ID != domain.ConfirmLoosePlain {
		t.Fatalf("sin --accept: %v", err)
	}
	r, err := a.graph().Loose.Push(ctx, req, gate(true, domain.ConfirmLoosePlain))
	if err != nil || r.Items[0].ChatID != flowID || r.Items[0].Label != "para casa" || r.Items[0].Project == nil {
		t.Fatalf("subir: %+v %v", r, err)
	}
	got, err := b.graph().Loose.Pull(ctx, app.LoosePullRequest{ID: r.Items[0].ID, Cwd: b.proj}, gate(true))
	if err != nil || !b.has("hola libre") || len(got.Warnings) != 1 || got.Warnings[0].Code != domain.WarnPlainUnverified {
		t.Fatalf("bajar: %+v %v", got, err)
	}
	ext := app.LooseExtRequest{ExtPushRequest: app.ExtPushRequest{From: claudeMain, Select: skillRefs("revisar")}, Plain: true}
	s, err := a.graph().Loose.PushExts(ctx, ext, gate(true, domain.ConfirmLoosePlain))
	if err != nil || len(s.Items) != 1 || s.Items[0].ExtKey != "skill:revisar" {
		t.Fatalf("subir la skill: %+v %v", s, err)
	}
	if _, err := b.graph().Loose.Pull(ctx, app.LoosePullRequest{ID: s.Items[0].ID}, gate(true)); !errors.As(err, &nc) {
		t.Fatalf("una skill que ejecuta código se confirma: %v", err)
	}
	if e, err := b.graph().Loose.Pull(ctx, app.LoosePullRequest{ID: s.Items[0].ID}, gate(true, domain.ConfirmRunsCode)); err != nil || e.Ext == nil || b.skillText("revisar") == "" {
		t.Fatalf("bajar la skill: %+v %v", e, err)
	}
	// Cambiado en el servidor: no coincide con su sha256.
	objs, _ := filepath.Glob(f.hub("loose", "objects", "*.copysse"))
	for _, o := range objs {
		mustDo(t, os.WriteFile(o, []byte("otra cosa"), 0o600))
	}
	if _, err := b.graph().Loose.Pull(ctx, app.LoosePullRequest{ID: r.Items[0].ID, Cwd: b.proj}, gate(true)); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("cambiado: %v", err)
	}
}

// TestLooseAccount: una cuenta suelta lleva siempre frase, un solo uso y vuelve
// a su sitio si algo falla.
func TestLooseAccount(t *testing.T) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.connect(t)
	b.connect(t)
	installToken(t, a)
	ctx, ok := context.Background(), gate(true, domain.ConfirmAccountShare)
	req := app.AccountPushRequest{Local: claudeMain}
	bad := req
	bad.NoPassphrase = true
	if _, err := a.graph().Loose.PushAccount(ctx, bad, "", ok); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("sin frase: %v", err)
	}
	r, err := a.graph(flowDeliv).Loose.PushAccount(ctx, req, "la de casa", ok)
	if err != nil || r.Items[0].ExpiresAt == nil || r.Items[0].Label != "la de casa" || r.Items[0].Tool != "" {
		t.Fatalf("subir: %+v %v", r, err)
	}
	if dirHas(t, f.server, "FLOWxTOKEN") {
		t.Fatal("el token está en claro")
	}
	pull := app.LoosePullRequest{ID: r.Items[0].ID}
	if _, err := b.graph(wsPass).Loose.Pull(ctx, pull, ok); !errors.Is(err, app.ErrWrongPassphrase) {
		t.Fatalf("otra frase: %v", err)
	}
	if n := countFiles(t, f.hub("loose", "credenciales")); n != 1 {
		t.Fatalf("tras el fallo vuelve a su sitio: %d", n)
	}
	if got, err := b.graph(flowDeliv).Loose.Pull(ctx, pull, ok); err != nil || got.Auth == nil {
		t.Fatalf("instalar: %+v %v", got, err)
	}
	if n := countFiles(t, f.hub("loose", "credenciales")); n != 0 {
		t.Fatalf("un solo uso: %d", n)
	}
	if _, err := b.graph(flowDeliv).Loose.Pull(ctx, pull, ok); !errors.Is(err, app.ErrUsage) || !strings.Contains(err.Error(), "no hay nada suelto") {
		t.Fatalf("otra vez: %v", err)
	}
	testLooseSwap(t, f, a, b)
}

// testLooseSwap: el servidor no puede hacer pasar una cuenta por otra.
func testLooseSwap(t *testing.T, f *flow, a, b *flowMachine) {
	t.Helper()
	ctx, ok := context.Background(), gate(true, domain.ConfirmAccountShare)
	r, err := a.graph(flowDeliv).Loose.PushAccount(ctx, app.AccountPushRequest{Local: claudeMain}, "", ok)
	if err != nil {
		t.Fatal(err)
	}
	id := r.Items[0].ID
	files, _ := filepath.Glob(f.hub("loose", "index", "*.json"))
	last := files[len(files)-1]
	data, err := os.ReadFile(last)
	mustDo(t, err)
	other := "l-ffffffffffff"
	forged := []byte(strings.ReplaceAll(string(data), id, other))
	head, err := os.ReadFile(f.hub("loose", "HEAD"))
	mustDo(t, err)
	mustDo(t, os.WriteFile(last, forged, 0o600),
		os.WriteFile(f.hub("loose", "HEAD"), []byte(strings.Replace(string(head), sha(data), sha(forged), 1)), 0o600))
	if _, err := b.graph(flowDeliv).Loose.Pull(ctx, app.LoosePullRequest{ID: other}, ok); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("con otro id: %v", err)
	}
}
