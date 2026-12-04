//go:build !linux

package main

import (
	"io"
	"os"
)

// The preview already reports unsupported platforms before reaching this path.
func interactive(*os.File, io.Writer, observation) (bool, error) { return false, nil }
