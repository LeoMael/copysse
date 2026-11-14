//go:build linux

package sys

import (
	"os"
	"strconv"
	"strings"
)

// descendants lee /proc: los procesos que descienden de root.
func descendants(root int) []int {
	ents, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	parent := map[int]int{}
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		if ppid, ok := procParent(pid); ok {
			parent[pid] = ppid
		}
	}
	return descendantsOf(root, parent)
}

// procParent lee el padre de /proc/<pid>/stat (el campo que sigue al
// nombre entre paréntesis, que puede tener espacios).
func procParent(pid int) (int, bool) {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return 0, false
	}
	s := string(b)
	i := strings.LastIndexByte(s, ')')
	if i < 0 {
		return 0, false
	}
	f := strings.Fields(s[i+1:])
	if len(f) < 2 {
		return 0, false
	}
	ppid, err := strconv.Atoi(f[1])
	return ppid, err == nil
}
