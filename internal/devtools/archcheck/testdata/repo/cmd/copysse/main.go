package main

import (
	"fmt"
	"os"
	ex "os/exec"
)

func main() {
	data, _ := os.ReadFile("in")
	_ = os.WriteFile("out", data, 0o600)
	_ = os.Rename("a", "b")
	_ = os.RemoveAll("tmp")
	cmd := ex.Command("ls")
	fmt.Println(cmd)
}
