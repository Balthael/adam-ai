package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/internal/catalog"
	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
	"github.com/gentleman-programming/gentle-ai/v5/internal/system"
)

const help = `Adam-AI · Vista previa local del perfil Core

Uso: adam-ai [preview]
     adam-ai --help
     adam-ai --version

Sin argumentos, muestra la misma vista previa. Solo observa la plataforma
y busca OpenCode en PATH; no ejecuta el cliente ni instala componentes.
`

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	var report string
	switch {
	case len(args) == 1 && args[0] == "--help":
		report = help
	case len(args) == 1 && args[0] == "--version":
		report = "Adam-AI dev\n"
	case len(args) == 0 || (len(args) == 1 && args[0] == "preview"):
		platform := system.PassivePlatformIdentity()
		if platform.OS != "linux" {
			fmt.Fprintln(stderr, "Adam-AI: la vista previa está disponible únicamente en Linux.")
			return 1
		}
		host := string(model.AgentOpenCode)
		found := system.DetectTools(context.Background(), []string{host})[host].Installed
		report = renderCore(platform, found)
	default:
		fmt.Fprintln(stderr, "Adam-AI: argumentos no admitidos. Consulta adam-ai --help.")
		return 2
	}
	if _, err := io.WriteString(stdout, report); err != nil {
		fmt.Fprintln(stderr, "Adam-AI: no se pudo escribir la salida.")
		return 1
	}
	return 0
}

func renderCore(platform system.PlatformIdentity, found bool) string {
	distro := platform.Distribution
	if distro == system.LinuxDistroUnknown {
		distro = "no determinada"
	}
	var b strings.Builder
	fmt.Fprintln(&b, "Adam-AI · Vista previa local")
	fmt.Fprintf(&b, "Detectado: Linux / %s · distribución: %s\n", platform.Arch, distro)
	if found {
		fmt.Fprintln(&b, "OpenCode: ejecutable encontrado en PATH; no se ha ejecutado.")
	} else {
		fmt.Fprintln(&b, "OpenCode: No se encontró un ejecutable utilizable en PATH.")
	}
	fmt.Fprintln(&b, "\nCore previsto (no se ha comprobado su instalación):")
	for _, component := range catalog.AdamCorePreview() {
		fmt.Fprintf(&b, "  - %s\n", component.Name)
	}
	fmt.Fprintln(&b, "\nNo verificado: versión de OpenCode, agentes, modelos, MCP, permisos efectivos y Engram.")
	fmt.Fprintln(&b, "Cambios realizados: ninguno. Esta vista no es un plan ejecutable ni aplica controles de Scope.")
	return b.String()
}
