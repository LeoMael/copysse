package askpass

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const print43 = "SHA256:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

func hostPrompt(is string) string {
	return "The authenticity of host 'vps (10.0.0.1)' can't be established.\nED25519 key fingerprint " + is + " " + print43 +
		".\nThis key is not known by any other names.\nAre you sure you want to continue connecting (yes/no/[fingerprint])? "
}

func TestClassify(t *testing.T) {
	for p, want := range map[string]kind{
		"leo@vps's password: ":                                    kindPassword,
		"(leo@vps) Password: ":                                    kindPassword,
		"(leo@vps) Contraseña: ":                                  kindPassword,
		"(leo@vps) Verification code: ":                           kindOther,
		"(leo@vps) New password: ":                                kindOther,
		"(leo@vps) (current) UNIX password: ":                     kindOther,
		"Enter passphrase for key '/h/.ssh/id': ":                 kindKeyPassphrase,
		"(leo@vps) Enter passphrase for key '/h/id': ":            kindOther,
		"Enter PIN for ED25519-SK key /h/.ssh/id_sk: ":            kindOther,
		"leo@vps's old password: ":                                kindOther,
		hostPrompt("is"):                                          kindHostKey,
		hostPrompt("is:"):                                         kindHostKey,
		"Are you sure you want to continue connecting (yes/no)? ": kindOther,
	} {
		if got := classify(p).kind; got != want {
			t.Errorf("%q: %v, se esperaba %v", p, got, want)
		}
	}
}

// run hace de askpass con el entorno de b.
func run(b *Broker, prompt string, change ...string) (int, string) {
	env := map[string]string{}
	for _, kv := range append(b.Env(), change...) {
		k, v, _ := strings.Cut(kv, "=")
		env[k] = v
	}
	var out bytes.Buffer
	code, ok := Main([]string{"copysse", prompt}, func(k string) string { return env[k] }, &out)
	if !ok {
		return -1, ""
	}
	return code, out.String()
}

func TestBroker(t *testing.T) {
	dir := t.TempDir()
	b, err := Listen("/x/copysse", Offer{User: "leo", Host: "vps", Password: []byte("s3creta"), HostKeys: []string{print43}}, "", dir)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if s := strings.Join(b.Env(), " "); strings.Contains(s, "s3creta") || !strings.Contains(s, "SSH_ASKPASS_REQUIRE=force") {
		t.Fatalf("entorno: %s", s)
	}
	if fi, err := os.Stat(filepath.Dir(b.path)); err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatalf("carpeta: %v %v", fi, err)
	}
	if code, out := run(b, "leo@vps's password: ", EnvToken+"=otro"); code != 1 || out != "" {
		t.Fatalf("con otro token: %d %q", code, out)
	}
	if code, out := run(b, "leo@salto's password: "); code != 1 || out != "" || !b.Seen().Refused {
		t.Fatalf("la de otro equipo: %d %q", code, out)
	}
	if code, out := run(b, hostPrompt("is")); code != 0 || out != print43+"\n" {
		t.Fatalf("huella aceptada: %d %q", code, out)
	}
	other := strings.Replace(hostPrompt("is"), print43, "SHA256:"+strings.Repeat("B", 43), 1)
	if code, _ := run(b, other); code != 1 || b.Seen().Unknown == nil || b.Seen().Unknown.Host != "vps (10.0.0.1)" {
		t.Fatalf("huella sin aceptar: %d %+v", code, b.Seen())
	}
	for i := range maxAnswers + 1 {
		code, out := run(b, "leo@vps's password: ")
		if want := i < maxAnswers; (code == 0 && out == "s3creta\n") != want {
			t.Fatalf("respuesta %d: %d %q", i+1, code, out)
		}
	}
	pass := b.offer.Password
	b.Close()
	if string(pass) != "\x00\x00\x00\x00\x00\x00\x00" {
		t.Fatal("la contraseña sigue en memoria")
	}
	if ents, _ := os.ReadDir(dir); len(ents) != 0 {
		t.Fatalf("quedó %v", ents)
	}
	if code, _ := run(b, "leo@vps's password: "); code != 1 {
		t.Fatal("tras cerrar no contesta nadie")
	}
}

func TestBrokerAsksWhatIsMissing(t *testing.T) {
	b, err := Listen("", Offer{User: "leo", Host: "vps", Keys: []string{"/h/.ssh/id"}}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	run(b, "leo@vps's password: ")
	run(b, "Enter passphrase for key '/h/.ssh/id': ")
	if s := b.Seen(); !s.NeedsPassword || !s.NeedsKeyPass || s.Answered {
		t.Fatalf("%+v", s)
	}
}

func TestMainOnlyForAskpass(t *testing.T) {
	if _, ok := Main([]string{"copysse", "ls"}, func(string) string { return "" }, nil); ok {
		t.Fatal("sin la variable no hace nada")
	}
}
