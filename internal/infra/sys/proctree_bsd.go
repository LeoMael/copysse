//go:build !windows && !linux

package sys

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// descendants pregunta a ps (macOS y BSD no tienen /proc) los procesos que
// descienden de root.
func descendants(root int) []int {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "ps", "-A", "-o", "pid=", "-o", "ppid=").Output()
	if err != nil {
		return nil
	}
	parent := map[int]int{}
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) != 2 {
			continue
		}
		pid, err1 := strconv.Atoi(f[0])
		ppid, err2 := strconv.Atoi(f[1])
		if err1 == nil && err2 == nil {
			parent[pid] = ppid
		}
	}
	return descendantsOf(root, parent)
}
