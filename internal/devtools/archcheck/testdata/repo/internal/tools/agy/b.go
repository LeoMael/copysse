package agy

func sumb(xs []int) int {
	n := 0
	for _, x := range xs {
		if x > 0 {
			n += x
		}
		if x > 1000 {
			n -= x
		}
	}
	if n > 100 {
		return 100
	}
	if n < 0 {
		return 0
	}
	return n
}
