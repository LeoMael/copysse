package sys

import "testing"

func TestIsSafeHTTPS(t *testing.T) {
	ok := []string{"https://claude.ai/oauth/authorize?code=true&x=%2F", "https://a.b:8443/p"}
	bad := []string{"", "http://claude.ai", "file:///etc/passwd", "https://", "https://u:p@claude.ai/",
		"https://claude.ai/ x", "https://claude.ai/\x1b[31m", "javascript:alert(1)", "https://claude.ai/\"x"}
	for _, u := range ok {
		if !IsSafeHTTPS(u) {
			t.Errorf("IsSafeHTTPS(%q) = false", u)
		}
	}
	for _, u := range bad {
		if IsSafeHTTPS(u) {
			t.Errorf("IsSafeHTTPS(%q) = true", u)
		}
	}
}
