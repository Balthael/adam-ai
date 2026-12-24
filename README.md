# Adam-AI

Instala **Adam-Orchestrator** una vez para tu usuario y selecciónalo desde distintos proyectos de OpenCode. Sus skills interpretan evidencia HTTP ya aportada; no escanean objetivos, conectan Burp ni comparten datos entre proyectos.

**Novedad en [v0.1.6-preview.2](docs/releases/v0.1.6-preview.2.md):** los MCP de Adam conectan solos, Adam pide permiso antes de usarlos y se añaden Burp Suite e Interactsh.

**Novedad en [v0.1.6-preview](docs/releases/v0.1.6-preview.md) y su corrección [v0.1.6-preview.1](docs/releases/v0.1.6-preview.1.md):** el Core de proyecto conserva el trabajo de un engagement entre sesiones de OpenCode. Adam redacta en `adam-work/` y tú registras, archivas y recuperas desde la paleta.

**¿Ya tienes Core?** El [laboratorio v0.1.5-preview](docs/releases/v0.1.5-preview.md) prepara una copia sintética para revisar un archivo con aprobación única. El operador confirmó en Kali la lectura nativa, la evidencia y el informe de Adam-Orchestrator. No requiere reinstalar Adam ni cambiar los MCP.

## Instalación

Para instalar el binario Linux amd64 desde una instalación limpia:

```sh
git clone https://github.com/Balthael/adam-ai.git
cd adam-ai
./install.sh
```

Si ya tienes el paquete, puedes usar ese mismo instalador sin red:

```sh
./install.sh --local /ruta/al/adam-ai-v0.1.6-preview.2-linux-amd64.tar.gz
```

**Linux amd64:** Bash, GNU tar, gzip, coreutils y `flock`. Para clonar necesitas Git; la descarga pública usa `curl` anónimo, sin `gh`. Para una release privada, `./install.sh --private` pide permiso antes de usar una sesión existente de GitHub CLI. No hay cambio automático a credenciales si falla la descarga pública. Las tres vías verifican las mismas huellas del paquete y del ejecutable, e instalan solo `~/.local/bin/adam-ai`. No necesitas Go ni `sudo`.

Si tu `~/.local` es privado (`700`) y `bin` tiene modo `775`, el instalador pide permiso para quitar **solo la escritura de grupo de `bin`** (`775 → 755`). Core necesita esa protección para confiar en su ejecutable. Responder `n` o pulsar Intro conserva los permisos y el binario; no se cambian permisos recursivamente. Otros directorios escribibles por terceros se rechazan: no cambies un directorio compartido sin revisar a quién afecta.

**Clon personal con `umask 0002`:** después de instalar el binario, el instalador comprueba el directorio del clon sin iniciar ningún MCP. Si encuentra `0775` en un proyecto propio bajo `HOME` (también en `~/src/proyecto`, con o sin Git), solo ofrece `0775 → 0755` cuando sus directorios padre son seguros y cumple las condiciones de las [notas](docs/releases/v0.1.4-preview.1.md). Escribe `personal` únicamente si conoces su procedencia y nunca fue compartido. No modifica archivos interiores. Si el directorio es compartido o hay dudas, conserva sus permisos y usa otro clon creado con `umask 0077`. Sin terminal o sin aprobación, el binario queda instalado, pero el directorio sigue bloqueado. Para comprobar **otro proyecto**, ejecuta `~/.local/bin/adam-ai --check-mcp-workspace` desde su raíz.

Si falta el directorio en `PATH`, ejecuta `export PATH="$HOME/.local/bin:$PATH"`. Desde cualquier directorio, inicia el configurador:

```sh
adam-ai
```

## Activa Core una vez

En la [prerelease del binario](docs/releases/v0.1.4-preview.md), las instrucciones de Adam agrupan los datos pendientes del encargo y reutilizan lo confirmado en la sesión. El [laboratorio complementario](labs/defensive-review/LEEME-v015.md) tiene su propio [registro de validación en Kali](docs/evidence/v0.1.5-preview-validacion-kali.md).

El plan **Global (current user)** registra [Engram, CodeGraph, Playwright, Burp Suite e Interactsh](cmd/adam-ai/README.md#user-mcp-integrations-default) y OpenCode los conecta al arrancar. Pulsa **T** en el destino global para cambiar la selección. Si Core ya está instalado, conserva sus modelos, agentes y skills. Para mantener registros exclusivos de un proyecto, sigue disponible **Configure ecosystem → T Project MCP integrations**.

Necesitas OpenCode V2 (comprobado con **2.4.3**). No cambies tu agente predeterminado.

1. En **Configure ecosystem → OpenCode**, pulsa **Enter** para **Global (current user)**. Para instalar solo en el proyecto actual, elige **P · Project (advanced)** desde un directorio de proyecto propio y de confianza.
2. Pulsa **M** para elegir el modelo general o **P** para elegir una fase. Al abrir el selector, Adam consulta el catálogo de un OpenCode V2 local **ya activo**. Escribe parte del proveedor, modelo o variante; usa **↑/↓** y **Enter**. No hace falta copiar JSON. Si el catálogo no está disponible, elige **Host default** para el modelo general o **Inherit common model** en una fase. **Esc** conserva la preferencia anterior. Solo *Orchestration* se proyecta al agente: la lista no demuestra acceso ni ejecución y las demás preferencias no despachan trabajo.
3. Revisa **Installation Plan**, abre la confirmación con **Enter** y aprueba con **Y**. Abre la lista de MCP de OpenCode desde dos directorios: los mismos cinco registros `adam_user_*` deben aparecer. Se conectan solos, salvo Burp mientras no esté abierto con su extensión. Conectar no concede permisos: Adam pregunta antes de usarlos.

Core instala definiciones en `${XDG_CONFIG_HOME:-$HOME/.config}/opencode/{agents,skills,commands}` y conserva sus recibos y preferencias bajo `${XDG_STATE_HOME:-$HOME/.local/state}/adam-ai/user/`. Solo la parte MCP añade registros y sus denegaciones específicas al archivo de configuración de OpenCode, e instala un plugin propio, `plugins/adam-mcp-guard.ts`, que reserva esas herramientas a Adam. No cambia `AGENTS.md`, credenciales, tus otros plugins ni permisos generales. Las siete skills y el atajo HTTP conservan su funcionamiento. **Evidence, Engagement, Scope y Engram siguen siendo del proyecto**: Global no los busca, copia ni elimina.

Las cinco skills base cubren **engagement**, **alcance**, **evidencia**, **hipótesis** y **revisión de hallazgos**. Las dos especialistas cubren **atributos de cookies** y **política de transporte HTTP/HSTS**. Puedes hablar en lenguaje natural o usar `/adam-review-http-evidence`.

Prueba: «Misma cookie y alcance. B1: `sid=[redacted]; Secure`. A1: `sid=[redacted]; Secure; HttpOnly`. ¿Qué cambió? Cita ambas evidencias». La comparación corresponde a esas dos capturas; no acredita que el sitio completo sea seguro.

## Actualización y desinstalación

- **Actualizar:** instala el nuevo ejecutable y vuelve a **Configure ecosystem** en el mismo destino. Solo se actualizan archivos reconocidos y verificados. No se migra ni retira automáticamente una instalación de proyecto anterior; puedes mantenerla o retirarla desde ese proyecto.
- **Conflictos:** revisa el archivo o la definición del mismo ID que identifica el plan. Los archivos modificados, reemplazados o sin recibo no se adoptan. No borres el perfil de OpenCode. La configuración local o administrada del host puede modificar qué definición se carga.
- Si `opencode.json` o `opencode.jsonc` permite escritura de grupo u otros (por ejemplo, `664`), Adam lo conserva. Solo si es tu archivo y no es compartido, restringe esos permisos y revisa un plan nuevo. Si es un enlace de tu gestor de dotfiles, no lo deshagas: usa un perfil de OpenCode separado y de confianza con un archivo normal. Adam no sigue enlaces ni cambia estos permisos.
- **Desinstalar:** abre **Manage installation → OpenCode**, elige el destino y confirma **Remove**. Los demás destinos no se tocan. Cuando ya no necesites el configurador, y tras comprobar que es tu ejecutable de Adam, elimina solo `~/.local/bin/adam-ai`.

## Límites y atribución

La instalación global registra Engram, CodeGraph, Playwright, Burp Suite e Interactsh ya habilitados; por defecto solo Adam recibe sus herramientas y pide permiso antes de usarlas. Burp necesita la extensión oficial de PortSwigger, que instalas tú dentro de Burp. Interactsh usa un servidor MCP comunitario, porque el proveedor no publica uno. Consulta la [guía de los MCP](cmd/adam-ai/README.md#user-mcp-integrations-default). **I** abre la [guía opcional de preparación](cmd/adam-ai/examples/http-evidence-review/burp-mcp-preparation.md). El [recorrido HTTP](cmd/adam-ai/examples/http-evidence-review/README.md) explica cómo trabajar con campos redactados sin compartir tráfico completo. No se ofrecen binarios para macOS, Windows ni ARM.

Adam-AI es un proyecto independiente derivado de [Gentle-AI™](https://github.com/Gentleman-Programming/gentle-ai). Se conservan el [README original](README.gentle-ai.md), la [licencia MIT y el copyright de Gentleman Programming](LICENSE), y las licencias propias de los componentes incluidos en la distribución.
