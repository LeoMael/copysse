//go:build !windows

package sys

import (
	"context"
	"strings"
	"testing"
)

// Fuera de Windows solo se mira el PATH del proceso y se da la pista.
func TestUserPathUnix(t *testing.T) {
	u := UserPath{Getenv: func(string) string { return "/usr/bin:/h/.local/bin" }}
	if ok, err := u.Contains("/h/.local/bin"); !ok || err != nil {
		t.Errorf("Contains: %v %v", ok, err)
	}
	if ok, _ := u.Contains("/otra"); ok {
		t.Error("Contains de otra carpeta")
	}
	if u.CanAdd() {
		t.Error("CanAdd en Unix")
	}
	if _, err := u.PlanAdd(context.Background(), "/h/.local/bin"); err == nil {
		t.Error("PlanAdd en Unix")
	}
	if _, err := u.ApplyAdd(context.Background(), nil); err == nil {
		t.Error("ApplyAdd en Unix")
	}
	if !strings.Contains(u.Hint("/h/.local/bin"), `export PATH="/h/.local/bin:$PATH"`) {
		t.Error(u.Hint("/h/.local/bin"))
	}
}
