package app_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/secret"
)

func sha(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// forgeIndex cifra para el destinatario público del espacio un índice que
// no lleva un MAC válido (lo que podría hacer el servidor).
func forgeIndex(t *testing.T, sp string) []byte {
	data, err := os.ReadFile(filepath.Join(sp, "space.json"))
	mustDo(t, err)
	var info struct{ Recipient string }
	mustDo(t, json.Unmarshal(data, &info))
	body := `{"mac":"00","index":{"format":1,"rev":2,"space":"personal","chats":{}}}`
	var out bytes.Buffer
	mustDo(t, secret.Space{}.Seal(info.Recipient, strings.NewReader(body), &out))
	return out.Bytes()
}

const flowToken = "sk-ant-oat01-FLOWxTOKENxDExPRUEBAxQUExNOxDEBExSALIRxNUNCAxDELxPROCESOxNIxENxLOSxARCHIVOSxDELxSERVIDORxx"

func installToken(t *testing.T, m *flowMachine) {
	g := m.graph()
	if _, err := g.Auth.InstallToken(context.Background(), app.Target{Tool: domain.ToolClaude}, flowToken); err != nil {
		t.Fatalf("instalar la llave: %v", err)
	}
}

func TestHubFlowAccounts(t *testing.T) {
	f := newFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.add(t)
	b.add(t)
	installToken(t, a)
	ctx := context.Background()
	req := app.AccountPushRequest{Local: app.Target{Tool: domain.ToolClaude}}
	// Con --team es un error de uso y fuera de 1h–7d también.
	if _, err := a.graph().Hub.PushAccount(ctx, app.AccountPushRequest{Local: req.Local, Team: "acme"}, gate(true)); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("--team: %v", err)
	}
	if _, err := a.graph().Hub.PushAccount(ctx, app.AccountPushRequest{Local: req.Local, TTL: time.Minute}, gate(true)); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("--ttl corto: %v", err)
	}
	_, err := a.graph(flowDeliv).Hub.PushAccount(ctx, req, gate(true))
	var nc *app.NeedsConfirmation
	if !errors.As(err, &nc) || !nc.Missing[0].Danger {
		t.Fatalf("sin --accept: %v", err)
	}
	// La frase de entrega no puede ser la del espacio ni una débil.
	if _, err := a.graph(flowPass).Hub.PushAccount(ctx, req, gate(true, domain.ConfirmAccountShare)); err == nil ||
		!strings.Contains(err.Error(), "no puede ser la del espacio") {
		t.Fatalf("frase de entrega = la del espacio: %v", err)
	}
	if _, err := a.graph("aaaaaaaaaaaaaaaa").Hub.PushAccount(ctx, req, gate(true, domain.ConfirmAccountShare)); err == nil {
		t.Fatal("frase de entrega débil")
	}
	pr, err := a.graph(flowDeliv).Hub.PushAccount(ctx, req, gate(true, domain.ConfirmAccountShare))
	if err != nil || pr.Delivery.Mode != domain.AuthToken {
		t.Fatalf("push --account: %+v %v", pr, err)
	}
	creds := filepath.Join(f.server, ".copysse-hub", "spaces", "personal", "credenciales")
	if !dirHas(t, f.server, "") || dirHas(t, f.server, "FLOWxTOKEN") {
		t.Fatal("el token aparece en el servidor")
	}
	// Frase incorrecta: nada instalado, la entrega vuelve a su sitio.
	if _, err := b.graph("frase-incorrecta-0").Hub.PullAccount(ctx, app.AccountPullRequest{}, gate(true, domain.ConfirmAccountShare)); !errors.Is(err, app.ErrWrongPassphrase) {
		t.Fatalf("frase incorrecta: %v", err)
	}
	if n := countFiles(t, creds); n != 1 {
		t.Fatalf("tras la frase incorrecta hay %d entregas", n)
	}
	got, err := b.graph(flowDeliv).Hub.PullAccount(ctx, app.AccountPullRequest{}, gate(true, domain.ConfirmAccountShare))
	if err != nil || !got.Delivery.Consumed || len(got.Delivery.Uses) != 1 {
		t.Fatalf("pull --account: %+v %v", got, err)
	}
	if n := countFiles(t, creds); n != 0 {
		t.Fatalf("la entrega consumida sigue: %d", n)
	}
	if _, err := b.graph(flowDeliv).Hub.PullAccount(ctx, app.AccountPullRequest{}, gate(true, domain.ConfirmAccountShare)); !errors.Is(err, app.ErrDeliveryGone) {
		t.Fatalf("una entrega usada: %v", err)
	}
	testFlowKeepAndExpire(t, a, b, creds)
}

func testFlowKeepAndExpire(t *testing.T, a, b *flowMachine, creds string) {
	ctx := context.Background()
	req := app.AccountPushRequest{Local: app.Target{Tool: domain.ToolClaude}, Mode: domain.AuthToken, Keep: true, TTL: 2 * time.Hour}
	if _, err := a.graph(flowDeliv).Hub.PushAccount(ctx, req, gate(true, domain.ConfirmAccountShare)); err == nil {
		t.Fatal("--keep sin su confirmación")
	}
	if _, err := a.graph(flowDeliv).Hub.PushAccount(ctx, req, gate(true, domain.ConfirmAccountShare, domain.ConfirmKeepDelivery)); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err := b.graph(flowDeliv).Hub.PullAccount(ctx, app.AccountPullRequest{}, gate(true, domain.ConfirmAccountShare)); err != nil {
			t.Fatalf("pull --keep %d: %v", i, err)
		}
	}
	if countFiles(t, creds) != 1 {
		t.Fatal("con --keep la entrega sigue")
	}
	// Caducada: el servidor la borra en la siguiente orden y no se baja.
	ents, _ := os.ReadDir(creds)
	name := ents[0].Name()
	mustDo(t, os.Rename(filepath.Join(creds, name), filepath.Join(creds, "1000-"+name[strings.IndexByte(name, '-')+1:])))
	if _, err := b.graph(flowDeliv).Hub.PullAccount(ctx, app.AccountPullRequest{}, gate(true, domain.ConfirmAccountShare)); !errors.Is(err, app.ErrDeliveryGone) {
		t.Fatalf("caducada: %v", err)
	}
	if countFiles(t, creds) != 0 {
		t.Fatal("la caducada no se borró")
	}
	list, err := a.graph().Hub.Deliveries(ctx, app.HubTarget{})
	if err != nil || len(list) != 2 || list[1].State != domain.DeliveryExpired {
		t.Fatalf("registro: %+v %v", list, err)
	}
	if _, err := b.graph(flowDeliv).Hub.PullAccount(ctx, app.AccountPullRequest{}, gate(true, domain.ConfirmAccountShare)); !errors.Is(err, app.ErrDeliveryGone) || !strings.Contains(err.Error(), "caducó") {
		t.Fatalf("tras caducar: %v", err)
	}
}

func countFiles(t *testing.T, dir string) int {
	ents, err := os.ReadDir(dir)
	mustDo(t, err)
	return len(ents)
}

// dirHas dice si algún archivo bajo root contiene s ("" = si hay archivos).
func dirHas(t *testing.T, root, s string) bool {
	found := false
	_ = filepath.Walk(root, func(p string, fi os.FileInfo, err error) error {
		if err == nil && fi.Mode().IsRegular() {
			b, _ := os.ReadFile(p)
			if strings.Contains(string(b), s) {
				found = true
			}
		}
		return nil
	})
	return found
}

func TestHubFlowServers(t *testing.T) {
	f := newFlow(t)
	a := f.machine("A")
	a.add(t)
	ctx := context.Background()
	g := a.graph()
	if _, err := g.Servers.Add(ctx, app.ServerAddRequest{Server: domain.Server{Name: "vps", Target: "leo@vps"}, OpenPersonal: true}, nil); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("repetido: %v", err)
	}
	if _, err := g.Servers.Add(ctx, app.ServerAddRequest{Server: domain.Server{Name: "x", Target: "-oProxyCommand=y"}}, nil); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("destino con forma de opción: %v", err)
	}
	// Frase incorrecta al abrir un espacio que ya existe.
	b := f.machine("B")
	if _, err := b.graph("otra-frase-larga-x").Servers.Add(ctx, app.ServerAddRequest{Server: domain.Server{Name: "vps", Target: "leo@vps"}, OpenPersonal: true}, nil); !errors.Is(err, app.ErrWrongPassphrase) {
		t.Fatalf("frase incorrecta: %v", err)
	}
	hub := filepath.Join(f.server, ".copysse-hub")
	mustDo(t, os.Chmod(hub, 0o755))
	res, err := a.graph().Servers.Check(ctx, "", gate(true))
	if err != nil || !res.Fixed {
		t.Fatalf("check: %+v %v", res, err)
	}
	if fi, _ := os.Stat(hub); fi.Mode().Perm() != 0o700 {
		t.Fatalf("permisos: %v", fi.Mode())
	}
	list, err := a.graph().Servers.List(ctx)
	if err != nil || len(list) != 1 || len(list[0].Spaces) != 1 || list[0].Server.Default || !list[0].LastUsed {
		t.Fatalf("ls: %+v %v", list, err)
	}
	if _, err := a.graph().Servers.Remove(ctx, "vps", true, gate(true)); !errors.Is(err, app.ErrNeedsConfirmation) {
		t.Fatalf("purge sin --accept: %v", err)
	}
	rm, err := a.graph().Servers.Remove(ctx, "vps", true, gate(true, domain.ConfirmPurge))
	if err != nil || !rm.Purged || rm.KeysFound != 1 {
		t.Fatalf("rm: %+v %v", rm, err)
	}
	if _, err := os.Stat(hub); !os.IsNotExist(err) {
		t.Fatal("el almacén sigue")
	}
	if _, err := a.graph().Hub.List(ctx, app.PullRequest{ProjectDir: a.proj}); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("sin servidores: %v", err)
	}
}
