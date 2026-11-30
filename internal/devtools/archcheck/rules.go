package main

import "fmt"

// Nombres de regla: estables, los usan allow.txt y la salida -json.
const (
	ruleImport      = "import"
	ruleCmdIO       = "cmd-io"
	ruleComplexity  = "complexity"
	ruleFuncLength  = "func-length"
	ruleFileLength  = "file-length"
	ruleDuplication = "duplication"
	ruleTestHook    = "test-hook"
	ruleCaseClash   = "case-clash"
)

// Límites de docs/ARQUITECTURA.md §4 ("Reglas medibles").
const (
	maxFuncLines  = 50
	maxFileLines  = 350
	maxComplexity = 12
	minDupLines   = 15
)

// allRules fija el orden del resumen.
var allRules = []string{
	ruleImport, ruleCmdIO, ruleTestHook, ruleCaseClash, ruleComplexity, ruleFuncLength, ruleFileLength, ruleDuplication,
}

const (
	sevHigh   = "alta"
	sevMedium = "media"
	sevLow    = "baja"
)

var severityOf = map[string]string{
	ruleImport:      sevHigh,
	ruleCmdIO:       sevHigh,
	ruleTestHook:    sevHigh,
	ruleCaseClash:   sevHigh,
	ruleComplexity:  sevMedium,
	ruleFuncLength:  sevMedium,
	ruleFileLength:  sevMedium,
	ruleDuplication: sevLow,
}

var severityRank = map[string]int{sevHigh: 0, sevMedium: 1, sevLow: 2}

// Violation es un incumplimiento concreto de una regla.
type Violation struct {
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Value    int    `json:"value,omitempty"`
	Limit    int    `json:"limit,omitempty"`
	Detail   string `json:"detail"`
}

func newViolation(rule, file string, line, value, limit int, detail string) Violation {
	return Violation{
		Rule:     rule,
		Severity: severityOf[rule],
		File:     file,
		Line:     line,
		Value:    value,
		Limit:    limit,
		Detail:   detail,
	}
}

// ratio mide cuánto se excede el límite; ordena dentro de una severidad.
func (v Violation) ratio() float64 {
	if v.Limit == 0 {
		return 0
	}
	return float64(v.Value) / float64(v.Limit)
}

func (v Violation) location() string {
	return fmt.Sprintf("%s:%d", v.File, v.Line)
}

func (v Violation) valueText() string {
	switch v.Rule {
	case ruleImport, ruleCmdIO, ruleTestHook, ruleCaseClash:
		return "-"
	case ruleDuplication:
		return fmt.Sprintf("%d lín. (≥%d)", v.Value, v.Limit)
	}
	return fmt.Sprintf("%d/%d", v.Value, v.Limit)
}

func knownRule(rule string) bool {
	_, ok := severityOf[rule]
	return ok
}
