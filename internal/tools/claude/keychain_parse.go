package claude

import (
	"encoding/hex"
	"strconv"
	"strings"
)

// keychainRecord son los metadatos de una entrada.
type keychainRecord struct{ Class, Service, Account string }

// parseKeychainRecords interpreta la salida de `security dump-keychain` o
// de `find-generic-password` sin -w:
//
//	keychain: "/Users/x/Library/Keychains/login.keychain-db"
//	class: "genp"
//	attributes:
//	    "acct"<blob>="x"
//	    "svce"<blob>="Claude Code-credentials"
func parseKeychainRecords(out []byte) []keychainRecord {
	var recs []keychainRecord
	var cur *keychainRecord
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "keychain:"):
			recs = append(recs, keychainRecord{})
			cur = &recs[len(recs)-1]
		case cur == nil:
		case strings.HasPrefix(line, "class:"):
			cur.Class = strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "class:")), `"`)
		case strings.HasPrefix(line, `"svce"<blob>=`):
			cur.Service = parseBlob(strings.TrimPrefix(line, `"svce"<blob>=`))
		case strings.HasPrefix(line, `"acct"<blob>=`):
			cur.Account = parseBlob(strings.TrimPrefix(line, `"acct"<blob>=`))
		}
	}
	return recs
}

// parseBlob interpreta el valor de un atributo: "texto", 0x<hex>  "texto" o
// <NULL>.
func parseBlob(v string) string {
	v = strings.TrimSpace(v)
	if strings.HasPrefix(v, "0x") {
		h := v[2:]
		if i := strings.IndexAny(h, " \t"); i >= 0 {
			h = h[:i]
		}
		if b, err := hex.DecodeString(h); err == nil {
			return strings.TrimRight(string(b), "\x00")
		}
		return ""
	}
	if len(v) < 2 || v[0] != '"' || v[len(v)-1] != '"' {
		return ""
	}
	return unescapeKeychain(v[1 : len(v)-1])
}

// unescapeKeychain deshace \\, \" y \ooo (octal) de la salida de security.
func unescapeKeychain(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != '\\' || i+1 >= len(s) {
			b.WriteByte(c)
			continue
		}
		if i+3 < len(s) {
			if n, err := strconv.ParseUint(s[i+1:i+4], 8, 8); err == nil {
				b.WriteByte(byte(n))
				i += 3
				continue
			}
		}
		b.WriteByte(s[i+1])
		i++
	}
	return b.String()
}
