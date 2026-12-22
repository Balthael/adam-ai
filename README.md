# Adam-AI

Instala **Adam-Orchestrator** una vez para tu usuario y selecciónalo desde distintos proyectos de OpenCode. Sus skills interpretan evidencia HTTP ya aportada; no escanean objetivos, conectan Burp ni comparten datos entre proyectos.

## Instalación · v0.1.3-preview

Para instalar o actualizar cuando se publique la [prerelease](https://github.com/Balthael/adam-ai/releases/tag/v0.1.3-preview), usa el instalador de ese mismo tag:

```sh
git clone --branch v0.1.3-preview --depth 1 https://github.com/Balthael/adam-ai.git adam-ai-v0.1.3-preview
cd adam-ai-v0.1.3-preview && ./install.sh
```

Si ya tienes el paquete, puedes usar ese mismo instalador sin red:

```sh
./install.sh --local /ruta/al/adam-ai-v0.1.3-preview-linux-amd64.tar.gz
```

**Linux amd64:** Bash, GNU tar, gzip, coreutils y `flock`. Para clonar necesitas Git; la descarga pública usa `curl` anónimo, sin `gh`. Para una release privada, `./install.sh --private` pide permiso antes de usar una sesión existente de GitHub CLI. No hay cambio automático a credenciales si falla la descarga pública. Las tres vías verifican las mismas huellas del paquete y del ejecutable, e instalan solo `~/.local/bin/adam-ai`. No necesitas Go ni `sudo`.

Si tu `~/.local` es privado (`700`) y `bin` tiene modo `775`, el instalador pide permiso para quitar **solo la escritura de grupo de `bin`** (`775 → 755`). Core necesita esa protección para confiar en su ejecutable. Responder `n` o pulsar Intro conserva los permisos y el binario; no se cambian permisos recursivamente. Otros directorios escribibles por terceros se rechazan: no cambies un directorio compartido sin revisar a quién afecta.

Si falta el directorio en `PATH`, ejecuta `export PATH="$HOME/.local/bin:$PATH"`. Desde cualquier directorio, inicia el configurador:

```sh
adam-ai
```

## Activa Core una vez

Los [MCP por proyecto](docs/releases/v0.1.3-preview.md) tienen su propio plan en **Configure ecosystem → T**. No es necesario reinstalar Core ni cambiar su modelo.

Necesitas OpenCode V2 (comprobado con **2.4.3**). No cambies tu agente predeterminado.

1. En **Configure ecosystem → OpenCode**, pulsa **Enter** para **Global (current user)**. Para instalar solo en el proyecto actual, elige **P · Project (advanced)** desde un directorio de proyecto propio y de confianza.
2. Pulsa **M** para elegir el modelo general o **P** para elegir una fase. Al abrir el selector, Adam consulta el catálogo de un OpenCode V2 local **ya activo**. Escribe parte del proveedor, modelo o variante; usa **↑/↓** y **Enter**. No hace falta copiar JSON. Si el catálogo no está disponible, elige **Host default** para el modelo general o **Inherit common model** en una fase. **Esc** conserva la preferencia anterior. Solo *Orchestration* se proyecta al agente: la lista no demuestra acceso ni ejecución y las demás preferencias no despachan trabajo.
3. Revisa **Installation Plan**, consulta los destinos con **D** y confirma con **Y**. Reinicia OpenCode si ya estaba abierto. En dos directorios distintos, selecciona `adam-orchestrator`: ambos usan la instalación de usuario salvo configuraciones locales que la sustituyan.

Global instala definiciones en `${XDG_CONFIG_HOME:-$HOME/.config}/opencode/{agents,skills,commands}` y conserva sus recibos y preferencias en `${XDG_STATE_HOME:-$HOME/.local/state}/adam-ai/user/`. No escribe `AGENTS.md`, `opencode.json`, credenciales, plugins ni permisos generales. Las siete skills están registradas pero no se anuncian automáticamente a otros agentes. El atajo HTTP selecciona a Adam explícitamente. **Evidence, Engagement, Scope y Engram siguen siendo del proyecto**: Global no los busca, copia ni elimina. El diálogo de asociación documental continúa disponible solo con la instalación avanzada por proyecto.

Las cinco skills base cubren **engagement**, **alcance**, **evidencia**, **hipótesis** y **revisión de hallazgos**. Las dos especialistas cubren **atributos de cookies** y **política de transporte HTTP/HSTS**. Puedes hablar en lenguaje natural o usar `/adam-review-http-evidence`.

Prueba: «Misma cookie y alcance. B1: `sid=[redacted]; Secure`. A1: `sid=[redacted]; Secure; HttpOnly`. ¿Qué cambió? Cita ambas evidencias». La comparación corresponde a esas dos capturas; no acredita que el sitio completo sea seguro.

## Actualización y desinstalación

- **Actualizar:** instala el nuevo ejecutable y vuelve a **Configure ecosystem** en el mismo destino. Solo se actualizan archivos reconocidos y verificados. No se migra ni retira automáticamente una instalación de proyecto anterior; puedes mantenerla o retirarla desde ese proyecto.
- **Conflictos:** revisa el archivo o la definición del mismo ID que identifica el plan. Los archivos modificados, reemplazados o sin recibo no se adoptan. No borres el perfil de OpenCode. La configuración local o administrada del host puede modificar qué definición se carga.
- Si `opencode.json` o `opencode.jsonc` permite escritura de grupo u otros (por ejemplo, `664`), Adam lo conserva. Solo si es tu archivo y no es compartido, restringe esos permisos y revisa un plan nuevo. Si es un enlace de tu gestor de dotfiles, no lo deshagas: usa un perfil de OpenCode separado y de confianza con un archivo normal. Adam no sigue enlaces ni cambia estos permisos.
- **Desinstalar:** abre **Manage installation → OpenCode**, elige el destino y confirma **Remove**. Los demás destinos no se tocan. Cuando ya no necesites el configurador, y tras comprobar que es tu ejecutable de Adam, elimina solo `~/.local/bin/adam-ai`.

## Límites y atribución

La Preview no incluye Burp, no registra un servidor MCP y no garantiza acceso a modelos. **I** abre la [guía opcional de preparación](cmd/adam-ai/examples/http-evidence-review/burp-mcp-preparation.md). El [recorrido HTTP](cmd/adam-ai/examples/http-evidence-review/README.md) explica cómo trabajar con campos redactados sin compartir tráfico completo. Las cuatro revisiones RDD anteriores siguen sin recibo; esta distribución no las sustituye. No se ofrecen binarios para macOS, Windows ni ARM.

Adam-AI es un proyecto independiente derivado de [Gentle-AI™](https://github.com/Gentleman-Programming/gentle-ai). Se conservan el [README original](README.gentle-ai.md), la [licencia MIT y el copyright de Gentleman Programming](LICENSE), y las licencias propias de los componentes incluidos en la distribución.
