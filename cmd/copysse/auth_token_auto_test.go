package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// TestCLITokenUIOpenURL: la URL https se muestra con el aviso (copysse no
// abre el navegador); una que no es https no se muestra. Saneado el progreso.
func TestCLITokenUIOpenURL(t *testing.T) {
	const u = "https://claude.ai/oauth/authorize?code=true"
	var shown bytes.Buffer
	if err := (&cliTokenUI{out: &shown}).OpenURL(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	if s := shown.String(); !strings.Contains(s, u) || !strings.Contains(s, "Si no se abrió el navegador solo") {
		t.Errorf("salida %q", s)
	}
	var bad bytes.Buffer
	if err := (&cliTokenUI{out: &bad}).OpenURL(context.Background(), "http://claude.ai/x"); err == nil || bad.Len() != 0 {
		t.Errorf("http: err %v, salida %q", err, bad.String())
	}
	var out bytes.Buffer
	(&cliTokenUI{out: &out}).Progress(context.Background(), "Abriendo\x1b[31m")
	if strings.Contains(out.String(), "\x1b") {
		t.Errorf("progreso sin sanear: %q", out.String())
	}
}
