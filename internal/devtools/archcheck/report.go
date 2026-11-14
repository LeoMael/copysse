package main

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"text/tabwriter"
)

// result es la salida completa de una pasada.
type result struct {
	Violations  []Violation    `json:"violations"`
	Summary     map[string]int `json:"summary"`
	BySeverity  map[string]int `json:"by_severity"`
	Files       int            `json:"files"`
	Allowed     int            `json:"allowed"`
	UnusedAllow []string       `json:"unused_allow,omitempty"`
}

func newResult(vs []Violation, files, allowed int, unused []string) *result {
	sortViolations(vs)
	r := &result{
		Violations:  vs,
		Summary:     map[string]int{},
		BySeverity:  map[string]int{sevHigh: 0, sevMedium: 0, sevLow: 0},
		Files:       files,
		Allowed:     allowed,
		UnusedAllow: unused,
	}
	for _, rule := range allRules {
		r.Summary[rule] = 0
	}
	for _, v := range vs {
		r.Summary[v.Rule]++
		r.BySeverity[v.Severity]++
	}
	return r
}

// sortViolations: severidad, exceso sobre el límite, archivo, línea, regla.
func sortViolations(vs []Violation) {
	sort.SliceStable(vs, func(i, j int) bool { return lessViolation(vs[i], vs[j]) })
}

func lessViolation(a, b Violation) bool {
	if ra, rb := severityRank[a.Severity], severityRank[b.Severity]; ra != rb {
		return ra < rb
	}
	if a.ratio() != b.ratio() {
		return a.ratio() > b.ratio()
	}
	if a.File != b.File {
		return a.File < b.File
	}
	if a.Line != b.Line {
		return a.Line < b.Line
	}
	return a.Rule < b.Rule
}

func writeJSON(w io.Writer, r *result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r); err != nil {
		return fmt.Errorf("escribir JSON: %w", err)
	}
	return nil
}

func writeHuman(w io.Writer, r *result) error {
	if len(r.Violations) > 0 {
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "SEVERIDAD\tREGLA\tUBICACIÓN\tVALOR/LÍMITE\tDETALLE")
		for _, v := range r.Violations {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", v.Severity, v.Rule, v.location(), v.valueText(), v.Detail)
		}
		if err := tw.Flush(); err != nil {
			return fmt.Errorf("escribir tabla: %w", err)
		}
		fmt.Fprintln(w)
	}
	return writeSummary(w, r)
}

func writeSummary(w io.Writer, r *result) error {
	fmt.Fprintf(w, "Resumen: %d violaciones en %d archivos (alta %d, media %d, baja %d); %d permitidas por allowlist\n",
		len(r.Violations), r.Files, r.BySeverity[sevHigh], r.BySeverity[sevMedium], r.BySeverity[sevLow], r.Allowed)
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, rule := range allRules {
		fmt.Fprintf(tw, "  %s\t%d\n", rule, r.Summary[rule])
	}
	if err := tw.Flush(); err != nil {
		return fmt.Errorf("escribir resumen: %w", err)
	}
	return nil
}
