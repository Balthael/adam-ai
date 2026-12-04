# ADR 0002 — Una vista previa interactiva con una ruta estática pasiva

**Decisión:** Adam usa un solo motor interactivo en Linux: Bubble Tea `v2.2.0`,
Lip Gloss `v2.1.1` y las teclas y la ayuda de Bubbles `v2.2.2`. No conserva el
bucle raw de la U2 anterior. El propietario aprobó la dirección visual, el módulo
separado y el parche de color; la PoC no forma parte del producto.

## Compilar y probar

Desde la raíz, con Go 1.26 o posterior:

```sh
go -C cmd/adam-ai build -o ../../adam-ai .
./adam-ai             # Menú si stdin y stdout son terminales
./adam-ai preview     # Siempre informe estático
go -C cmd/adam-ai test -count=1 ./... github.com/charmbracelet/colorprofile
```

Las pruebas de ejecutable requieren Linux, PTY, `strace` y dependencias en
caché. El módulo de Adam reutiliza los paquetes internos mediante `replace`
local. Esto sustituye **solo la pertenencia al módulo raíz y el comando de
compilación** del [ADR 0001](0001-passive-core-preview.md). Elevar el mínimo
de Go de todo el repositorio rompería la compilación de Gentle Shell con
Go 1.25.10 y `GOTOOLCHAIN=local`. Por eso tampoco se introduce un `go.work`
global. Las pruebas de U1 y U2 se ejecutan juntas en `cmd/adam-ai/e2e`;
`go test ./...` en la raíz no prueba el submódulo.

## Presentación y efectos

- En pantallas amplias hay navegación y contexto: mover el foco cambia la
  explicación **antes** de abrir una opción. Cuando falta espacio desaparecen
  primero el logo y los marcos; permanecen el foco, el indicador de vista
  previa y la ayuda. Una página extensa admite desplazamiento.
- Adam comparte con el clásico las filas de selección y el ajuste por grafemas
  en `internal/tui/layout`. Cada aplicación aporta su medida de ancho y sus
  estilos. No se enlazan el modelo operativo ni Bubble Tea v1 en Adam.
- Un recorrido captura una observación de plataforma y de OpenCode en `PATH`
  y una composición de Core. Ninguna selección ejecuta herramientas. Encontrar
  OpenCode no acredita versión, compatibilidad ni integración. No se aplican
  controles de Scope ni se instala Core.
- `preview`, `--help`, `--version` y los errores de argumentos no inician
  Bubble Tea. Sin argumentos, si uno de los dos descriptores no es un terminal,
  se emite el informe estático. Solo el menú puede usar pantalla alternativa,
  modo raw y protocolos visuales de teclado o tamaño. No hay garantía de
  restauración ante `SIGKILL`.

## Por qué se conserva un parche de color

Evitar `tea.NewProgram` en la ruta estática no basta. Lip Gloss inicializa un
escritor antes de `main`. En el ejecutable sin parche, `--version` en un PTY
con `TERM=xterm-256color` intentó conectar a `nscd`; con `TMUX` presente
también ejecutó `tmux info` (prueba con un ejecutable inerte).

El [parche local de `colorprofile` v0.4.3](../../cmd/adam-ai/third_party/colorprofile/ADAM-PATCH.md)
hace que `Detect` devuelva `NoTTY` sin E/S. Solo después de elegir el menú se
calcula el color a partir de variables visuales y se entrega a Bubble Tea.
La copia conserva su licencia MIT y no sustituye dependencias del clásico.
Antes de actualizarla, repetir las pruebas de proceso y terminal; no basta
con que los fotogramas se vean iguales.

## Evidencia del ejecutable integrado

Con `umask 0022`, Linux/amd64 y Go 1.26.8, 40 arranques en PTY silencioso
produjeron los mismos bytes que la tubería (normalizando CRLF del terminal),
sin ESC; la mediana por ruta estuvo entre 3,49 y 3,77 ms. Las 14 repeticiones
con `Z` precargada conservaron la tecla. Son medidas locales, no un límite
de rendimiento prometido. Se comprobó la navegación de las seis opciones y
el redimensionado real de 90×26 a 40×12 y 24×8, además de la restauración
de `termios` en salida normal, Ctrl-C y señales. La traza del binario cubre
también OpenCode presente/ausente y un HOME con configuraciones ficticias.
