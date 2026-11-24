package app

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"copysse/internal/domain"
)

// matrixList es el inventario de una cuenta que entra en la matriz.
type matrixList struct {
	tool  domain.ToolID
	acc   domain.Account
	items []domain.Extension
}

// Matrix compara las extensiones de varias cuentas: una fila por extensión
// (Key, origen y proyecto) y una columna por cuenta. Lo de alcance machine
// lo comparten todas las cuentas de la herramienta y sale en una sola
// columna por herramienta, con un aviso. Una herramienta sin catálogo de
// extensiones se omite con un aviso; si no queda ninguna, ErrUnsupported.
func (e *Extensions) Matrix(ctx context.Context, targets []Target, q ExtQuery) (*ExtMatrix, error) {
	if len(targets) == 0 {
		return nil, errors.New("indica al menos una cuenta que comparar")
	}
	m := &ExtMatrix{}
	lists, err := e.matrixLists(ctx, targets, q, m)
	if err != nil {
		return nil, err
	}
	if len(lists) == 0 {
		return nil, fmt.Errorf("comparar extensiones: %w", ErrUnsupported)
	}
	if err := sharedOnlyMatrix(lists); err != nil {
		return nil, err
	}
	b := newMatrixBuilder(m)
	for _, l := range lists {
		b.addOwn(l)
	}
	for _, l := range lists {
		b.addShared(l)
	}
	b.finish()
	return m, nil
}

// matrixLists lista cada cuenta una sola vez; las herramientas sin catálogo
// pasan a m.Warnings.
func (e *Extensions) matrixLists(ctx context.Context, targets []Target, q ExtQuery, m *ExtMatrix) ([]matrixList, error) {
	var out []matrixList
	seen := map[string]bool{}
	for _, tg := range targets {
		acc, err := e.resolve(ctx, tg)
		if err != nil {
			return nil, err
		}
		id := string(tg.Tool) + "/" + acc.Name
		if seen[id] {
			continue
		}
		seen[id] = true
		list, err := e.List(ctx, Target{Tool: tg.Tool, Account: acc.Name}, q)
		if errors.Is(err, ErrUnsupported) {
			m.Warnings = append(m.Warnings, domain.Warning{Code: domain.WarnPartial, Text: fmt.Sprintf(
				"%s no tiene extensiones que comparar: se omite %s", tg.Tool, acc.Name)})
			continue
		}
		if err != nil {
			return nil, err
		}
		m.Warnings = append(m.Warnings, list.Warnings...)
		out = append(out, matrixList{tool: tg.Tool, acc: acc, items: list.Items})
	}
	return out, nil
}

// matrixBuilder arma columnas y filas a partir de los inventarios.
type matrixBuilder struct {
	m    *ExtMatrix
	col  map[ExtColumn]int
	rows map[string]*ExtMatrixRow
	// placed son las extensiones por columna, hasta que se sabe cuántas hay.
	placed []placement
}

type placement struct {
	col int
	ext domain.Extension
}

func newMatrixBuilder(m *ExtMatrix) *matrixBuilder {
	return &matrixBuilder{m: m, col: map[ExtColumn]int{}, rows: map[string]*ExtMatrixRow{}}
}

// column devuelve el índice de la columna c, creándola si hace falta.
func (b *matrixBuilder) column(c ExtColumn) (int, bool) {
	if i, ok := b.col[c]; ok {
		return i, false
	}
	b.m.Columns = append(b.m.Columns, c)
	b.col[c] = len(b.m.Columns) - 1
	return len(b.m.Columns) - 1, true
}

// split separa lo de la cuenta (y de proyecto) de lo del equipo.
func split(items []domain.Extension) (own, shared []domain.Extension) {
	for _, it := range items {
		if it.Scope == domain.ScopeMachine {
			shared = append(shared, it)
		} else {
			own = append(own, it)
		}
	}
	return own, shared
}

// addOwn coloca lo de la cuenta en su columna. Una cuenta que solo tiene
// cosas del equipo (agy) no lleva columna propia: no tiene nada suyo.
func (b *matrixBuilder) addOwn(l matrixList) {
	own, shared := split(l.items)
	if len(own) > 0 || len(shared) == 0 {
		i, _ := b.column(ExtColumn{Tool: l.tool, Account: l.acc.Name, Scope: domain.ScopeAccount})
		b.put(i, own)
	}
}

// addShared coloca lo del equipo en la columna compartida de la
// herramienta (una sola, con un aviso), vengan de la cuenta que vengan.
func (b *matrixBuilder) addShared(l matrixList) {
	_, shared := split(l.items)
	if len(shared) == 0 {
		return
	}
	i, created := b.column(ExtColumn{Tool: l.tool, Scope: domain.ScopeMachine})
	if created {
		b.m.Warnings = append(b.m.Warnings, domain.Warning{Code: domain.WarnMachineScope, Text: fmt.Sprintf(
			"las de %s salen en una sola columna (equipo), no una por cuenta", l.tool)})
	}
	b.put(i, shared)
}

func (b *matrixBuilder) put(col int, items []domain.Extension) {
	for _, it := range items {
		b.placed = append(b.placed, placement{col: col, ext: it})
	}
}

// finish crea las filas, rellena las celdas y fija los estados.
func (b *matrixBuilder) finish() {
	n := len(b.m.Columns)
	for _, p := range b.placed {
		id := p.ext.Key + "\x00" + string(p.ext.Origin) + "\x00" + p.ext.Project
		row, ok := b.rows[id]
		if !ok {
			row = &ExtMatrixRow{Key: p.ext.Key, Kind: p.ext.Kind, Name: p.ext.Name, Origin: p.ext.Origin,
				Scope: p.ext.Scope, Project: p.ext.Project, Cells: make([]ExtCell, n)}
			b.rows[id] = row
		}
		if row.Cells[p.col].Ext == nil {
			ext := p.ext
			row.Cells[p.col].Ext = &ext
		}
	}
	for _, r := range b.rows {
		classifyRow(r)
		b.m.Rows = append(b.m.Rows, *r)
	}
	sort.Slice(b.m.Rows, func(i, j int) bool { return lessExt(rowExt(b.m.Rows[i]), rowExt(b.m.Rows[j])) })
}

func rowExt(r ExtMatrixRow) domain.Extension {
	return domain.Extension{Kind: r.Kind, Name: r.Name, Key: r.Key, Origin: r.Origin, Scope: r.Scope, Project: r.Project}
}

// classifyRow fija el estado de cada celda: la primera con contenido
// comparable da la referencia y el resto es igual o distinta; las
// informativas no se comparan.
func classifyRow(r *ExtMatrixRow) {
	ref, haveRef := "", false
	for i := range r.Cells {
		c := &r.Cells[i]
		switch {
		case c.Ext == nil:
			c.State = CellMissing
		case c.Ext.Transfer == domain.TransferInfo:
			c.State = CellInfo
		case !haveRef:
			ref, haveRef = c.Ext.Hash, true
			c.State = CellSame
		case c.Ext.Hash == ref:
			c.State = CellSame
		default:
			c.State = CellDiffers
		}
	}
}
