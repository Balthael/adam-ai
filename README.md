# Adam-AI

Adam-AI configura un proyecto local de OpenCode para trabajar con **Adam-Orchestrator**. Instala el agente, sus skills y los procedimientos para interpretar evidencia HTTP, comparar capturas y documentar hallazgos. No escanea objetivos ni concede acceso a Burp.

## Instalación · v0.1.0-preview

En una cuenta con acceso al repositorio privado, configura previamente el acceso de Git por HTTPS y una sesión de GitHub CLI (`gh`) en `github.com`. Después ejecuta:

```sh
git clone https://github.com/Balthael/adam-ai.git && cd adam-ai && ./install.sh
```

**Plataforma:** Linux amd64 (`x86_64`), con Bash, GNU tar, gzip, coreutils y `flock`. Para clonar necesitas Git; para descargar la prerelease privada necesitas `gh`. No necesitas Go ni `sudo`. El instalador te pide permiso antes de usar la sesión de `gh`, descarga solo el archivo de esa versión, verifica su SHA-256 e instala `~/.local/bin/adam-ai`. No pide tokens, no inicia sesión ni cambia tu configuración de Git, OpenCode o shell.

Si tu `~/.local` es privado (`700`) y `bin` tiene modo `775`, el instalador pide permiso para quitar **solo la escritura de grupo de `bin`** (`775 → 755`). Core necesita esa protección para confiar en su ejecutable. Responder `n` o pulsar Intro conserva los permisos y el binario; no se cambian permisos recursivamente. Otros directorios escribibles por terceros se rechazan: no cambies un directorio compartido sin revisar a quién afecta.

Si el instalador indica que falta el directorio en `PATH`, ejecuta `export PATH="$HOME/.local/bin:$PATH"` y añade esa línea a tu perfil de shell si quieres conservarla. Desde el directorio del **proyecto que quieras configurar** (no desde tu `HOME`), inicia el configurador:

```sh
adam-ai
```

**Instalación local:** con el archivo precompilado, usa `./install.sh --local /ruta/adam-ai-v0.1.0-preview-linux-amd64.tar.gz`. No usa red, `gh` ni credenciales y exige la misma huella que la descarga privada. Para identificar el ejecutable instalado: `adam-ai --version`.

## Primer proyecto con OpenCode

Necesitas un OpenCode compatible (probado con **2.4.3**) y un modelo disponible en tu perfil. El proyecto debe estar en un directorio propio y de confianza.

1. En **Configure ecosystem**, selecciona **OpenCode** y confirma el proyecto. Mantén **Host default** para usar el modelo del perfil, o importa con **C** los metadatos del catálogo del proyecto y elige el modelo con **M**. No pegues credenciales.
2. Abre **Installation Plan**, revisa los destinos y aprueba con **Y** en la confirmación. Esta aprobación instala Core y sus siete skills en el proyecto; ejecutar `install.sh` por sí solo no las activa.
3. Abre `opencode` en el mismo directorio y selecciona **Adam-Orchestrator** en el selector de agentes. Tu agente predeterminado no cambia.

Las cinco skills base cubren **engagement**, **alcance**, **evidencia**, **hipótesis** y **revisión de hallazgos**. Las dos especialistas cubren **atributos de cookies** y **política de transporte HTTP/HSTS**. Puedes hablar en lenguaje natural o usar `/adam-review-http-evidence`.

Prueba: «Misma cookie y alcance. B1: `sid=[redacted]; Secure`. A1: `sid=[redacted]; Secure; HttpOnly`. ¿Qué cambió? Cita ambas evidencias». La comparación corresponde a esas dos capturas; no acredita que el sitio completo sea seguro.

## Actualización y desinstalación

- **Actualizar:** cierra Adam, vuelve al clon y ejecuta `git pull --ff-only && ./install.sh`. El instalador conserva un binario idéntico, reemplaza de forma atómica una versión anterior reconocida y rechaza archivos desconocidos o enlaces. Si encuentra un conflicto, identifica primero el archivo y guarda tu propia copia. No borres el perfil de OpenCode. Revisa después el plan de Core en cada proyecto.
- **Desinstalar:** en cada proyecto, usa **Manage installation → Remove** y confirma el plan. Después elimina únicamente el ejecutable: `rm -- "$HOME/.local/bin/adam-ai"`. Las exportaciones del operador y la autenticación de OpenCode no forman parte de la instalación.

## Límites y atribución

La Preview no incluye Burp, no registra un servidor MCP y no garantiza acceso a modelos. **I** abre la [guía opcional de preparación](cmd/adam-ai/examples/http-evidence-review/burp-mcp-preparation.md). El [recorrido HTTP](cmd/adam-ai/examples/http-evidence-review/README.md) explica cómo trabajar con campos redactados sin compartir tráfico completo. Las cuatro revisiones RDD anteriores siguen sin recibo; esta distribución no las sustituye. No se ofrecen binarios para macOS, Windows ni ARM.

Adam-AI es un proyecto independiente derivado de [Gentle-AI™](https://github.com/Gentleman-Programming/gentle-ai). Se conservan el [README original](README.gentle-ai.md), la [licencia MIT y el copyright de Gentleman Programming](LICENSE), y las licencias propias de los componentes incluidos en la distribución.
