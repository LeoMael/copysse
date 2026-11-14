package sys

import (
	"net/url"
	"strings"
)

// IsSafeHTTPS: rawURL es https, con host, sin usuario y sin espacios,
// comillas ni caracteres de control.
func IsSafeHTTPS(rawURL string) bool {
	if strings.ContainsFunc(rawURL, func(r rune) bool { return r <= ' ' || r == 0x7f || strings.ContainsRune("\"'<>`\\", r) }) {
		return false
	}
	p, err := url.Parse(rawURL)
	return err == nil && p.Scheme == "https" && p.Hostname() != "" && p.User == nil
}
