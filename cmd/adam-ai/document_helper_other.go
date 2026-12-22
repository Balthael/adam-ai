//go:build !linux

package main

import (
	"fmt"
	"io"
	"os"
)

func runUserMCP(_ string, stderr io.Writer) int {
	fmt.Fprintln(stderr, "User MCP requires Linux.")
	return 1
}

func runDocumentHelper(_ *os.File, _, stderr io.Writer) int {
	fmt.Fprintln(stderr, "Adam-AI: argumentos no admitidos. Consulta adam-ai --help.")
	return 2
}
