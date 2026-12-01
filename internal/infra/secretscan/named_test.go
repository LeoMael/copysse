package secretscan

import (
	"context"
	"testing"

	"copysse/internal/app"
)

// F2: de un archivo con nombre de secretos que es documentación o código
// decide su contenido, así que se miran más formas que en los demás.
func TestNamedFiles(t *testing.T) {
	found := func(name, text string) bool {
		got, err := Scanner{SkipExamples: true}.ScanSecrets(context.Background(), []app.ExportEntry{{Dst: name, Data: []byte(text)}})
		if err != nil {
			t.Fatal(err)
		}
		return len(got) > 0
	}
	for _, text := range []string{`password = "hunter2"`, "DB_PASS=hunter2\r\n", "export PASSWORD=hunter2", "const s = {secret:'hunter2'}",
		`"db_password" => "hunter2"`, "curl -H 'Authorization: Bearer eyJPRUEBAxNOxREAL.eyJ0'", "postgres://u:p@h/db", "PASS_DB=hunter2; x"} {
		for _, name := range []string{"secrets.sh", "references/secrets.md", "scripts/credentials.py"} {
			if !found(name, text) {
				t.Errorf("%s: %s no cuenta", name, text)
			}
		}
		if found("SKILL.md", text) {
			t.Errorf("SKILL.md: %s cuenta", text)
		}
	}
	for _, text := range []string{`password = "your-password"`, "DB_PASS=$DB_PASS", "PASSWORD=get_password()", `token = os.environ["TOKEN"]`,
		"Authorization: Bearer <token>", "Authorization: Bearer $TOKEN", "postgres://user:password@localhost/db", "https://example.com:8080/a",
		"the password: keep it safe", `secret: ""`, "def load_secret(token=None):", "postgres://$U:$P@h", "Bearer your-access-token-here"} {
		if found("references/secrets.md", text) {
			t.Errorf("%s cuenta", text)
		}
	}
}
