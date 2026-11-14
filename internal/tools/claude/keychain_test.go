package claude

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"copysse/internal/domain"
)

// bgc es el contexto de las pruebas del Llavero.
var bgc = context.Background()

// TestMain: si COPYSSE_FAKE_SECURITY=1, este binario de pruebas hace de
// `security` (lo lanza el script falso de fakeSecurity). Las pruebas nunca
// tocan el Llavero real: newTestTool lo desactiva y fakeSecurity apunta a
// este falso.

func TestMain(m *testing.M) {
	if os.Getenv("COPYSSE_FAKE_SECURITY") == "1" {
		os.Exit(fakeSecurityMain(os.Args[1:]))
	}
	os.Exit(m.Run())
}

// `security` falso. Guarda las entradas en $FAKE_SEC_DIR/items.json y deja
// en argv.log cada argv (separados por \x1f) y en stdin.log lo que recibe
// por stdin. Variables:
//   - FAKE_SEC_ADD_FAIL=1   → `-i add-generic-password` no guarda (y sale 0)
//   - FAKE_SEC_DENY_READ=1  → `find-generic-password -w` sale con código 51
//   - FAKE_SEC_HEX=1        → `-w` imprime la contraseña en hexadecimal

type fakeItem struct {
	Service string `json:"svc"`
	Account string `json:"acct"`
	Data    string `json:"data"`
}

func fakeDir() string { return os.Getenv("FAKE_SEC_DIR") }

func fakeLoad() []fakeItem {
	var items []fakeItem
	b, err := os.ReadFile(filepath.Join(fakeDir(), "items.json"))
	if err == nil {
		json.Unmarshal(b, &items)
	}
	return items
}

func fakeSave(items []fakeItem) {
	b, _ := json.Marshal(items)
	os.WriteFile(filepath.Join(fakeDir(), "items.json"), b, 0o600)
}

func fakeAppend(name string, data []byte) {
	f, err := os.OpenFile(filepath.Join(fakeDir(), name), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	f.Write(data)
}

func fakeRecord(it fakeItem) string {
	return fmt.Sprintf(`keychain: "/Users/u/Library/Keychains/login.keychain-db"
version: 512
class: "genp"
attributes:
    0x00000007 <blob>=%q
    0x00000008 <blob>=<NULL>
    "acct"<blob>=%q
    "cdat"<timedate>=0x32303236313131333030303030305A00  "20261113000000Z\000"
    "svce"<blob>=%q
`, it.Service, it.Account, it.Service)
}

func fakeSecurityMain(args []string) int {
	fakeAppend("argv.log", []byte(strings.Join(args, "\x1f")+"\n"))
	if len(args) == 0 {
		return 2
	}
	switch args[0] {
	case "-i":
		in, _ := io.ReadAll(os.Stdin)
		fakeAppend("stdin.log", in)
		sc := bufio.NewScanner(bytes.NewReader(in))
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		for sc.Scan() {
			fmt.Print("security> ")
			toks := fakeTokenize(sc.Text())
			if len(toks) == 0 {
				continue
			}
			if code := fakeCommand(toks); code != 0 {
				fmt.Fprintf(os.Stderr, "%s: error %d\n", toks[0], code)
			}
		}
		return 0
	default:
		return fakeCommand(args)
	}
}

// fakeTokenize separa una línea como `security -i` (comillas dobles).
func fakeTokenize(line string) []string {
	var toks []string
	var cur strings.Builder
	in, has := false, false
	for _, r := range line {
		switch {
		case r == '"':
			in, has = !in, true
		case (r == ' ' || r == '\t') && !in:
			if has {
				toks = append(toks, cur.String())
				cur.Reset()
				has = false
			}
		default:
			cur.WriteRune(r)
			has = true
		}
	}
	if has {
		toks = append(toks, cur.String())
	}
	return toks
}

func fakeCommand(args []string) int {
	opts := map[string]string{}
	flags := map[string]bool{}
	for i := 1; i < len(args); i++ {
		switch a := args[i]; a {
		case "-s", "-a", "-X", "-w":
			if a == "-w" && (args[0] == "find-generic-password" || i+1 >= len(args)) {
				flags[a] = true
				continue
			}
			if i+1 < len(args) {
				opts[a] = args[i+1]
				i++
			}
		default:
			flags[a] = true
		}
	}
	items := fakeLoad()
	switch args[0] {
	case "find-generic-password":
		for _, it := range items {
			if it.Service != opts["-s"] || (opts["-a"] != "" && opts["-a"] != it.Account) {
				continue
			}
			if !flags["-w"] {
				fmt.Print(fakeRecord(it))
				return 0
			}
			if os.Getenv("FAKE_SEC_DENY_READ") == "1" {
				fmt.Fprintln(os.Stderr, "security: SecKeychainSearchCopyNext: denegado")
				return 51
			}
			if os.Getenv("FAKE_SEC_HEX") == "1" {
				fmt.Println(hex.EncodeToString([]byte(it.Data)))
			} else {
				fmt.Println(it.Data)
			}
			return 0
		}
		fmt.Fprintln(os.Stderr, "security: SecKeychainSearchCopyNext: The specified item could not be found in the keychain.")
		return errSecItemNotFound
	case "dump-keychain":
		if flags["-d"] {
			return 99 // copysse nunca debe pedir los secretos al listar
		}
		fmt.Print(fakeRecord(fakeItem{Service: "Wi-Fi casa", Account: "u"}))
		fmt.Print("keychain: \"/Library/Keychains/System.keychain\"\nversion: 512\nclass: \"inet\"\nattributes:\n    \"svce\"<blob>=\"Claude Code-credentials-inet\"\n")
		for _, it := range items {
			fmt.Print(fakeRecord(it))
		}
		return 0
	case "add-generic-password":
		if os.Getenv("FAKE_SEC_ADD_FAIL") == "1" {
			return 45
		}
		data := opts["-w"]
		if x, ok := opts["-X"]; ok {
			b, err := hex.DecodeString(x)
			if err != nil {
				return 2
			}
			data = string(b)
		}
		for i, it := range items {
			if it.Service == opts["-s"] && it.Account == opts["-a"] {
				if !flags["-U"] {
					return 45
				}
				items[i].Data = data
				fakeSave(items)
				return 0
			}
		}
		fakeSave(append(items, fakeItem{Service: opts["-s"], Account: opts["-a"], Data: data}))
		return 0
	}
	return 2
}

// fakeSecurity crea un adaptador con el Llavero activado sobre el
// `security` falso y un HOME aislado. Devuelve el adaptador, la carpeta del
// estado del falso y el HOME.
func fakeSecurity(t *testing.T, items ...fakeItem) (*Tool, string, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("el security falso es un script de shell")
	}
	base := isolate(t)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	secDir := t.TempDir()
	script := "#!/bin/sh\nexec \"" + exe + "\" \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "security"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("COPYSSE_FAKE_SECURITY", "1")
	t.Setenv("FAKE_SEC_DIR", secDir)
	for _, k := range []string{"FAKE_SEC_ADD_FAIL", "FAKE_SEC_DENY_READ", "FAKE_SEC_HEX", EnvConfigDir} {
		t.Setenv(k, "")
	}
	t.Setenv("USER", "u")
	tool := newTestTool(t, nil)
	tool.kc = keychain{enabled: true, bin: "security", timeout: 30 * time.Second, lineMax: 4000}
	if items != nil {
		fakeSaveAt(t, secDir, items...)
	}
	return tool, secDir, filepath.Join(base, "home")
}

func fakeSaveAt(t *testing.T, dir string, items ...fakeItem) {
	t.Helper()
	b, _ := json.Marshal(items)
	if err := os.WriteFile(filepath.Join(dir, "items.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func fakeItems(t *testing.T, secDir string) []fakeItem {
	t.Helper()
	var items []fakeItem
	b, err := os.ReadFile(filepath.Join(secDir, "items.json"))
	if err != nil {
		return nil
	}
	if err := json.Unmarshal(b, &items); err != nil {
		t.Fatal(err)
	}
	return items
}

func fakeLog(secDir, name string) string {
	b, _ := os.ReadFile(filepath.Join(secDir, name))
	return string(b)
}

// assertArgvClean comprueba que ningún argv de `security` llevó secretos.
func assertArgvClean(t *testing.T, secDir string, secrets ...string) {
	t.Helper()
	argv := fakeLog(secDir, "argv.log")
	for _, s := range secrets {
		if strings.Contains(argv, s) || strings.Contains(argv, hex.EncodeToString([]byte(s))) {
			t.Fatalf("el secreto %q apareció en argv de security:\n%s", s, argv)
		}
	}
	for _, line := range strings.Split(strings.TrimSpace(argv), "\n") {
		args := strings.Split(line, "\x1f")
		for _, a := range args {
			if a == "-w" && args[0] != "find-generic-password" || a == "-X" || a == "-d" {
				t.Fatalf("argv con %s: %q", a, line)
			}
		}
	}
}

const fullCreds = `{"claudeAiOauth":{"accessToken":"at-kc","refreshToken":"rt-kc"},"mcpOAuth":{"srv":"secreto-mcp"}}`

func hashed(dir string) string {
	sum := sha256.Sum256([]byte(dir))
	return keychainBaseService + "-" + hex.EncodeToString(sum[:])[:8]
}

func acct(home string) domain.Account {
	return domain.Account{Tool: domain.ToolClaude, Name: "x", Home: home}
}

func TestKeychainReadDefault(t *testing.T) {
	tool, sec, home := fakeSecurity(t, fakeItem{Service: keychainBaseService, Account: "u", Data: fullCreds})
	cfg := filepath.Join(home, ".claude")
	got, loc, err := tool.readCredentials(bgc, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"claudeAiOauth":{"accessToken":"at-kc","refreshToken":"rt-kc"}}` {
		t.Fatalf("leído: %s", got)
	}
	if loc.Kind != KindKeychain || loc.Service != keychainBaseService || loc.Account != "u" || !loc.Exists {
		t.Fatalf("ubicación: %+v", loc)
	}
	if s := loc.String(); !strings.Contains(s, "EXPERIMENTAL") || strings.Contains(s, "at-kc") {
		t.Fatalf("String: %s", s)
	}
	if _, loc, err := tool.readCredentials(bgc, ""); err != nil || loc.Kind != KindKeychain {
		t.Fatalf("vacío: %+v %v", loc, err)
	}
	t.Setenv("FAKE_SEC_HEX", "1")
	if got2, _, err := tool.readCredentials(bgc, cfg); err != nil || string(got2) != string(got) {
		t.Fatalf("hex: %s %v", got2, err)
	}
	assertArgvClean(t, sec)
}

func TestKeychainWriteMergesAndBacksUp(t *testing.T) {
	tool, sec, home := fakeSecurity(t, fakeItem{Service: keychainBaseService, Account: "otro", Data: fullCreds})
	cfg := filepath.Join(home, ".claude")
	nuevo := `{"claudeAiOauth":{"accessToken":"at-nuevo","refreshToken":"rt-nuevo"},"mcpOAuth":{"srv":"no-viaja"}}`
	res, err := tool.writeCredentials(bgc, cfg, []byte(nuevo))
	if err != nil || len(res.Warnings) != 0 || res.Location.Kind != KindKeychain || res.Location.Account != "otro" {
		t.Fatalf("resultado: %+v %v", res, err)
	}
	items := fakeItems(t, sec)
	var got map[string]map[string]string
	if len(items) != 1 || json.Unmarshal([]byte(items[0].Data), &got) != nil {
		t.Fatalf("entradas: %+v", items)
	}
	if got["claudeAiOauth"]["accessToken"] != "at-nuevo" || got["mcpOAuth"]["srv"] != "secreto-mcp" {
		t.Fatalf("fusión: %s", items[0].Data)
	}
	if old, err := os.ReadFile(res.Backup); err != nil || string(old) != fullCreds {
		t.Fatalf("respaldo: %q %v", old, err)
	}
	if fi, _ := os.Stat(res.Backup); fi.Mode().Perm() != 0o600 {
		t.Errorf("permisos del respaldo: %o", fi.Mode().Perm())
	}
	if exists(credentialsPath(cfg)) {
		t.Fatal("no debía crear el archivo")
	}
	if !strings.Contains(fakeLog(sec, "stdin.log"), hex.EncodeToString([]byte(`"at-nuevo"`))) {
		t.Fatal("el secreto no llegó por stdin")
	}
	assertArgvClean(t, sec, "at-nuevo", "rt-nuevo", "secreto-mcp")
}

func TestKeychainWriteNewEntry(t *testing.T) {
	tool, sec, home := fakeSecurity(t)
	res, err := tool.writeCredentials(bgc, filepath.Join(home, ".claude"), []byte(sampleCreds))
	if err != nil || res.Backup != "" || res.Location.Kind != KindKeychain {
		t.Fatalf("%+v %v", res, err)
	}
	items := fakeItems(t, sec)
	if len(items) != 1 || items[0].Service != keychainBaseService || items[0].Account != "u" || items[0].Data != sampleCreds {
		t.Fatalf("entradas: %+v", items)
	}
	assertArgvClean(t, sec, "at-123", "rt-456")
}

func TestKeychainHashedDir(t *testing.T) {
	tool, sec, home := fakeSecurity(t)
	cfg := filepath.Join(home, ".claude-trabajo")
	svc := hashed(cfg)
	if g := hashedServiceGuesses(cfg); g[0] != svc {
		t.Fatalf("deducido: %v", g)
	}
	fakeSaveAt(t, sec, fakeItem{Service: keychainBaseService, Account: "u", Data: fullCreds},
		fakeItem{Service: svc, Account: "u", Data: sampleCreds})
	got, loc, err := tool.readCredentials(bgc, cfg)
	if err != nil || string(got) != sampleCreds || loc.Service != svc {
		t.Fatalf("%s %+v %v", got, loc, err)
	}
	t.Setenv(EnvConfigDir, filepath.Join(home, ".claude"))
	if isDefaultConfigDir(filepath.Join(home, ".claude")) {
		t.Fatal("con CLAUDE_CONFIG_DIR no es la principal")
	}
}

func TestKeychainAmbiguous(t *testing.T) {
	tool, sec, home := fakeSecurity(t,
		fakeItem{Service: keychainBaseService, Account: "u", Data: fullCreds},
		fakeItem{Service: keychainBaseService + "-deadbeef", Account: "u", Data: sampleCreds})
	cfg := filepath.Join(home, ".claude-otra")
	var amb *AmbiguousServiceError
	_, _, err := tool.readCredentials(bgc, cfg)
	if !errors.As(err, &amb) || !strings.Contains(err.Error(), KeychainServiceEnv) ||
		!strings.Contains(err.Error(), "deadbeef") || strings.Contains(err.Error(), "at-123") {
		t.Fatalf("lectura: %v", err)
	}
	if _, err := tool.writeCredentials(bgc, cfg, []byte(sampleCreds)); !errors.As(err, &amb) {
		t.Fatalf("escritura: %v", err)
	}
	if _, err := tool.CredentialsLocation(bgc, acct(cfg)); !errors.As(err, &amb) {
		t.Fatalf("ubicación: %v", err)
	}
	if exists(credentialsPath(cfg)) {
		t.Fatal("con ambigüedad no se escribe nada")
	}
	t.Setenv(KeychainServiceEnv, "No existe, "+keychainBaseService+"-deadbeef")
	got, loc, err := tool.readCredentials(bgc, cfg)
	if err != nil || string(got) != sampleCreds || loc.Service != keychainBaseService+"-deadbeef" ||
		!strings.Contains(loc.Source, KeychainServiceEnv) {
		t.Fatalf("con variable: %s %+v %v", got, loc, err)
	}
	t.Setenv(KeychainServiceEnv, "Servicio nuevo")
	if res, err := tool.writeCredentials(bgc, cfg, []byte(sampleCreds)); err != nil || res.Location.Service != "Servicio nuevo" {
		t.Fatalf("nuevo con variable: %+v %v", res, err)
	}
	assertArgvClean(t, sec, "at-123", "rt-456", "at-kc")
}

func TestKeychainUnconfirmedUsesFile(t *testing.T) {
	tool, sec, home := fakeSecurity(t)
	cfg := filepath.Join(home, ".claude-nueva")
	if loc, err := tool.CredentialsLocation(bgc, acct(cfg)); err != nil || loc.Kind != KindFile || loc.Exists {
		t.Fatalf("ubicación antes: %+v %v", loc, err)
	}
	if _, _, err := tool.readCredentials(bgc, cfg); err == nil || !strings.Contains(err.Error(), KeychainServiceEnv) {
		t.Fatalf("sin credenciales: %v", err)
	}
	res, err := tool.writeCredentials(bgc, cfg, []byte(sampleCreds))
	if err != nil || res.Location.Kind != KindFile || len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0].Text, "EXPERIMENTAL") {
		t.Fatalf("%+v %v", res, err)
	}
	if len(fakeItems(t, sec)) != 0 {
		t.Fatal("no debía escribir en el Llavero")
	}
	got, loc, err := tool.readCredentials(bgc, cfg)
	if err != nil || string(got) != sampleCreds || loc.Kind != KindFile || loc.Path != credentialsPath(cfg) {
		t.Fatalf("lectura del archivo: %+v %v", loc, err)
	}
}

func TestKeychainWriteFailureFallsBackToFile(t *testing.T) {
	tool, sec, home := fakeSecurity(t, fakeItem{Service: keychainBaseService, Account: "u", Data: fullCreds})
	t.Setenv("FAKE_SEC_ADD_FAIL", "1")
	cfg := filepath.Join(home, ".claude")
	res, err := tool.writeCredentials(bgc, cfg, []byte(sampleCreds))
	if err != nil || len(res.Warnings) != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	w := res.Warnings[0].Text
	if !strings.Contains(w, "Llavero") || !strings.Contains(w, "conserva la entrada anterior") ||
		!strings.Contains(w, "respaldado") || strings.Contains(w, "at-123") || strings.Contains(w, "at-kc") {
		t.Fatalf("aviso: %s", w)
	}
	if read(t, credentialsPath(cfg)) != sampleCreds || fakeItems(t, sec)[0].Data != fullCreds {
		t.Fatal("debía escribir el archivo y no cambiar el Llavero")
	}
	assertArgvClean(t, sec, "at-123", "rt-456")
}

func TestKeychainTooLongFallsBack(t *testing.T) {
	tool, sec, home := fakeSecurity(t)
	tool.kc.lineMax = 100
	res, err := tool.writeCredentials(bgc, filepath.Join(home, ".claude"), []byte(sampleCreds))
	if err != nil || res.Location.Kind != KindFile || len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0].Text, "ps") {
		t.Fatalf("%+v %v", res, err)
	}
	if fakeLog(sec, "stdin.log") != "" {
		t.Fatal("no debía llamar a security -i")
	}
	assertArgvClean(t, sec, "at-123", "rt-456")
}

func TestKeychainReadFallbacks(t *testing.T) {
	tool, sec, home := fakeSecurity(t)
	cfg := filepath.Join(home, ".claude")
	write(t, credentialsPath(cfg), fullCreds)
	if got, loc, err := tool.readCredentials(bgc, cfg); err != nil || loc.Kind != KindFile || strings.Contains(string(got), "mcpOAuth") {
		t.Fatalf("sin entrada: %s %+v %v", got, loc, err)
	}
	fakeSaveAt(t, sec, fakeItem{Service: keychainBaseService, Account: "u", Data: sampleCreds})
	t.Setenv("FAKE_SEC_DENY_READ", "1")
	if _, loc, err := tool.readCredentials(bgc, cfg); err != nil || loc.Kind != KindFile {
		t.Fatalf("denegado: %+v %v", loc, err)
	}
	_ = os.Remove(credentialsPath(cfg))
	if _, _, err := tool.readCredentials(bgc, cfg); err == nil || !strings.Contains(err.Error(), "51") {
		t.Fatalf("denegado sin archivo: %v", err)
	}
	tool.kc.bin = filepath.Join(sec, "no-existe")
	write(t, credentialsPath(cfg), fullCreds)
	if _, loc, err := tool.readCredentials(bgc, cfg); err != nil || loc.Kind != KindFile {
		t.Fatalf("sin security: %+v %v", loc, err)
	}
	res, err := tool.writeCredentials(bgc, cfg, []byte(sampleCreds))
	if err != nil || res.Location.Kind != KindFile || len(res.Warnings) != 1 || res.Backup == "" {
		t.Fatalf("escritura sin security: %+v %v", res, err)
	}
}

func TestCredentialsLocationNoSecrets(t *testing.T) {
	tool, sec, home := fakeSecurity(t)
	cfg := filepath.Join(home, ".claude")
	loc, err := tool.CredentialsLocation(bgc, acct(cfg))
	if err != nil || loc.Kind != KindKeychain || loc.Exists || !strings.Contains(loc.String(), "aún sin entrada") {
		t.Fatalf("sin entrada: %+v %v", loc, err)
	}
	fakeSaveAt(t, sec, fakeItem{Service: keychainBaseService, Account: "u", Data: sampleCreds})
	if loc, err = tool.CredentialsLocation(bgc, acct(cfg)); err != nil || !loc.Exists || loc.Account != "u" {
		t.Fatalf("con entrada: %+v %v", loc, err)
	}
	if strings.Contains(fakeLog(sec, "argv.log"), "-w") {
		t.Fatal("CredentialsLocation no debe leer el secreto")
	}
	tool.kc.enabled = false
	if loc, err = tool.CredentialsLocation(bgc, acct(cfg)); err != nil || loc.Kind != KindFile || loc.Path != credentialsPath(cfg) {
		t.Fatalf("sin Llavero: %+v %v", loc, err)
	}
}

func TestParseKeychainRecords(t *testing.T) {
	out := `keychain: "/k"
class: "genp"
attributes:
    "acct"<blob>=0x75FF00  "u\377\000"
    "svce"<blob>="Claude Code-credentials \"x\" \101"
keychain: "/k"
class: "genp"
attributes:
    "acct"<blob>=<NULL>
    "svce"<blob>=0x436C61756465  "Claude"
`
	r := parseKeychainRecords([]byte(out))
	if len(r) != 2 || r[0].Class != "genp" || r[0].Account != "u\xff" || r[0].Service != `Claude Code-credentials "x" A` ||
		r[1].Account != "" || r[1].Service != "Claude" {
		t.Fatalf("%+v", r)
	}
}

func TestSecurityQuote(t *testing.T) {
	if q, err := securityQuote("Claude Code-credentials"); err != nil || q != `"Claude Code-credentials"` {
		t.Fatalf("%q %v", q, err)
	}
	for _, s := range []string{"", `a"b`, `a\b`, "a\nb"} {
		if _, err := securityQuote(s); err == nil {
			t.Errorf("se esperaba error con %q", s)
		}
	}
}
