package present

import (
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present/jsonv1"
)

var acmeSrv = domain.Server{Name: "vps-acme", Target: "copysse-acme@vps", Team: "acme"}

// TestServerAddTeam (fallo 6): registrar el servidor de un grupo no es
// «conectado a tu espacio»: dice el grupo y cómo unirse.
func TestServerAddTeam(t *testing.T) {
	s := hubText(ServerAddResult(&app.ServerAddResult{Server: acmeSrv, Space: "acme"}))
	if strings.Contains(s, "tu espacio") || !strings.Contains(s, "servidor del grupo acme: vps-acme (copysse-acme@vps)") ||
		!strings.Contains(s, "«copysse team join acme --accept team_share»") {
		t.Fatalf("grupo: %s", s)
	}
	s = hubText(ServerAddResult(&app.ServerAddResult{Server: domain.Server{Name: "vps", Target: "copysse@vps"}}))
	if !strings.Contains(s, "Conectado a tu espacio en vps") || strings.Contains(s, "grupo") {
		t.Fatalf("personal: %s", s)
	}
	if d := jsonv1.ServerAdd(&app.ServerAddResult{Server: acmeSrv, Space: "acme"}); d.Team != "acme" || d.Space != "acme" {
		t.Fatalf("json: %+v", d)
	}
}

// TestServerRemoveTeam (fallo 7): quitar el servidor de un grupo es salir
// del grupo; la vista previa y el resultado dicen qué se borra, qué se
// queda y que la llave ssh la quita el administrador, sin órdenes de la CLI.
func TestServerRemoveTeam(t *testing.T) {
	pv := hubText(Preview(&app.ServerPreview{Server: acmeSrv}))
	for _, want := range []string{"Saldrás del grupo acme", "la llave del grupo", "se quedan en este equipo", "quien lo administra la quite"} {
		if !strings.Contains(pv, want) {
			t.Errorf("vista previa sin %q: %s", want, pv)
		}
	}
	res := hubText(ServerRemoveResult(&app.ServerRemoveResult{Name: "vps-acme", Team: "acme", KeysFound: 1}))
	if !strings.Contains(res, "Saliste del grupo acme en este equipo: vps-acme olvidado (1 llave borrada)") ||
		!strings.Contains(res, "quien lo administra la quite") {
		t.Fatalf("resultado: %s", res)
	}
	if strings.Contains(pv+res, "copysse ") {
		t.Fatalf("la app usa estos textos: sin órdenes de la CLI: %s\n%s", pv, res)
	}
	if d := jsonv1.ServerRemove(&app.ServerRemoveResult{Name: "vps-acme", Team: "acme"}); d.Team != "acme" {
		t.Fatalf("json: %+v", d)
	}
	if p := jsonv1.PreviewOf(&app.ServerPreview{Server: acmeSrv}); p.Kind != "server_rm" || p.Team != "acme" {
		t.Fatalf("json preview: %+v", p)
	}
}

// TestServerKeyLines (fallo 5): la llave pública va sola en su línea, tal
// cual, para copiarla; la vista previa de --create dice qué se crea.
func TestServerKeyLines(t *testing.T) {
	r := &app.ServerKeyResult{Key: app.SSHKey{Public: "ssh-ed25519 AAAAyo copysse", Path: "/h/.ssh/copysse_ed25519.pub"},
		Type: "ssh-ed25519", Created: true}
	ls := ServerKeyResult(r).Strings()
	if len(ls) != 3 || !strings.Contains(ls[0], "Llave creada: /h/.ssh/copysse_ed25519.pub") || ls[1] != "ssh-ed25519 AAAAyo copysse" ||
		!strings.Contains(ls[2], "quien administra el servidor del grupo") {
		t.Fatalf("resultado: %q", ls)
	}
	if s := hubText(Preview(&app.ServerKeyPreview{})); !strings.Contains(s, "~/.ssh/copysse_ed25519") {
		t.Fatalf("vista previa: %s", s)
	}
	d := jsonv1.ServerKey(r)
	if d.Public != r.Key.Public || d.Path != r.Key.Path || d.Type != "ssh-ed25519" || !d.Created {
		t.Fatalf("json: %+v", d)
	}
	if p := jsonv1.PreviewOf(&app.ServerKeyPreview{}); p.Kind != "server_key" || !p.NewKey {
		t.Fatalf("json preview: %+v", p)
	}
}
