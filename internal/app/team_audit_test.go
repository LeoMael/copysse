package app_test

// Regresión de la auditoría de la fase 2 (docs/AUDITORIA_FASE2.md): las
// pruebas de concepto TestPoCLeakEmbedded (A1 y M1) y TestPoCTeamNewBypass
// (M2), invertidas: pasan porque el ataque falla.

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/hubstate"
	"copysse/internal/infra/secret"
	"copysse/internal/infra/serverrepo"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

const (
	auditMemory = "MEMORIA-PRIVADA-DEL-PROYECTO"
	auditInstr  = "INSTRUCCIONES-PERSONALES-GLOBALES"
	auditEmail  = "persona@ejemplo.invalid"
	auditOrg    = "0b9c7e9e-0000-4000-8000-00000000a0d1"
	auditToken  = "ghp_POCxAUDITxNOxESxREALx0123456789abcd"
)

// objectFiles descifra el objeto subido y devuelve nombre → contenido.
func objectFiles(t *testing.T, m *flowMachine, home string, p app.PushedChat) map[string]string {
	t.Helper()
	m.use()
	id, err := hubstate.Store{}.LoadKey(context.Background(), teamServer.Name, teamName)
	mustDo(t, err)
	enc := newestObject(t, filepath.Join(home, ".copysse-hub", "spaces", teamName, "objects"), p.Size)
	var plain bytes.Buffer
	mustDo(t, secret.Space{}.Open(id, bytes.NewReader(enc), &plain))
	zr, err := gzip.NewReader(&plain)
	mustDo(t, err)
	tr := tar.NewReader(zr)
	out := map[string]string{}
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return out
		}
		mustDo(t, err)
		b, _ := io.ReadAll(tr)
		out[h.Name] = string(b)
	}
}

// embedded son registros como los que Claude Code escribe solo en el
// .jsonl: CLAUDE.md global (instructions), MEMORY.md (nested_memory), el
// email (session_context), la cuenta y la organización (session-owner,
// credential_org) y, en versiones antiguas, CLAUDE.md dentro de un
// <system-reminder> del mensaje del usuario.
func embedded(id string) string {
	return strings.Join([]string{
		`{"type":"attachment","uuid":"u2","parentUuid":"u1","sessionId":"` + id + `","attachment":{"type":"instructions",` +
			`"files":[{"path":"/home/x/.claude/CLAUDE.md","content":"` + auditInstr + `","type":"User"}]},` +
			`"rendered":[{"content":"Contents of /home/x/.claude/CLAUDE.md: ` + auditInstr + `"}],"renderedRole":"user"}`,
		`{"type":"attachment","uuid":"u3","parentUuid":"u2","sessionId":"` + id + `","attachment":{"type":"nested_memory",` +
			`"path":"memory/MEMORY.md","content":"` + auditMemory + `"},"rendered":[{"content":"` + auditMemory + `"}]}`,
		`{"type":"attachment","uuid":"u4","parentUuid":"u3","sessionId":"` + id + `","attachment":{"type":"session_context",` +
			`"context":{"userEmail":"` + auditEmail + `","gitStatus":"limpio"}},"rendered":[{"content":"email ` + auditEmail + `"}]}`,
		`{"type":"attachment","uuid":"u5","parentUuid":"u4","sessionId":"` + id + `","attachment":{"type":"credential_org",` +
			`"organizationUuid":"` + auditOrg + `"}}`,
		`{"type":"session-owner","accountUuid":"` + auditOrg + `","organizationUuid":"` + auditOrg + `","sessionId":"` + id + `"}`,
		`{"type":"user","uuid":"u6","parentUuid":"u5","sessionId":"` + id + `","message":{"role":"user","content":[{"type":"text",` +
			`"text":"<system-reminder>Contents of /home/x/.claude/CLAUDE.md (user's private global instructions): ` + auditInstr +
			`</system-reminder>"}]}}`,
	}, "\n") + "\n"
}

// TestAuditLeakEmbedded (A1 y M1): sin --with-memory, lo que recibe el grupo
// no lleva ni el texto de CLAUDE.md ni el de MEMORY.md ni el email ni la
// organización, conserva cada línea (y la cadena uuid/parentUuid) como JSON
// válido, y el manifiesto no lleva el token del remoto. La vista previa dice
// lo que se tapó. Con --with-memory y team_memory, las instrucciones y la
// memoria viajan, pero el email sigue sin salir.
func TestAuditLeakEmbedded(t *testing.T) {
	f, home := newTeamFlow(t)
	a := f.machine("A")
	a.addTeam(t)
	if _, err := a.team(t, false, "mael", domain.ConfirmTeamShare); err != nil {
		t.Fatal(err)
	}
	gitRemote(t, a.proj, "https://x-access-token:"+auditToken+"@github.com/org/web.git")
	p := a.chat(flowID, "hola, arregla el login")
	fh, err := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0)
	mustDo(t, err)
	_, err = fh.WriteString(embedded(flowID))
	mustDo(t, err, fh.Close())

	dry, err := a.teamPush(app.PushRequest{DryRun: true}, true)
	if err != nil {
		t.Fatal(err)
	}
	if sh := dry.Preview.Chats[0].Share; sh == nil || sh.Memory < 3 || sh.Identity < 3 {
		t.Fatalf("la vista previa no cuenta lo que se tapa: %+v", sh)
	}
	// Prueba real en el VPS: --dry-run --json da los mismos avisos que la
	// vista previa sin -y (team_share, team_scrub…).
	_, dws := jsonv1.Push(dry)
	if !hasJSONWarning(dws, domain.WarnTeamShare) || !hasJSONWarning(dws, domain.WarnTeamScrub) {
		t.Fatalf("dry-run sin los avisos de la vista previa: %+v", dws)
	}
	text := present.Join(present.HubPushPreview(dry.Preview))
	if strings.Contains(text, "No va la memoria del proyecto") || !strings.Contains(text, "se taparon") {
		t.Fatalf("la vista previa no dice la verdad:\n%s", text)
	}
	r, err := a.teamPush(app.PushRequest{}, true, domain.ConfirmTeamNew)
	if err != nil || len(r.Pushed) != 1 {
		t.Fatalf("push: %+v %v", r, err)
	}
	files := objectFiles(t, a, home, r.Pushed[0])
	assertAbsent(t, files, auditMemory, auditInstr, auditEmail, auditOrg, auditToken)
	assertChain(t, files["claude/session/"+flowID+".jsonl"], 7)

	a.appendTo(flowID, "otra vez, con memoria")
	r, err = a.teamPush(app.PushRequest{WithMemory: true}, true, domain.ConfirmTeamMemory)
	if err != nil || len(r.Pushed) != 1 {
		t.Fatalf("push --with-memory: %+v %v", r, err)
	}
	files = objectFiles(t, a, home, r.Pushed[0])
	if body := files["claude/session/"+flowID+".jsonl"]; !strings.Contains(body, auditMemory) || !strings.Contains(body, auditInstr) {
		t.Fatal("con --with-memory y team_memory, las instrucciones y la memoria tienen que viajar")
	}
	assertAbsent(t, files, auditEmail, auditOrg, auditToken)
}

func gitRemote(t *testing.T, dir, remote string) {
	t.Helper()
	for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", remote}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
}

func assertAbsent(t *testing.T, files map[string]string, secrets ...string) {
	t.Helper()
	for name, body := range files {
		for _, s := range secrets {
			if strings.Contains(body, s) {
				t.Errorf("%s lleva %q", name, s)
			}
		}
	}
}

// assertChain: el registro filtrado tiene las mismas líneas, todas JSON
// válido, y la cadena uuid/parentUuid sigue entera.
func assertChain(t *testing.T, body string, lines int) {
	t.Helper()
	ls := strings.Split(strings.TrimSuffix(body, "\n"), "\n")
	if len(ls) != lines {
		t.Fatalf("el registro tiene %d líneas, quiero %d", len(ls), lines)
	}
	parent := map[string]string{}
	for _, l := range ls {
		var rec struct {
			UUID       string `json:"uuid"`
			ParentUUID string `json:"parentUuid"`
		}
		if err := json.Unmarshal([]byte(l), &rec); err != nil {
			t.Fatalf("línea no válida: %v", err)
		}
		if rec.UUID != "" {
			parent[rec.UUID] = rec.ParentUUID
		}
	}
	if parent["u6"] != "u5" || parent["u3"] != "u2" {
		t.Fatalf("cadena rota: %v", parent)
	}
}

// TestAuditTeamNewBypass (M2): B tiene una conversación privada X que nunca
// compartió; A sube al grupo una con el mismo id. «push --team» de B sin
// ids y solo con -y ya no la sube: pide team_new (de peligro) y avisa de
// que el id lo usa otra persona; nada sale y su X sigue igual.
func TestAuditTeamNewBypass(t *testing.T) {
	f, home := newTeamFlow(t)
	a, b := f.machine("A"), f.machine("B")
	a.addTeam(t)
	if _, err := a.team(t, false, "mallory", domain.ConfirmTeamShare); err != nil {
		t.Fatal(err)
	}
	b.addTeam(t)
	if _, err := b.team(t, true, "ana", domain.ConfirmTeamShare); err != nil {
		t.Fatal(err)
	}
	b.chat(flowID, "PRIVADO-DE-ANA: esto no lo quiero compartir")
	a.chat(flowID, "contenido de mallory")
	if _, err := a.teamPush(app.PushRequest{IDs: []string{flowID}}, true); err != nil {
		t.Fatalf("A sube con el id de B: %v", err)
	}
	objects := filepath.Join(home, ".copysse-hub", "spaces", teamName, "objects")
	before, _ := os.ReadDir(objects)
	_, err := b.teamPush(app.PushRequest{}, true)
	var nc *app.NeedsConfirmation
	if !errors.As(err, &nc) || len(nc.Missing) != 1 || nc.Missing[0].ID != domain.ConfirmTeamNew || !nc.Missing[0].Danger {
		t.Fatalf("sin team_new tiene que parar: %v", err)
	}
	if !hasWarning(nc.Preview.(*app.HubPushPreview).Warnings, domain.WarnTeamIDClash, "no subiste tú") {
		t.Fatalf("falta el aviso del id ajeno: %+v", nc.Preview.(*app.HubPushPreview).Warnings)
	}
	after, _ := os.ReadDir(objects)
	if len(after) != len(before) || !b.has("PRIVADO-DE-ANA") || b.has("contenido de mallory") {
		t.Fatalf("salió algo o cambió la X de B: %d → %d objetos", len(before), len(after))
	}
}

func hasWarning(ws []domain.Warning, code, text string) bool {
	for _, w := range ws {
		if w.Code == code && strings.Contains(w.Text, text) {
			return true
		}
	}
	return false
}

// TestTeamListPartial (B4 y fallo 2 de la app): un grupo que no se puede
// leer no hace fallar «team ls»: sale con su error y los demás se listan.
func TestTeamListPartial(t *testing.T) {
	f, _ := newTeamFlow(t)
	a := f.machine("A")
	a.addTeam(t)
	if _, err := a.team(t, false, "mael", domain.ConfirmTeamShare); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	beta := domain.Server{Name: "vps-beta", Target: "copysse-beta@vps", Team: "beta"}
	a.use()
	mustDo(t, serverrepo.Repo{}.SaveServer(ctx, beta))
	id, err := hubstate.Store{}.LoadKey(ctx, teamServer.Name, teamName)
	mustDo(t, err, hubstate.Store{}.SaveKey(ctx, beta.Name, "beta", id))
	list, err := a.graph().Team.List(ctx, "")
	if err != nil {
		t.Fatalf("team ls falla entero: %v", err)
	}
	var ok, bad bool
	for _, e := range list {
		ok = ok || (e.Team == teamName && e.Error == "" && e.Joined)
		bad = bad || (e.Team == "beta" && e.Error != "")
	}
	if !ok || !bad {
		t.Fatalf("team ls: %+v", list)
	}
}

// TestTeamRepair (B4): un miembro confirma un índice basura con su sha
// correcto y nadie puede abrir el grupo. «team repair», de peligro, confirma
// uno vacío encima sin bajar la revisión, y se puede volver a subir.
func TestTeamRepair(t *testing.T) {
	f, home := newTeamFlow(t)
	a := f.machine("A")
	a.addTeam(t)
	if _, err := a.team(t, false, "mael", domain.ConfirmTeamShare); err != nil {
		t.Fatal(err)
	}
	a.chat(flowID, "hola")
	if _, err := a.teamPush(app.PushRequest{}, true, domain.ConfirmTeamNew); err != nil {
		t.Fatal(err)
	}
	sd := filepath.Join(home, ".copysse-hub", "spaces", teamName)
	junk := []byte("no es un índice")
	sum := sha256.Sum256(junk)
	mustDo(t, os.WriteFile(filepath.Join(sd, "index", "3.age"), junk, 0o600),
		os.WriteFile(filepath.Join(sd, "HEAD"), []byte("3 "+hex.EncodeToString(sum[:])+"\n"), 0o600))
	if _, err := a.teamPush(app.PushRequest{}, true); !errors.Is(err, app.ErrIntegrity) || !strings.Contains(err.Error(), "team repair") {
		t.Fatalf("con el índice roto: %v", err)
	}
	ctx, req := context.Background(), app.TeamRequest{Team: teamName}
	_, err := a.graph().Team.Repair(ctx, req, gate(true))
	var nc *app.NeedsConfirmation
	if !errors.As(err, &nc) || nc.Missing[0].ID != domain.ConfirmTeamRepair || !nc.Missing[0].Danger {
		t.Fatalf("reparar sin --accept team_repair: %v", err)
	}
	r, err := a.graph().Team.Repair(ctx, req, gate(true, domain.ConfirmTeamRepair))
	if err != nil || r.Rev != 4 {
		t.Fatalf("repair: %+v %v", r, err)
	}
	if _, err := a.graph().Team.Repair(ctx, req, gate(true, domain.ConfirmTeamRepair)); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("un índice sano no se repara: %v", err)
	}
	if p, err := a.teamPush(app.PushRequest{}, true, domain.ConfirmTeamNew); err != nil || len(p.Pushed) != 1 {
		t.Fatalf("subir después de reparar: %+v %v", p, err)
	}
}

func hasJSONWarning(ws []jsonv1.Warning, code string) bool {
	for _, w := range ws {
		if w.Code == code {
			return true
		}
	}
	return false
}
