package domain

import (
	"strings"
	"testing"
	"time"
)

func TestServerValidation(t *testing.T) {
	ok := Server{Name: "vps-1", Target: "leo@vps.example.com"}
	if err := ok.Validate(); err != nil || ok.Hub() != DefaultHubDir {
		t.Fatal(err)
	}
	bad := []Server{
		{Name: "VPS", Target: "h"}, {Name: "v", Target: "-oProxyCommand=x"}, {Name: "v", Target: "h;rm"},
		{Name: "v", Target: "h", HubDir: "/tmp/hub"}, {Name: "v", Target: "h", HubDir: "~/../x"}, {Name: "v", Target: "h", HubDir: "~"},
		{Name: "v", Target: "h", HubDir: "-x"}, {Name: "v", Target: "h", Identity: "relativa"}, {Name: "v", Target: "h", Identity: "/a\nb"},
	}
	for _, s := range bad {
		if s.Validate() == nil {
			t.Errorf("%+v debería ser inválido", s)
		}
	}
	if ValidSpaceName("personal") != nil || ValidSpaceName("Mal") == nil || ValidUnixUser("copysse") != nil || ValidUnixUser("1x") == nil {
		t.Fatal("nombres")
	}
	if ValidDeliveryTTL(time.Hour) != nil || ValidDeliveryTTL(time.Minute) == nil || ValidDeliveryTTL(8*24*time.Hour) == nil {
		t.Fatal("ttl")
	}
	n := CredObjectName(time.Unix(1700000000, 0), strings.Repeat("a", 64))
	if !ValidCredObject(n) || ValidCredObject("x-"+strings.Repeat("a", 64)+".age") || !ValidObject(strings.Repeat("0", 64)) {
		t.Fatal("objetos")
	}
}

func TestIndexHelpers(t *testing.T) {
	c := &HubChat{Tool: "claude", ID: "x"}
	if c.Head() != nil {
		t.Fatal("sin versiones")
	}
	var dropped []string
	for i := 1; i <= KeepChatRevs+2; i++ {
		dropped = append(dropped, c.AddRev(HubChatRev{N: i, Object: string(rune('a' + i))})...)
	}
	if len(c.Revs) != KeepChatRevs || len(dropped) != 2 || c.Head().N != KeepChatRevs+2 {
		t.Fatalf("%+v %v", c.Revs, dropped)
	}
	x := &HubIndex{Chats: map[string]*HubChat{ChatKey("claude", "x"): c}, Members: []Member{{Name: "a", Device: "b"}}}
	if len(x.Objects()) != KeepChatRevs || !x.HasMember(Member{Name: "a", Device: "b"}) || x.HasMember(Member{Name: "a"}) {
		t.Fatal("índice")
	}
	if k := x.SortedKeys(); len(k) != 1 || k[0] != "claude:x" {
		t.Fatal("claves")
	}
	now := time.Now()
	d := &HubDelivery{ExpiresAt: now.Add(time.Hour)}
	if d.State(now) != DeliveryPending || (&HubDelivery{ExpiresAt: now}).State(now) != DeliveryExpired ||
		(&HubDelivery{Consumed: true}).State(now) != DeliveryConsumed {
		t.Fatal("estados")
	}
}

// TestValidHubDir (B6): la ruta se limpia antes de mirarla, así que no se
// puede rodear la regla de /tmp ni llegar a la carpeta personal.
func TestValidHubDir(t *testing.T) {
	bad := []string{"", "-x", "~", "/", ".", "./", "~/.", "~/./", "~//", "~/a/..", "a/../b", "../x", "~root/x", "~x",
		"/tmp", "/tmp/x", "//tmp/x", "/./tmp/x", "/tmp/./x", "///tmp", "/var/tmp/a", "/var//tmp/a", "/dev/shm/x", "/run/shm/x",
		"/private/tmp/x", "/private/var/tmp/x", "~/a b", "~/a;b", "~/a$b"}
	for _, s := range bad {
		if ValidHubDir(s) == nil {
			t.Errorf("%q debería ser inválida", s)
		}
	}
	good := []string{DefaultHubDir, ".copysse-hub", "~/x/", "~/a/./b", "hub", "/srv/copysse", "/var/lib/copysse", "/tmpx/hub", "a~b"}
	for _, s := range good {
		if err := ValidHubDir(s); err != nil {
			t.Errorf("%q: %v", s, err)
		}
	}
	if ValidUnixUser("root") == nil || ValidUnixUser("copysse") != nil {
		t.Fatal("root nunca es el usuario dedicado")
	}
}

// TestValidHubDirPrivate (R10): nunca en .ssh ni en otra carpeta de llaves
// (purge la borraría), nunca una de configuración entera, y /tmp sin
// distinguir mayúsculas (macOS).
func TestValidHubDirPrivate(t *testing.T) {
	bad := []string{".ssh", "~/.ssh", "~/.ssh/", ".ssh/hub", "~/.ssh/a/b", "./.ssh", "~/.SSH", "/home/copysse/.ssh",
		"/home/copysse/.ssh/hub", ".gnupg", "~/.aws/x", ".kube", ".docker", ".claude", "~/.codex/hub", ".password-store",
		".config", "~/.config/", ".local", "~/.local/share", ".local/state", ".cache", "/home/u/.config",
		"/TMP/x", "/Tmp", "/private/TMP/x", "/Var/Tmp/a", "/DEV/SHM/x"}
	for _, s := range bad {
		if ValidHubDir(s) == nil {
			t.Errorf("%q debería ser inválida", s)
		}
	}
	good := []string{"~/.config/copysse-hub", ".local/share/copysse", ".cache/copysse", ".sshx", "hub/.sshd", "~/ssh"}
	for _, s := range good {
		if err := ValidHubDir(s); err != nil {
			t.Errorf("%q: %v", s, err)
		}
	}
}
