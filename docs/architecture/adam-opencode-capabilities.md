# Adaptador OpenCode: conexión, permiso y ejecución

**En OpenCode 2.4.3, Adam puede pedir la lectura de un archivo concreto del proyecto. No puede usar los tres MCP del perfil global de Adam con la política publicada.** No es un problema de instalación. No desconectes los servidores ni quites el veto para corregirlo.

| Registro de usuario | Conexión observada en el laboratorio | Capacidad probada | Resultado para `adam-orchestrator` |
|---|---|---|---|
| `adam_user_engram` | Conectado | `mem_search` | Ejecución denegada |
| `adam_user_codegraph` | Conectado | `codegraph_explore` | Ejecución denegada |
| `adam_user_playwright` | Conectado | `browser_snapshot` | Ejecución denegada |

El proyecto puede añadir en `agents.adam-orchestrator.permissions` una regla por capacidad o un `read` por ruta. `ask` solicita una decisión cuando el host la permite. Las [políticas `tool.use`](https://opencode.ai/docs/policies#tools) se evalúan además de esos [permisos](https://opencode.ai/docs/permissions#agents). El perfil generado por `cmd/adam-ai/user_mcp_settings_linux.go` deniega las herramientas de cada uno de estos tres registros. El recurso de una regla MCP identifica la herramienta, no al agente ni al proyecto. No hay una excepción documentada que levante ese veto **solo para Adam en este proyecto**.

**Evidencia previa, no repetida para esta entrega.** Con los tres servidores reales conectados, el modelo de prueba solo recibió `skill` para la definición global. Un `ask` específico hizo visible cada esquema, pero las tres llamadas recibieron `Blocked by configuration policy`. `build`, sin modificar, obtuvo las mismas denegaciones. En cambio, para `read` de `audit_event.py` el cliente de prueba recibió contenido después de `once` y ninguno después de `reject`. Esa sonda (`TestNativeOrchestratorSurface`) verifica el host, no la calidad de un informe.

**Decisión de entrega:** los tres registros permanecen intactos; si están conectados, su estado para Adam es **conectado, no disponible**. No se añaden excepciones globales, alias, servidores, proxies ni permisos de otros agentes. El laboratorio de lectura no depende de ninguno de ellos.
