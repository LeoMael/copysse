package codex

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func rewriteString(t *testing.T, in, srcCwd, dstCwd, srcRoot, dstRoot string) (string, int, int) {
	t.Helper()
	var out bytes.Buffer
	st, err := cwdRewrite(srcCwd, dstCwd, srcRoot, dstRoot)(&out, strings.NewReader(in))
	if err != nil {
		t.Fatalf("rewrite(%q): %v", in, err)
	}
	return out.String(), st.Changed, st.Invalid
}

func TestCwdRewrite(t *testing.T) {
	in := `{"type":"turn_context", "payload":{"cwd":"/a/proj","x":"/a/proj","sandbox_policy":{"writable_roots":["/a/proj/sub","/a/projX","/tmp"]},` +
		`"permission_profile":{"file_system":{"entries":[{"path":{"path":"/a/proj"}},{"path":{"kind":"x"}},{"path":{"path":7}}]}}}}`
	want := `{"type":"turn_context", "payload":{"cwd":"/b/nuevo","x":"/a/proj","sandbox_policy":{"writable_roots":["/b/nuevo/sub","/a/projX","/tmp"]},` +
		`"permission_profile":{"file_system":{"entries":[{"path":{"path":"/b/nuevo"}},{"path":{"kind":"x"}},{"path":{"path":7}}]}}}}`
	if out, n, _ := rewriteString(t, in, "/a/proj", "/b/nuevo", "/a/proj", "/b/nuevo"); out != want || n != 1 {
		t.Errorf("turn_context:\n got %s (%d)\nwant %s", out, n, want)
	}

	// URI file:// y textos libres intactos; destino Windows.
	in = `{"type":"event_msg","payload":{"type":"item_completed","item":{"cwd":"file:///a/proj/sub","command":["ls","/a/proj"]}}}`
	out, _, _ := rewriteString(t, in, "/a/proj", "/b/nuevo", "/a/proj", "/b/nuevo")
	if !strings.Contains(out, `"cwd":"file:///b/nuevo/sub"`) || !strings.Contains(out, `["ls","/a/proj"]`) {
		t.Errorf("URI: %s", out)
	}
	out, _, _ = rewriteString(t, in, "/a/proj", `C:\w\p`, "/a/proj", `C:\w\p`)
	if !strings.Contains(out, `"cwd":"file:///C:/w/p/sub"`) {
		t.Errorf("URI a Windows: %s", out)
	}

	// Raíz del proyecto para subcarpetas, y caracteres que hay que escapar.
	out, _, _ = rewriteString(t, `{"payload":{"cwd":"/r/x/y","thread_settings":{"cwd":"/r/z"}}}`, "/r/x", "/d/x", "/r", "/d")
	if out != `{"payload":{"cwd":"/d/x/y","thread_settings":{"cwd":"/d/z"}}}` {
		t.Errorf("raíz: %s", out)
	}
	out, _, _ = rewriteString(t, `{"payload":{"cwd":"/a/proj"}}`, "/a/proj", `/b/"<raro>`, "/a/proj", "/b")
	var v struct{ Payload struct{ Cwd string } }
	if json.Unmarshal([]byte(out), &v) != nil || v.Payload.Cwd != `/b/"<raro>` {
		t.Errorf("escape: %s", out)
	}
}

func TestCwdRewriteEndings(t *testing.T) {
	in := "{\"payload\":{\"cwd\":\"/a\"}}\r\nroto{\n{\"payload\":{\"cwd\":\"/z\"}}"
	out, n, bad := rewriteString(t, in, "/a", "/b", "/a", "/b")
	if n != 1 || bad != 1 || out != "{\"payload\":{\"cwd\":\"/b\"}}\r\nroto{\n{\"payload\":{\"cwd\":\"/z\"}}" {
		t.Errorf("salida %q (%d cambios, %d inválidas)", out, n, bad)
	}
}
