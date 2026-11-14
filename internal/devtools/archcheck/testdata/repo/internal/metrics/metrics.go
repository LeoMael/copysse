package metrics

// Classify tiene complejidad 13: 1 + range, if, &&, if, ||, case, case,
// for, if, comm, func literal con if y ||.
func Classify(xs []int, s string, ch chan int) int {
	n := 0
	for _, x := range xs {
		if x > 0 && x < 10 {
			n++
		} else if x < 0 || x > 100 {
			n--
		}
	}
	switch s {
	case "a":
		n++
	case "b", "c":
		n += 2
	default:
	}
	for i := 0; i < n; i++ {
		if i%2 == 0 {
			continue
		}
	}
	select {
	case v := <-ch:
		n += v
	default:
	}
	f := func(v int) bool {
		if v > 1 || v < -1 {
			return true
		}
		return false
	}
	_ = f
	return n
}
