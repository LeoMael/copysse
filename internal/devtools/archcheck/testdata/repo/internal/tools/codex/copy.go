package codex

import "strings"

func New() {}

func glue(items []string, delim string) string {
	res := ""
	for k, it := range items {
		if it == "" {
			continue
		}
		if k > 0 {
			res += delim
		}
		res += strings.TrimSpace(it)
	}
	if res == "" {
		return "nada"
	}
	return res
}

func short(vs []int) int {
	t := 0
	for _, v := range vs {
		if v > 0 {
			t += v
		}
	}
	if t > 100 {
		return 100
	}
	return t
}
