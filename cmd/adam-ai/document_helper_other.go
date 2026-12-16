//go:build !linux

package main

import (
	"fmt"
	"io"
	"os"
)

func runDocumentHelper(_ *os.File, _, stderr io.Writer) int {
	fmt.Fprintln(stderr, "Adam-AI: argumentos no admitidos. Consulta adam-ai --help.")
	return 2
}
