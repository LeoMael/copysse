package domain

import "testing"

func TestParseStoreSize(t *testing.T) {
	for in, want := range map[string]int64{"0": 0, "10G": 10 << 30, "500m": 500 << 20, "1T": 1 << 40, "64MiB": 64 << 20,
		"2gb": 2 << 30, " 100M ": 100 << 20, "67108864": 64 << 20} {
		if got, err := ParseStoreSize(in); err != nil || got != want {
			t.Errorf("%q: %d %v", in, got, err)
		}
	}
	for _, bad := range []string{"", "G", "-1G", "10X", "1M", "1.5G", "9999999999T", "10 G"} {
		if _, err := ParseStoreSize(bad); err == nil {
			t.Errorf("%q debería fallar", bad)
		}
	}
}
