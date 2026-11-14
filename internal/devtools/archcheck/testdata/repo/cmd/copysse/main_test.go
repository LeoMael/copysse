package main

import "os"

func helper() { _ = os.WriteFile("x", nil, 0o600) }
