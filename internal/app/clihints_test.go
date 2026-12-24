package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
)

// serverList es un ServerRepo con servidores fijos.
type serverList struct {
	ServerRepo
	list []domain.Server
}

func (l serverList) ListServers(context.Context) ([]domain.Server, error) { return l.list, nil }

var (
	srvPersonal = domain.Server{Name: "vps"}
	srvOther    = domain.Server{Name: "casa"}
	srvTeam     = domain.Server{Name: "vps-acme", Team: "acme"}
)

// resolved es el error de elegir el servidor name de un espacio.
func resolved(name, space string, list ...domain.Server) func() error {
	return func() error {
		_, err := resolveFor(context.Background(), serverList{list: list}, name, space)
		return err
	}
}

// TestCLIHints recorre los errores cuya pista nombra la CLI: Error() dice lo
// de siempre y Base, que es lo que enseña la app, ni órdenes ni opciones.
func TestCLIHints(t *testing.T) {
	ctx := context.Background()
	chat := func(id string) func() error {
		h := &Handoff{d: HandoffDeps{Hub: &Hub{d: HubDeps{Tools: apptest.Source[Tool]{}}}}}
		return func() error { _, err := h.chat(ctx, HandoffRequest{ID: id}, "/p"); return err }
	}
	for name, c := range map[string]struct {
		run  func() error
		cli  string
		base string
	}{
		"sin servidores": {func() error { _, err := resolveServer(ctx, serverList{}, ""); return err },
			"no hay servidores: conecta uno con «copysse server add NOMBRE usuario@host»", "no hay servidores"},
		"varios": {resolved("", "", srvPersonal, srvOther), "hay varios servidores: elige uno con --server", "hay varios servidores"},
		"no existe": {resolved("x", "", srvPersonal), `no hay ningún servidor "x" (míralos con «copysse server ls»)`,
			`no hay ningún servidor "x"`},
		"grupo sin servidor": {resolved("", "acme", srvPersonal), "no hay ningún servidor para el grupo acme: el administrador " +
			"lo prepara con «copysse server setup ADMIN@HOST --team acme» y, en los demás equipos, se registra con " +
			"«copysse server add NOMBRE copysse-acme@HOST --team acme»", "no hay ningún servidor para el grupo acme"},
		"servidor de un grupo": {resolved("vps-acme", "", srvPersonal, srvTeam),
			"vps-acme es el servidor del grupo acme: úsalo con --team acme", "vps-acme es el servidor del grupo acme"},
		"chat del proyecto": {chat(""), "no hay ninguna conversación en este proyecto que pasar (elige una con su id)",
			"no hay ninguna conversación en este proyecto que pasar"},
		"chat por id": {chat("abc"), "no hay ninguna conversación con el id abc que pasar (elige una con su id)",
			"no hay ninguna conversación con el id abc que pasar"},
		"nombre repetido": {func() error {
			_, err := (&Servers{d: ServersDeps{Repo: serverList{list: []domain.Server{srvPersonal}}}}).Add(ctx,
				ServerAddRequest{Server: domain.Server{Name: "vps", Target: "u@h"}}, nil)
			return err
		}, "ya hay un servidor vps; conéctate con «copysse server use vps» o quítalo antes con «copysse server forget vps»", "ya hay un servidor vps"},
		"caducidad": {func() error { _, err := checkAccountRequest("", "", time.Minute); return err },
			"--ttl debe estar entre 1h y 168h (7 días)", "la caducidad debe estar entre 1 hora y 7 días"},
		"cuenta a un grupo": {func() error { _, err := checkAccountRequest("acme", "", 0); return err },
			"las cuentas nunca van a un grupo: --account no se puede usar con --team", "las cuentas nunca van a un grupo"},
		"tope": {func() error {
			_, err := teamProvision(ServerSetupRequest{Team: "acme", MaxStore: "1"}, srvTeam, "mael")
			return err
		}, "", ""},
		"keep-auth con keep-remote": {func() error { return checkKeepAuth(HandoffBackRequest{KeepAuth: true, KeepRemote: true}) },
			"--keep-auth no vale con --keep-remote: con --keep-remote el servidor se queda como está",
			"la llave no se puede dejar allí si el servidor se queda como está"},
		"keep-auth sin llave": {func() error {
			_, err := keepAuth(HandoffBackRequest{KeepAuth: true}, &domain.HandoffRecord{Auth: domain.HandoffAuthNone})
			return err
		}, "--keep-auth: a este traspaso no viajó ninguna llave de acceso", "a este traspaso no viajó ninguna llave de acceso"},
		"keep-auth en el servidor": {func() error { _, err := readAuth(strings.NewReader(" ")); return err },
			"con --keep-auth la llave llega por la entrada estándar, y no llegó bien", "la llave de acceso no llegó bien al servidor"},
	} {
		err := c.run()
		var he *HintError
		if !errors.Is(err, ErrUsage) || !errors.As(err, &he) {
			t.Errorf("%s: %v no es un error de uso con pista", name, err)
			continue
		}
		if want := ErrUsage.Error() + ": " + c.cli; c.cli != "" && err.Error() != want {
			t.Errorf("%s: la CLI dice\n%s\ny decía\n%s", name, err, want)
		}
		if (c.base != "" && he.Base != c.base) || namesCLI(he.Base) {
			t.Errorf("%s: Base = %q, se esperaba %q", name, he.Base, c.base)
		}
	}
}

// TestCLIHintErrors son los errores con pista que no son de uso.
func TestCLIHintErrors(t *testing.T) {
	ctx := context.Background()
	v := &view{space: "acme", team: true}
	expired := &domain.HubIndex{Accounts: []*domain.HubDelivery{{ID: "x"}}}
	for name, c := range map[string]struct {
		err  error
		is   error
		cli  string
		base string
	}{
		"sudo": {userAccountError(ErrStillRoot, "a@h", "copysse"), ErrStillRoot, "repite «copysse server setup a@h»: el servidor no se ha registrado",
			"la cuenta copysse " + ErrStillRoot.Error() + ". Quítale ese permiso en el servidor y repite: el servidor no se ha registrado"},
		"cuenta ajena": {userAccountError(ErrForeignUser, "a@h", "copysse"), ErrForeignUser, "--adopt --accept server_setup,adopt_user",
			"la cuenta copysse " + ErrForeignUser.Error() + ": no la toco. Elige otro usuario o, para usarla tal como está, sin " +
				"administrador, «Usar un usuario que ya tengo»"},
		"entrega caducada": {func() error { _, err := pickDelivery(expired, AccountPullRequest{}, time.Now()); return err }(), ErrDeliveryGone,
			"sube otra con «copysse push --account»", ErrDeliveryGone.Error() + ": caducó (y el servidor ya la borró); sube otra"},
		"sin consentimiento": {requireConsent(v), ErrNoConsent, "«copysse team join acme --accept team_share»", ErrNoConsent.Error() + " acme"},
		"sin llave ssh": {func() error {
			_, err := (&Servers{d: ServersDeps{SSHKeys: &fakeSSHKeys{}}}).Key(ctx, ServerKeyRequest{}, nil)
			return err
		}(), ErrNoSSHKey, "«copysse server key --dedicated»", ErrNoSSHKey.Error()},
		"subcarpeta": {badSubdir(".."), ErrIntegrity, "elige la carpeta con --cwd", ErrIntegrity.Error() +
			": la conversación trae una subcarpeta que no es válida (\"..\"): elige la carpeta"},
	} {
		var he *HintError
		if !errors.Is(c.err, c.is) || !errors.As(c.err, &he) || !strings.Contains(c.err.Error(), c.cli) || he.Base != c.base || namesCLI(he.Base) {
			t.Errorf("%s: %v\n%+v", name, c.err, he)
		}
	}
}

// hintContext conserva los pasos y la pista de dentro.
func TestHintContext(t *testing.T) {
	inner := fmt.Errorf("cuenta 2: %w", usageHint("no hay llave", ": copysse auth token setup", StepNewToken))
	err := hintContext("la llave para --keep-auth", "la llave que se queda en el servidor", inner)
	var he *HintError
	if !errors.As(err, &he) || !errors.Is(err, ErrUsage) ||
		err.Error() != "la llave para --keep-auth: cuenta 2: uso incorrecto: no hay llave: copysse auth token setup" ||
		he.Base != "la llave que se queda en el servidor: cuenta 2: no hay llave" ||
		len(he.Steps) != 1 || he.Steps[0] != StepNewToken {
		t.Errorf("%v %+v", err, he)
	}
	if err := hintContext("a --b", "a", errFake); !errors.As(err, &he) || he.Base != "a: "+errFake.Error() {
		t.Errorf("sin pista dentro: %+v", he)
	}
}
