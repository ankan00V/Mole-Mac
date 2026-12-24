// Copyright (c) 2026 Ankan Ghosh
// All rights reserved.

//go:build !darwin

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "analyze is only supported on macOS")
	os.Exit(1)
}
