package bundle

import (
	"archive/tar"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
)

func TestExtractHandBuiltOK(t *testing.T) {
	files := map[string]string{"a.txt": "hola", "d/b.txt": "chau"}
	p := writeTar(t, []entry{
		{name: "a.txt", data: "hola"},
		{name: "d/b.txt", data: "chau"},
		{name: ManifestName, data: manifestFor(t, FormatVersion, files)},
	})
	dst := t.TempDir()
	if _, err := extractAll(p, dst); err != nil {
		t.Fatal(err)
	}
	if readFile(t, filepath.Join(dst, "d", "b.txt")) != "chau" {
		t.Error("contenido incorrecto")
	}
}

type rejectCase struct {
	nombre  string
	entries []entry
	errSub  string
}

func rejectCases(t *testing.T) []rejectCase {
	ok := map[string]string{"a.txt": "hola"}
	man := manifestFor(t, FormatVersion, ok)
	return []rejectCase{
		{"contenido alterado", []entry{{name: "a.txt", data: "holA"}, {name: ManifestName, data: man}}, "sha256"},
		{"archivo no listado", []entry{{name: "a.txt", data: "hola"}, {name: "extra.txt", data: "intruso"},
			{name: ManifestName, data: man}}, "no listado"},
		{"archivo listado ausente", []entry{{name: ManifestName, data: man}}, "falta"},
		{"sin manifiesto", []entry{{name: "a.txt", data: "hola"}}, "manifest"},
		{"manifiesto dañado", []entry{{name: "a.txt", data: "hola"}, {name: ManifestName, data: "{no es json"}}, "dañado"},
		{"manifiesto duplicado", []entry{
			{name: ManifestName, data: manifestFor(t, FormatVersion, map[string]string{"a.txt": "malo"})},
			{name: "a.txt", data: "hola"}, {name: ManifestName, data: man}}, "manifest"},
		{"ruta con ..", []entry{{name: "../x", data: "fuera"},
			{name: ManifestName, data: manifestFor(t, FormatVersion, map[string]string{"../x": "fuera"})}}, "ruta no válida"},
		{"ruta con .. intermedio", []entry{{name: "a/../../x", data: "fuera"}}, "ruta no válida"},
		{"ruta absoluta", []entry{{name: "/tmp/x", data: "fuera"}}, "ruta no válida"},
		{"ruta '.'", []entry{{name: ".", data: "x"}}, "ruta no válida"},
		{"enlace simbólico", []entry{{name: "enlace", typ: tar.TypeSymlink, link: "/etc/passwd"},
			{name: ManifestName, data: manifestFor(t, FormatVersion, nil)}}, "no permitida"},
		{"enlace duro", []entry{{name: "a.txt", data: "hola"}, {name: "duro", typ: tar.TypeLink, link: "a.txt"}}, "no permitida"},
		{"directorio", []entry{{name: "d/", typ: tar.TypeDir}}, "no permitida"},
		{"ruta duplicada", []entry{{name: "a.txt", data: "hola"}, {name: "a.txt", data: "hola"},
			{name: ManifestName, data: man}}, ""},
		{"versión de formato", []entry{{name: "a.txt", data: "hola"},
			{name: ManifestName, data: manifestFor(t, FormatVersion+1, ok)}}, "formato"},
		{"fallo tras escribir subdirectorios", []entry{{name: "d/e/b.txt", data: "chau"}, {name: "a.txt", data: "hola"},
			{name: "otro/c.txt", data: "x"}, {name: "../fuera", data: "x"}}, "ruta no válida"},
		{"sha incorrecto en subdirectorio", []entry{{name: "d/e/b.txt", data: "chau"},
			{name: ManifestName, data: manifestFor(t, FormatVersion, map[string]string{"d/e/b.txt": "otro"})}}, "sha256"},
		{"nombre reservado de Windows", []entry{{name: "a.txt", data: "hola"}, {name: "d/nul.txt", data: "x"}}, "ruta no válida"},
		{"dos puntos en la ruta", []entry{{name: "a.txt:flujo", data: "x"}}, "ruta no válida"},
	}
}

func TestExtractRejects(t *testing.T) {
	for _, c := range rejectCases(t) {
		t.Run(c.nombre, func(t *testing.T) {
			p := writeTar(t, c.entries)
			parent := t.TempDir()
			dst := filepath.Join(parent, "dst")
			if err := os.Mkdir(dst, 0o700); err != nil {
				t.Fatal(err)
			}
			_, err := extractAll(p, dst)
			if err == nil {
				t.Fatal("extractInto aceptó un paquete inválido")
			}
			if c.errSub != "" && !strings.Contains(err.Error(), c.errSub) {
				t.Errorf("error = %q, se esperaba que contuviera %q", err, c.errSub)
			}
			if ents, _ := os.ReadDir(parent); len(ents) != 1 {
				t.Errorf("se escribió fuera de dst: %v", ents)
			}
			if ents, err := os.ReadDir(dst); err != nil || len(ents) != 0 {
				t.Errorf("dst no quedó vacío tras el fallo: %v %v", ents, err)
			}
		})
	}
}

func TestExtractRequiresEmptyDir(t *testing.T) {
	files := map[string]string{"a.txt": "hola"}
	p := writeTar(t, []entry{
		{name: "a.txt", data: "hola"},
		{name: ManifestName, data: manifestFor(t, FormatVersion, files)},
	})
	dst := t.TempDir()
	writeFile(t, filepath.Join(dst, "previo.txt"), "no tocar")
	if _, err := extractAll(p, dst); err == nil || !strings.Contains(err.Error(), "no está vacío") {
		t.Errorf("dst no vacío: err = %v", err)
	}
	if ents, _ := os.ReadDir(dst); len(ents) != 1 || readFile(t, filepath.Join(dst, "previo.txt")) != "no tocar" {
		t.Errorf("extractInto modificó un dst no vacío: %v", ents)
	}
	missing := filepath.Join(t.TempDir(), "no-existe")
	if _, err := extractAll(p, missing); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("dst inexistente: err = %v", err)
	}
	if _, err := os.Stat(missing); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("extractInto creó el dst inexistente: %v", err)
	}
	file := filepath.Join(t.TempDir(), "archivo")
	writeFile(t, file, "x")
	if _, err := extractAll(p, file); err == nil {
		t.Error("dst archivo aceptado")
	}
}

func TestExtractNotGzip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "texto.copysse")
	writeFile(t, p, "esto no es un paquete")
	if _, err := extractAll(p, t.TempDir()); err == nil || !strings.Contains(err.Error(), "no es un paquete") {
		t.Errorf("err = %v", err)
	}
	if _, err := extractAll(filepath.Join(t.TempDir(), "no-existe"), t.TempDir()); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("paquete inexistente: err = %v", err)
	}
}

func TestExtractLimits(t *testing.T) {
	files := map[string]string{"a.txt": "hola", "b.txt": "chau!"}
	p := writeTar(t, []entry{
		{name: "a.txt", data: "hola"},
		{name: "b.txt", data: "chau!"},
		{name: ManifestName, data: manifestFor(t, FormatVersion, files)},
	})
	// Bytes: a.txt (4) cabe, b.txt (5) supera el total de 8: falla antes de
	// escribir b.txt y no deja nada.
	dst := t.TempDir()
	if _, err := extractInto(context.Background(), p, dst, 8, 100); err == nil || !strings.Contains(err.Error(), "descomprimido") {
		t.Errorf("límite de bytes: err = %v", err)
	}
	if ents, _ := os.ReadDir(dst); len(ents) != 0 {
		t.Errorf("quedaron archivos tras superar el límite: %v", ents)
	}
	dst = t.TempDir()
	if _, err := extractInto(context.Background(), p, dst, 1<<20, 2); err == nil || !strings.Contains(err.Error(), "demasiadas entradas") {
		t.Errorf("límite de entradas: err = %v", err)
	}
	if ents, _ := os.ReadDir(dst); len(ents) != 0 {
		t.Errorf("quedaron archivos tras superar el límite: %v", ents)
	}
	if _, err := extractInto(context.Background(), p, t.TempDir(), 1<<20, 3); err != nil {
		t.Errorf("dentro de los límites: %v", err)
	}
}

// Una extracción cancelada se para antes de la siguiente entrada y deja la
// carpeta de destino vacía; Extract borra además su carpeta temporal.
func TestExtractCanceled(t *testing.T) {
	b := testIO(t)
	src := t.TempDir()
	writeFile(t, filepath.Join(src, "a.jsonl"), "{}\n")
	pkg := filepath.Join(t.TempDir(), "p.copysse")
	if _, err := b.Write(context.Background(), pkg, appManifest(), []app.ExportEntry{{Src: filepath.Join(src, "a.jsonl"), Dst: "a.jsonl"}}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	dst := t.TempDir()
	if _, err := extractInto(ctx, pkg, dst, DefaultMaxBytes, DefaultMaxEntries); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	if ents, _ := os.ReadDir(dst); len(ents) != 0 {
		t.Errorf("quedaron archivos: %v", ents)
	}
	if _, err := b.Extract(ctx, pkg); !errors.Is(err, context.Canceled) {
		t.Errorf("Extract cancelado: %v", err)
	}
	if ents, _ := os.ReadDir(b.TempDir); len(ents) != 0 {
		t.Errorf("quedó la carpeta temporal: %v", ents)
	}
}
