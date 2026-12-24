# Adaptador OpenCode: conexión, permiso y ejecución

**En OpenCode 2.4.3, Adam puede usar sus MCP y los demás agentes no, sin broker ni runtime propio.** Los servidores se registran habilitados, una regla global deniega sus herramientas, la definición de Adam las pone en `ask` y un plugin mínimo las retira a cualquier otro agente.

> **Corrección.** La versión de v0.1.5-preview de este documento afirmaba que no había un mecanismo nativo por agente. Era incorrecto. Solo se había probado con una política `tool.use`, que se aplica después de las reglas de cualquier agente y no admite excepciones por agente.

| Mecanismo | Alcance | Uso en Adam |
|---|---|---|
| [`policies` `tool.use`](https://opencode.ai/docs/policies#tools) | Deniega a todos los agentes, también a Adam | Se usó de v0.1.3 a v0.1.6-preview.1; se retira al actualizar |
| [`permissions` globales](https://opencode.ai/docs/permissions#matching) | Se evalúan antes que las reglas de cada agente | `deny` para cada servidor de Adam |
| Permisos del agente | Se evalúan al final y prevalecen | `ask` por servidor, solo en `adam-orchestrator` |
| Hook `context` de un [plugin](https://opencode.ai/docs/plugins) | Decide qué herramientas recibe el modelo, después de los permisos | `adam-mcp-guard.ts` las retira a los demás agentes |

**Por qué hace falta el plugin.** Las `permissions` de un proyecto se evalúan después de las globales. Un repositorio clonado con `{"action":"*","resource":"*","effect":"allow"}` levantaba la denegación, y `build` ejecutó una herramienta sin preguntar. Con el plugin no la recibe.

**Comprobado en el host real** con `TestNativeUserMCPSurface`, sobre los archivos que genera Adam, en un perfil nuevo y en uno de v0.1.6: los cinco servidores conectan al arrancar; cada herramienta pide permiso una vez y se ejecuta solo tras aprobarla; rechazarla no la ejecuta. Con un proyecto que lo permite todo, `build`, `plan`, un agente sin reglas y otro que las permite explícitamente no las reciben. Los servidores de esa prueba son simulados y el modelo sigue un guion.

## Qué se acepta a cambio

- **No protege de un repositorio hostil.** Comprobado en el host: el `opencode.json` de un proyecto puede desactivar el plugin (`"plugins":["-adam.mcp-guard"]`) y permitirlo todo, redefinir un servidor con `codemode` o dar `allow` a `adam-orchestrator`, que entonces ejecuta sin preguntar. Quitar solo el plugin no expone nada: sigue la regla global. Revisa los ajustes de OpenCode de un repositorio que no sea de confianza antes de abrirlo.
- **No es una frontera frente a código local.** Otro plugin, o un proceso de tu usuario, puede cambiar estos archivos o hablar con los servidores directamente. Desactivar `adam-mcp-guard.ts` deja solo la regla global.
- **`Allow always` guarda la aprobación.** Las llamadas siguientes a esa herramienta ya no preguntan; usa `Allow once`.
- **Conectar no es autorizar.** El contrato de Adam exige indicar el objetivo y un alcance confirmado antes de enviar tráfico, pero eso es una instrucción al modelo. El control efectivo es tu aprobación en OpenCode y, en Burp, también la suya.
- **Interactsh es código comunitario con salida a internet.** Su sandbox no monta el proyecto, el perfil ni HOME, pero sí alcanza los servicios de loopback y los sockets Unix abstractos.
