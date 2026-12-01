package jsonlog

import (
	"context"
	"fmt"
	"os"

	"copysse/internal/app"
	"copysse/internal/domain"
)

const (
	// MaxPage es cuántos mensajes caben en una página…
	MaxPage = 1000
	// …y maxPageBytes, cuánto texto.
	maxPageBytes = 4 << 20
)

// Parser convierte una línea en mensajes (N lo pone la página); false si la
// línea no se entiende. Puede guardar estado: recibe todas las líneas, en
// orden.
type Parser func(line []byte) ([]domain.ChatMessage, bool)

// ReadPage lee de path, línea a línea, la página p. Nunca guarda más de una
// página, por grande que sea el registro.
func ReadPage(ctx context.Context, path string, p app.TranscriptPage, parse Parser) (*domain.Transcript, error) {
	fi, err := os.Lstat(path)
	if err != nil {
		return nil, fmt.Errorf("leer la conversación: %w", err)
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%s no es un archivo normal", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("leer la conversación: %w", err)
	}
	defer f.Close()
	pg := newPage(p)
	skipped, err := Each(ctx, f, MaxLine, func(line []byte) error {
		ms, ok := parse(line)
		if !ok {
			pg.out.BadLines++
		}
		for _, m := range ms {
			if !pg.add(m) {
				return ErrStop
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("leer la conversación: %w", err)
	}
	pg.out.BadLines += skipped
	if !pg.out.More {
		pg.out.Total = pg.n
	}
	return pg.out, nil
}

// page acumula los mensajes pedidos.
type page struct {
	from, limit int
	last        bool // los últimos limit, no desde from
	n, bytes    int
	out         *domain.Transcript
}

func newPage(p app.TranscriptPage) *page {
	pg := &page{from: max(p.From, 1), limit: p.Limit, out: &domain.Transcript{Total: -1, Messages: []domain.ChatMessage{}}}
	if p.From < 0 {
		pg.last, pg.limit = true, -p.From
	}
	if pg.limit <= 0 || pg.limit > MaxPage {
		pg.limit = MaxPage
	}
	return pg
}

// add apunta el mensaje siguiente; false cuando la página ya está llena.
func (p *page) add(m domain.ChatMessage) bool {
	p.n++
	if !p.last && p.n < p.from {
		return true
	}
	m = m.Cut()
	m.N = p.n
	if !p.last && (len(p.out.Messages) == p.limit || p.bytes+len(m.Text) > maxPageBytes) {
		p.out.More = true
		return false
	}
	p.out.Messages = append(p.out.Messages, m)
	p.bytes += len(m.Text)
	for p.last && (len(p.out.Messages) > p.limit || p.bytes > maxPageBytes) {
		p.bytes -= len(p.out.Messages[0].Text)
		p.out.Messages[0] = domain.ChatMessage{} // libera su texto
		p.out.Messages = p.out.Messages[1:]
	}
	return true
}
