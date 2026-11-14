// Package text reúne las utilidades de texto sin E/S que comparten la CLI, la
// TUI y los adaptadores: saneado de cadenas no confiables antes de mostrarlas
// (Sanitize), recorte por runas (Trunc), tamaños legibles (HumanSize),
// concordancia de número (Plural, Pluralf) y
// comillas seguras para sh y PowerShell (QuoteSh, QuotePS).
package text
