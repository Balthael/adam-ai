# Adam-AI

Instala **Adam-Orchestrator** una vez para tu usuario y selecciónalo desde distintos proyectos de OpenCode. Dirige pruebas de penetración web de los objetivos autorizados que nombras y revisa la evidencia que le aportas. Apruebas cada evaluación una sola vez, con sus objetivos y límites a la vista, y Adam no comparte datos entre proyectos.

**Novedad en [v0.1.6-preview.12](docs/releases/v0.1.6-preview.12.md):** al instalar una versión nueva ves el progreso y qué archivos se actualizaron, cuáles son nuevos y cuáles ya estaban al día.

**Novedad en [v0.1.6-preview.11](docs/releases/v0.1.6-preview.11.md):** Adam usa tus escáneres de Kali para buscar directorios, subdominios, puertos, fallos de TLS y vulnerabilidades conocidas, dentro de la misma aprobación.

**Novedad en [v0.1.6-preview.10](docs/releases/v0.1.6-preview.10.md):** corrige la memoria: Adam podía perder lo que intentaba guardar, y una carpeta nueva mostraba un error al empezar.

**Novedad en [v0.1.6-preview.9](docs/releases/v0.1.6-preview.9.md):** el instalador no incluye opciones de ningún proveedor de modelos; el modelo lo eliges en OpenCode.

**Novedad en [v0.1.6-preview.8](docs/releases/v0.1.6-preview.8.md):** una sola aprobación por evaluación, memoria que continúa entre sesiones y una única instalación para todas tus carpetas.

**Novedad en [v0.1.6-preview.7](docs/releases/v0.1.6-preview.7.md):** pedir un pentest de un objetivo inicia una prueba ofensiva, no una revisión de documentos, y Playwright puede enviar su tráfico por Burp.

**Novedad en [v0.1.6-preview.6](docs/releases/v0.1.6-preview.6.md):** corrige la actualización de proyectos instalados con `v0.1.4-preview.1` o anterior, que se detenía sin cambiar nada. Adam, sus skills y sus permisos no cambian.

**Novedad en [v0.1.6-preview.5](docs/releases/v0.1.6-preview.5.md):** diez skills de pentest web y navegador visible también al entrar por SSH.

**Novedad en [v0.1.6-preview.4](docs/releases/v0.1.6-preview.4.md):** Playwright abre un navegador visible con internet, para ver cómo trabaja Adam, y una petición clara ya no necesita confirmarse dos veces.

**Novedad en [v0.1.6-preview.3](docs/releases/v0.1.6-preview.3.md):** instalación guiada con flechas y Enter, que instala Adam, los MCP y los borradores del proyecto en una sola pasada.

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
./install.sh --local /ruta/al/adam-ai-v0.1.6-preview.12-linux-amd64.tar.gz
```

**Linux amd64:** Bash, GNU tar, gzip, coreutils y `flock`. Para clonar necesitas Git; la descarga pública usa `curl` anónimo, sin `gh`. Para una release privada, `./install.sh --private` pide permiso antes de usar una sesión existente de GitHub CLI. No hay cambio automático a credenciales si falla la descarga pública. Las tres vías verifican las mismas huellas del paquete y del ejecutable, e instalan solo `~/.local/bin/adam-ai`. No necesitas Go ni `sudo`.

La instalación pública y la local **no hacen preguntas**; `--private` solo pide permiso para usar tu sesión de GitHub. Si tu `~/.local` es privado (`700`) y `bin` tiene modo `775`, el instalador quita solo la escritura de grupo de `bin` (`775 → 755`) y te lo indica: Core necesita esa protección y nadie más podía entrar en ese directorio. No cambia permisos recursivamente. Otros directorios escribibles por terceros se rechazan: no cambies un directorio compartido sin revisar a quién afecta.

**Permisos de tus proyectos:** una carpeta creada con `umask 0002` (`0775`) funciona si está en tu HOME, es tuya y nadie más pertenece a tu grupo. Si los MCP la rechazan, créala con `mkdir -m 700 RUTA` o revísala con `~/.local/bin/adam-ai --check-mcp-workspace` desde su raíz; ese comando solo cambia un proyecto propio si escribes `personal`.

Si falta el directorio en `PATH`, ejecuta `export PATH="$HOME/.local/bin:$PATH"`. Desde cualquier directorio, inicia el configurador:

```sh
adam-ai
```

## Instala Adam con flechas y Enter

En la [prerelease del binario](docs/releases/v0.1.4-preview.md), las instrucciones de Adam agrupan los datos pendientes del encargo y reutilizan lo confirmado en la sesión. El [laboratorio complementario](labs/defensive-review/LEEME-v015.md) tiene su propio [registro de validación en Kali](docs/evidence/v0.1.5-preview-validacion-kali.md).

Ejecuta `adam-ai` una vez; sirve para todas tus carpetas. Muévete con **↑/↓**, acepta con **Enter** y vuelve con **Esc**.

Necesitas OpenCode V2 (comprobado con **2.4.3**). No cambies tu agente predeterminado.

1. **Start installation → Continue.** Vienen seleccionados Engram, CodeGraph, Playwright, Burp Suite, Interactsh y el envío de Playwright por Burp. **Enter** sobre un componente lo quita o lo vuelve a poner. Adam-AI Core se incluye siempre. El [archivo de evidencias](cmd/adam-ai/README.md#persist-engagement-work-in-opencode) de la carpeta actual es un extra apagado. El modelo lo [eliges tú en OpenCode](cmd/adam-ai/README.md#model-and-provider), de cualquier proveedor.
2. Si aparece **Fix folder permissions**, acéptalo solo si esas carpetas son tuyas. Con `umask 0002`, habitual en Kali, el grupo puede escribir en ellas y Adam no las usa hasta corregirlo. Solo quita ese permiso de las rutas mostradas y solo lo ofrece si nadie más pertenece a tu grupo.
3. **Review and confirm → Install.** Hasta aquí no se ha instalado nada. Verás el progreso y, al final, qué se instaló, qué falló y por qué.
4. Instala la extensión **MCP Server** dentro de Burp, abre `opencode` en cualquier carpeta y elige `adam-orchestrator`. En `/mcps` deben aparecer conectados los cinco `adam_user_*`; Burp, solo si está abierto con su extensión. Conectar no concede permisos: al pedir una prueba, Adam te muestra [un solo aviso](cmd/adam-ai/README.md#one-approval-for-each-assessment) con los objetivos y los límites.

**Opciones menos frecuentes.** **Advanced setup** permite elegir modelos, instalar solo en un proyecto o activar las referencias de Engram. Al elegir un modelo, Adam consulta el catálogo de un OpenCode V2 local **ya activo**; escribe parte del nombre para buscar. La lista no demuestra acceso ni ejecución, y solo *Orchestration* se proyecta al agente. Una instalación existente conserva sus modelos, agentes y skills.

Core instala definiciones en `${XDG_CONFIG_HOME:-$HOME/.config}/opencode/{agents,skills,commands}` y conserva sus recibos y preferencias bajo `${XDG_STATE_HOME:-$HOME/.local/state}/adam-ai/user/`. Solo la parte MCP añade registros y sus denegaciones específicas al archivo de configuración de OpenCode, e instala un plugin propio, `plugins/adam-mcp-guard.ts`, que reserva esas herramientas a Adam. No cambia `AGENTS.md`, credenciales, tus otros plugins ni permisos generales. Las siete skills y el atajo HTTP conservan su funcionamiento. **Evidence, Engagement, Scope y Engram siguen siendo del proyecto**: Global no los busca, copia ni elimina.

Las cinco skills base cubren **engagement**, **alcance**, **evidencia**, **hipótesis** y **revisión de hallazgos**. Las dos especialistas cubren **atributos de cookies** y **política de transporte HTTP/HSTS**. Las [diez skills de pentest web](cmd/adam-ai/README.md#web-testing-skills) dirigen una prueba autorizada, del mapa al informe. Una más usa [tus propios escáneres](cmd/adam-ai/README.md#scanners-in-your-terminal) para directorios, subdominios, puertos, TLS y fallos conocidos. Puedes hablar en lenguaje natural o usar `/adam-review-http-evidence`.

Prueba: «Misma cookie y alcance. B1: `sid=[redacted]; Secure`. A1: `sid=[redacted]; Secure; HttpOnly`. ¿Qué cambió? Cita ambas evidencias». La comparación corresponde a esas dos capturas; no acredita que el sitio completo sea seguro.

## Actualización y desinstalación

- **Actualizar:** instala el nuevo ejecutable y repite **Start installation** una vez, y también dentro de cada carpeta donde una versión anterior instaló Adam (tiene `.opencode/agents/adam-orchestrator.md`). Solo se actualizan archivos reconocidos y verificados. No se migra ni retira automáticamente una instalación de proyecto anterior; puedes mantenerla o retirarla desde ese proyecto.
- **Conflictos:** revisa el archivo o la definición del mismo ID que identifica el plan. Los archivos modificados, reemplazados o sin recibo no se adoptan. No borres el perfil de OpenCode. La configuración local o administrada del host puede modificar qué definición se carga.
- Si `opencode.json` o `opencode.jsonc` permite escritura de grupo u otros (por ejemplo, `664`), Adam no lo usa así. **Start installation** ofrece quitar la escritura de grupo si nadie más pertenece a tu grupo; en otro caso, restringe esos permisos tú mismo solo si el archivo no es compartido. Si es un enlace de tu gestor de dotfiles, no lo deshagas: usa un perfil de OpenCode separado y de confianza con un archivo normal. Adam no sigue enlaces ni cambia permisos sin tu aprobación.
- **Desinstalar:** abre **Manage installation → OpenCode**, elige el destino y confirma **Remove**. Los demás destinos no se tocan. Cuando ya no necesites el configurador, y tras comprobar que es tu ejecutable de Adam, elimina solo `~/.local/bin/adam-ai`.

## Límites y atribución

La instalación global registra Engram, CodeGraph, Playwright, Burp Suite e Interactsh ya habilitados; por defecto solo Adam recibe sus herramientas, y las usa dentro de la evaluación que apruebas o con tu permiso en cada llamada. Burp necesita la extensión oficial de PortSwigger, que instalas tú dentro de Burp. Interactsh usa un servidor MCP comunitario, porque el proveedor no publica uno. Consulta la [guía de los MCP](cmd/adam-ai/README.md#user-mcp-integrations-default). La [guía de Burp](cmd/adam-ai/examples/http-evidence-review/burp-mcp-preparation.md) explica cómo conectarla. El [recorrido HTTP](cmd/adam-ai/examples/http-evidence-review/README.md) explica cómo trabajar con campos redactados sin compartir tráfico completo. No se ofrecen binarios para macOS, Windows ni ARM.

Adam-AI es un proyecto independiente derivado de [Gentle-AI™](https://github.com/Gentleman-Programming/gentle-ai). Se conservan el [README original](README.gentle-ai.md), la [licencia MIT y el copyright de Gentleman Programming](LICENSE), y las licencias propias de los componentes incluidos en la distribución.
