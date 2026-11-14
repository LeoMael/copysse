package app

import (
	"context"
	"errors"
	"testing"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
)

type fakeProbe struct {
	res FileProbeResult
	err error
}

func (p fakeProbe) Probe(context.Context, string) (FileProbeResult, error) { return p.res, p.err }

func TestDetectFile(t *testing.T) {
	ctx := context.Background()
	src := apptest.Source[Tool]{newFullTool()}
	if _, err := NewFileDetector(src, nil); !errors.Is(err, ErrMisconfig) {
		t.Errorf("sin Probe: %v", err)
	}
	det := func(r FileProbeResult, err error) (*FileDetection, error) {
		d, _ := NewFileDetector(src, fakeProbe{r, err})
		return d.DetectFile(ctx, "/f")
	}
	m := &Manifest{Tool: domain.ToolClaude}
	if d, err := det(FileProbeResult{Kind: FileConversations, Manifest: m}, nil); err != nil || d.Kind != FileConversations ||
		!d.Known || len(d.Warnings) != 0 || d.Path != "/f" {
		t.Errorf("paquete conocido: %+v %v", d, err)
	}
	if d, _ := det(FileProbeResult{Kind: FileConversations, Manifest: &Manifest{Tool: "otra"}}, nil); d.Known ||
		len(d.Warnings) != 1 || d.Warnings[0].Code != domain.WarnToolMissing {
		t.Errorf("herramienta desconocida: %+v", d)
	}
	if d, _ := det(FileProbeResult{Kind: FileConversations}, nil); d.Kind != FileUnknown || d.Reason == "" {
		t.Errorf("sin manifiesto: %+v", d)
	}
	if d, _ := det(FileProbeResult{Kind: FileAccount}, nil); d.Kind != FileAccount {
		t.Errorf("cuenta: %+v", d)
	}
	if d, _ := det(FileProbeResult{Kind: "raro", Reason: "x"}, nil); d.Kind != FileUnknown || d.Reason != "x" {
		t.Errorf("desconocido: %+v", d)
	}
	if _, err := det(FileProbeResult{}, errFake); !errors.Is(err, errFake) {
		t.Errorf("error al leer: %v", err)
	}
}
