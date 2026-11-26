package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/infra/secret"
)

func TestAuthExportImportToken(t *testing.T) {
	home, _ := authEnv(t)
	writeToken(t, "", goodToken)
	file := filepath.Join(home, "usb", "t.copysse-auth")
	mustMkdir(t, filepath.Dir(file))
	pass := "frase-de-paso-larga\n"
	pipeStdin(t, pass+pass)
	out, err := runOut(t, "auth", "export", "--mode", "token", "-o", file, "-y")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	noSecrets(t, out)
	fi, err := os.Stat(file)
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("archivo: %v %v", fi, err)
	}
	if enc, _ := os.ReadFile(file); bytes.Contains(enc, []byte(goodToken)) || !bytes.HasPrefix(enc, []byte("-----BEGIN AGE")) {
		t.Fatal("el archivo no está cifrado y armado")
	}
	pipeStdin(t, pass+pass)
	if _, err := runOut(t, "auth", "export", "--mode", "token", "-o", file, "-y"); err == nil {
		t.Fatal("se esperaba error al pisar")
	}
	// Sin --mode es creds (Copiar mi sesión): aquí no hay credenciales que copiar,
	// aunque sí haya llave; la llave solo viaja si se pide.
	pipeStdin(t, pass+pass)
	if _, err := runOut(t, "auth", "export", "-o", filepath.Join(home, "sin-modo.copysse-auth"), "-y"); err == nil {
		t.Fatal("sin --mode exportó la llave: el modo por defecto es creds")
	}

	// Otro "equipo": HOME nuevo.
	authEnv(t)
	addAccount(t, "work")
	pipeStdin(t, "otra-frase-incorrecta\n")
	if _, err := runOut(t, "auth", "import", file, "--account", "work", "-y"); err == nil {
		t.Fatal("frase incorrecta: se esperaba error")
	}
	pipeStdin(t, pass)
	if out, err = runOut(t, "auth", "import", file, "--account", "work", "-y"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	noSecrets(t, out)
	if got, _ := readToken("work"); got != goodToken {
		t.Fatalf("token importado: %q", got)
	}
	if !strings.Contains(out, "Recuerda borrar") || !strings.Contains(out, "Siguientes pasos") {
		t.Errorf("falta el recordatorio de borrar o los pasos:\n%s", out)
	}
}

func TestAuthExportImportCreds(t *testing.T) {
	home, _ := authEnv(t)
	cfg := filepath.Join(home, ".claude")
	mustMkdir(t, cfg)
	os.WriteFile(filepath.Join(cfg, ".credentials.json"), []byte(testCreds), 0o600)
	file := filepath.Join(home, "c.copysse-auth")
	pass := "frase-de-paso-larga\n"
	pipeStdin(t, pass+pass)
	// Sin --mode: creds (Copiar mi sesión) es el modo por defecto.
	out, err := runOut(t, "auth", "export", "-o", file, "-y")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if strings.Count(out, "comparten la sesión") != 1 || !strings.Contains(out, "se queda fuera") {
		t.Errorf("el aviso de Copiar mi sesión debe salir una vez:\n%s", out)
	}

	home2, _ := authEnv(t)
	a := addAccount(t, "work")
	mustMkdir(t, a.Home)
	os.WriteFile(filepath.Join(a.Home, ".credentials.json"), []byte(`{"claudeAiOauth":{"accessToken":"viejo","refreshToken":"viejo"}}`), 0o600)
	writeToken(t, "work", "sk-ant-oat01-otro")
	pipeStdin(t, pass)
	// work ya tiene sesión, pero --account la nombra: con -y se elige la
	// recomendada, reemplazarla (con respaldo), como en auth receive.
	if out, err = runOut(t, "auth", "import", file, "--account", "work", "-y"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	noSecrets(t, out)
	if got, _ := os.ReadFile(filepath.Join(a.Home, ".credentials.json")); !strings.Contains(string(got), "at-secreto") {
		t.Fatalf("credenciales no escritas: %s", got)
	}
	backups, _ := filepath.Glob(filepath.Join(home2, ".local", "state", "copysse", "backups", "*", "*credentials.json"))
	if len(backups) != 1 {
		t.Fatalf("respaldos: %v", backups)
	}
	if b, _ := os.ReadFile(backups[0]); !strings.Contains(string(b), "viejo") {
		t.Error("el respaldo no tiene las credenciales anteriores")
	}
	if acc, _ := getAccount(t, "work"); acc.AuthMode != domain.AuthCreds {
		t.Errorf("modo: %q", acc.AuthMode)
	}
	if _, ok := getAccount(t, "2"); ok {
		t.Error("reemplazar creó una cuenta nueva")
	}
	// La llave guardada tendría prioridad sobre las credenciales: con -y se
	// elige la recomendada, olvidarla (con respaldo), y ya no hay aviso.
	if !strings.Contains(out, "Olvidar la llave") || !strings.Contains(out, "Llave guardada olvidada") ||
		strings.Contains(out, "tiene además un token guardado") {
		t.Errorf("la llave guardada no se olvidó:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(home2, ".config", "copysse", "tokens", "claude-work")); !os.IsNotExist(err) {
		t.Errorf("el token sigue guardado: %v", err)
	}
	tokBackups, _ := filepath.Glob(filepath.Join(home2, ".local", "state", "copysse", "backups", "*", "claude-work.token"))
	if len(tokBackups) != 1 {
		t.Fatalf("respaldo de la llave: %v", tokBackups)
	}
	if b, _ := os.ReadFile(tokBackups[0]); !strings.Contains(string(b), "sk-ant-oat01-otro") {
		t.Error("el respaldo no tiene la llave anterior")
	}
}

// Sin --account la cuenta de destino sale del archivo: si ya tiene sesión
// y no se saben los emails, con -y se agrega como la cuenta nueva 2.
func TestAuthImportDefaultTargetAddsNew(t *testing.T) {
	home, _ := authEnv(t)
	cfg := filepath.Join(home, ".claude")
	mustMkdir(t, cfg)
	os.WriteFile(filepath.Join(cfg, ".credentials.json"), []byte(testCreds), 0o600)
	file := filepath.Join(home, "c.copysse-auth")
	pass := "frase-de-paso-larga\n"
	pipeStdin(t, pass+pass)
	if out, err := runOut(t, "auth", "export", "--mode", "creds", "-o", file, "-y"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}

	home2, _ := authEnv(t)
	cfg2 := filepath.Join(home2, ".claude")
	mustMkdir(t, cfg2)
	os.WriteFile(filepath.Join(cfg2, ".credentials.json"), []byte(`{"claudeAiOauth":{"accessToken":"viejo","refreshToken":"viejo"}}`), 0o600)
	pipeStdin(t, pass)
	out, err := runOut(t, "auth", "import", file, "-y")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	noSecrets(t, out)
	if got, _ := os.ReadFile(filepath.Join(home2, ".claude-2", ".credentials.json")); !strings.Contains(string(got), "at-secreto") {
		t.Fatalf("credenciales no escritas en la cuenta nueva: %s\n%s", got, out)
	}
	if got, _ := os.ReadFile(filepath.Join(cfg2, ".credentials.json")); !strings.Contains(string(got), "viejo") {
		t.Fatalf("la principal cambió: %s", got)
	}
	if acc, ok := getAccount(t, "2"); !ok || acc.Command != "claude2" || acc.AuthMode != domain.AuthCreds {
		t.Errorf("cuenta nueva: %+v %v", acc, ok)
	}
	if backups, _ := filepath.Glob(filepath.Join(home2, ".local", "state", "copysse", "backups", "*", "*credentials.json")); len(backups) != 0 {
		t.Fatalf("respaldos: %v", backups)
	}
	if !strings.Contains(out, "Agregar como cuenta nueva") || !strings.Contains(out, "Usa `claude2`") {
		t.Errorf("falta la opción elegida o el comando de la cuenta nueva:\n%s", out)
	}
}

// Sin terminal y sin -y, la elección se cancela con la pista de -y.
func TestAuthImportChoiceNoTTY(t *testing.T) {
	home, _ := authEnv(t)
	cfg := filepath.Join(home, ".claude")
	mustMkdir(t, cfg)
	os.WriteFile(filepath.Join(cfg, ".credentials.json"), []byte(testCreds), 0o600)
	file := filepath.Join(home, "c.copysse-auth")
	pass := "frase-de-paso-larga\n"
	pipeStdin(t, pass+pass)
	if out, err := runOut(t, "auth", "export", "--mode", "creds", "-o", file, "-y"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	pipeStdin(t, pass)
	out, err := runOut(t, "auth", "import", file, "--account", "default")
	if err == nil || !strings.Contains(err.Error(), "-y") {
		t.Fatalf("se esperaba cancelar con la pista de -y: %v\n%s", err, out)
	}
	// --account la nombra: la recomendada es reemplazarla.
	if !strings.Contains(out, "1) Reemplazar `claude` (recomendada)\n") || !strings.Contains(out, "2) Agregar como cuenta nueva (`claude2`)\n") ||
		!strings.Contains(out, "3) Cancelar\n") {
		t.Errorf("falta el menú numerado:\n%s", out)
	}
	if _, ok := getAccount(t, "2"); ok {
		t.Error("se creó una cuenta al cancelar")
	}
}

func TestAuthSendAndReceive(t *testing.T) {
	_, logs := authEnv(t)
	writeToken(t, "", goodToken)
	out, err := runOut(t, "auth", "send", "user@otro", "--mode", "token", "--remote-account", "work", "--remote-bin", "~/bin/my copysse", "-y")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	noSecrets(t, out)
	if !strings.Contains(out, "remoto: ok") || !strings.Contains(out, "Enviado a user@otro") {
		t.Errorf("salida:\n%s", out)
	}
	argv, _ := os.ReadFile(filepath.Join(logs, "ssh-argv"))
	// Delante del destino solo van las opciones fijas de infra/remote (sin reenvíos).
	if want := "\n--\nuser@otro\n~/'bin/my copysse'\nauth\nreceive\n--account\nwork\n"; !strings.HasSuffix(string(argv), want) ||
		!strings.HasPrefix(string(argv), "-a\n-x\n") {
		t.Fatalf("argv de ssh:\n%q\nse esperaba …%q", argv, want)
	}
	in, _ := os.ReadFile(filepath.Join(logs, "ssh-stdin"))
	p, err := secret.ParsePayload(bytes.TrimSpace(in))
	if err != nil || p.Data != goodToken || p.Mode != domain.AuthToken {
		t.Fatalf("carga por stdin: %v %v", p, err)
	}

	// Lado remoto: otro HOME, la carga llega por stdin.
	authEnv(t)
	addAccount(t, "work")
	setStdin(t, in)
	if out, err = runOut(t, "auth", "receive", "--account", "work"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	noSecrets(t, out)
	if got, _ := readToken("work"); got != goodToken {
		t.Fatalf("token recibido: %q", got)
	}
	// Basura por stdin: error sin aplicar nada.
	setStdin(t, []byte("no es json"))
	if _, err := runOut(t, "auth", "receive"); err == nil {
		t.Fatal("basura: se esperaba error")
	}
	if _, err := readToken(""); err == nil {
		t.Fatal("se instaló algo con una carga inválida")
	}
}

func TestAuthSendRejectsBadHost(t *testing.T) {
	authEnv(t)
	writeToken(t, "", goodToken)
	for _, h := range []string{"-oProxyCommand=x", "a b", "a;b"} {
		if _, err := runOut(t, "auth", "send", h, "-y"); err == nil {
			t.Errorf("host %q: se esperaba error", h)
		}
	}
	if _, err := runOut(t, "auth", "send", "h", "--remote-bin", "", "-y"); err == nil {
		t.Error("--remote-bin vacío sin error")
	}
}

// Sin --account, receive usa la cuenta de origen si existe aquí.
func TestAuthReceiveDefaultsToPayloadAccount(t *testing.T) {
	authEnv(t)
	plain := payload(t, "work", goodToken)
	setStdin(t, plain)
	if _, err := runOut(t, "auth", "receive"); err == nil || !strings.Contains(err.Error(), "--account") {
		t.Fatalf("cuenta de origen sin registrar: %v", err)
	}
	if _, err := readToken("default"); err == nil {
		t.Fatal("se instaló en la principal")
	}
	addAccount(t, "work")
	setStdin(t, plain)
	out, err := runOut(t, "auth", "receive")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got, _ := readToken("work"); got != goodToken {
		t.Fatalf("token en work: %q", got)
	}
	if strings.Contains(out, "\x1b") || !strings.Contains(out, "equipo?[31mrojo") {
		t.Fatalf("source_host sin limpiar:\n%q", out)
	}
	setStdin(t, payload(t, "", goodToken))
	if _, err := runOut(t, "auth", "receive"); err != nil {
		t.Fatal(err)
	}
	if got, _ := readToken("default"); got != goodToken {
		t.Fatalf("token en default: %q", got)
	}
}

// En modo creds solo viaja claudeAiOauth y al recibir se conservan las demás
// claves del destino.
func TestAuthCredsOnlyOAuthMerged(t *testing.T) {
	home, logs := authEnv(t)
	cfg := filepath.Join(home, ".claude")
	mustMkdir(t, cfg)
	full := strings.TrimSuffix(testCreds, "}") + `,"mcpOAuth":{"srv":"mcp-origen"}}`
	os.WriteFile(filepath.Join(cfg, ".credentials.json"), []byte(full), 0o600)
	// Sin --mode: creds (Copiar mi sesión) por defecto también en send.
	if out, err := runOut(t, "auth", "send", "otro", "-y"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	in, _ := os.ReadFile(filepath.Join(logs, "ssh-stdin"))
	if bytes.Contains(in, []byte("mcp-origen")) {
		t.Fatal("la carga lleva mcpOAuth")
	}
	if p, err := secret.ParsePayload(bytes.TrimSpace(in)); err != nil || p.Mode != domain.AuthCreds {
		t.Fatalf("modo por defecto de send: %v %v", p.Mode, err)
	}

	home2, _ := authEnv(t)
	dst := filepath.Join(home2, ".claude")
	mustMkdir(t, dst)
	os.WriteFile(filepath.Join(dst, ".credentials.json"), []byte(`{"claudeAiOauth":{"accessToken":"viejo","refreshToken":"viejo"},"mcpOAuth":{"srv":"mcp-destino"}}`), 0o600)
	setStdin(t, in)
	// Como `auth send`, con la cuenta indicada: ya tiene sesión, se reemplaza.
	if out, err := runOut(t, "auth", "receive", "--account", "default"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	got, _ := os.ReadFile(filepath.Join(dst, ".credentials.json"))
	if !strings.Contains(string(got), "mcp-destino") || !strings.Contains(string(got), "at-secreto") || strings.Contains(string(got), "viejo") {
		t.Fatalf("fusión: %s", got)
	}
	if backups, _ := filepath.Glob(filepath.Join(home2, ".local", "state", "copysse", "backups", "*", "*credentials.json")); len(backups) != 1 {
		t.Fatalf("respaldos: %v", backups)
	}
}
