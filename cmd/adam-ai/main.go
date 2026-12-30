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

const help = `Adam-AI · Configurador del ecosistema

Uso: adam-ai [preview]
     adam-ai --burp-cookie-evidence ID NOMBRE_COOKIE < respuesta.http
     adam-ai --user-mcp engram|codegraph|playwright|interactsh
     adam-ai --check-mcp-workspace
     adam-ai --help
     adam-ai --version

Sin argumentos, abre el configurador de usuario (proyecto como opción avanzada) en una terminal.
En una tubería, o con preview, muestra el informe estático. Solo observa la plataforma
y busca OpenCode en PATH; no ejecuta el cliente ni instala componentes.
La opción de evidencia lee una respuesta HTTP/1.x guardada y devuelve un único
campo Set-Cookie con sus valores ocultos. No abre Burp ni realiza peticiones.
OpenCode ejecuta --user-mcp para conectar los servidores locales registrados.
--check-mcp-workspace revisa el directorio actual sin iniciar servicios. Solo en
una terminal ofrece corregir la raíz 0775 de un proyecto personal bajo HOME con padres seguros.
`

const release = "v0.1.6-preview.12"

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	var report string
	switch {
	case len(args) == 1 && args[0] == "--help":
		report = help
	case len(args) == 1 && args[0] == "--version":
		report = "Adam-AI " + release + "\n"
	case len(args) == 1 && args[0] == "--check-mcp-workspace":
		return checkMCPWorkspace(stdout, stderr)
	case len(args) == 2 && args[0] == "--user-mcp":
		return runUserMCP(args[1], stderr)
	case len(args) == 1 && args[0] == "--document-helper":
		return runDocumentHelper(os.Stdin, stdout, stderr)
	case len(args) == 3 && args[0] == "--burp-cookie-evidence":
		return burpCookieEvidence(args[1], args[2], os.Stdin, stdout, stderr)
	case len(args) == 0 || (len(args) == 1 && args[0] == "preview"):
		platform := system.PassivePlatformIdentity()
		if platform.OS != "linux" {
			fmt.Fprintln(stderr, "Adam-AI: la vista previa está disponible únicamente en Linux.")
			return 1
		}
		host := string(model.AgentOpenCode)
		found := system.DetectTools(context.Background(), []string{host})[host].Installed
		o := observation{platform, found, catalog.AdamCorePreview()}
		if len(args) == 0 {
			if used, err := interactive(os.Stdin, stdout, o); used {
				if err != nil {
					fmt.Fprintln(stderr, "Adam-AI: unable to complete the terminal preview:", err)
					return 1
				}
				return 0
			}
		}
		report = renderCore(o)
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

// Both interfaces receive the same passive observation, captured once per run.
type observation struct {
	platform system.PlatformIdentity
	found    bool
	core     []catalog.Component
}

func renderCore(o observation) string {
	distro := o.platform.Distribution
	if distro == system.LinuxDistroUnknown {
		distro = "no determinada"
	}
	var b strings.Builder
	fmt.Fprintln(&b, "Adam-AI · Vista previa local")
	fmt.Fprintf(&b, "Detectado: Linux / %s · distribución: %s\n", o.platform.Arch, distro)
	if o.found {
		fmt.Fprintln(&b, "OpenCode: ejecutable encontrado en PATH; no se ha ejecutado.")
	} else {
		fmt.Fprintln(&b, "OpenCode: No se encontró un ejecutable utilizable en PATH.")
	}
	fmt.Fprintln(&b, "\nCore previsto (no se ha comprobado su instalación):")
	for _, component := range o.core {
		fmt.Fprintf(&b, "  - %s\n", component.Name)
	}
	fmt.Fprintln(&b, "\nNo verificado: versión de OpenCode, agentes, modelos, MCP, permisos efectivos y Engram.")
	fmt.Fprintln(&b, "Cambios realizados: ninguno. Esta vista no es un plan ejecutable ni aplica controles de Scope.")
	return b.String()
}
