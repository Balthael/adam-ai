package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
	"golang.org/x/sys/unix"
)

func checkMCPWorkspace(stdout, stderr io.Writer) int {
	dir, err := os.Readlink("/proc/self/cwd")
	var home string
	if err == nil {
		home, err = os.UserHomeDir()
	}
	if err == nil {
		err = projectpaths.ReviewWorkspace(dir, home, os.Getenv("XDG_DATA_HOME"), os.Getenv("XDG_STATE_HOME"), func(path string) bool {
			fmt.Fprintf(stderr, "Proyecto %q: 0775 permite escritura de grupo. Para un espacio compartido, conserva sus permisos y usa un directorio privado.\n", path)
			if _, e := unix.IoctlGetTermios(int(os.Stdin.Fd()), unix.TCGETS); e != nil {
				return false
			}
			if f, ok := stderr.(*os.File); !ok {
				return false
			} else if _, e := unix.IoctlGetTermios(int(f.Fd()), unix.TCGETS); e != nil {
				return false
			}
			fmt.Fprintln(stderr, "¿Confirmas que es un proyecto personal de confianza, nunca compartido, y autorizas cambiar SOLO su raíz de 0775 a 0755? Escribe «personal» para aceptar; Intro conserva todo.")
			s, e := bufio.NewReader(io.LimitReader(os.Stdin, 32)).ReadString('\n')
			return e == nil && s == "personal\n"
		})
	}
	if err != nil {
		fmt.Fprintln(stderr, "Workspace MCP no validado:", err)
		return 1
	}
	fmt.Fprintln(stdout, "Directorios MCP validados. Ningún servidor iniciado.")
	return 0
}
