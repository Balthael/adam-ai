# ADR 0011 · La personalidad y la memoria de Adam viven en su definición, no en `AGENTS.md`

**Estado: candidato local de v0.1.6-preview.8.** El operador pidió revisar qué instala Gentle AI y adaptar lo útil.

## Qué hace Gentle AI

Gentle AI escribe `~/.config/opencode/AGENTS.md` por secciones con marcadores: el protocolo de Engram, una personalidad de arquitecto de software y la guía de CodeGraph. Lo hace ahí porque quiere cambiar **a todos** los agentes de programación del usuario.

OpenCode 2.4.3 carga ese archivo para cualquier agente, después de su definición, y no resuelve contradicciones. Adam también lo recibe si el usuario lo tiene. En una carpeta con código ajeno recibe además el `AGENTS.md` de ese repositorio.

## Decisiones

| Decisión | Qué resuelve y qué se descarta |
|---|---|
| Adam no instala ni edita `AGENTS.md` | Ese archivo es del usuario y de otras herramientas. Escribir en él daría a `build` o `plan` la personalidad y las reglas de un pentester. |
| La personalidad va en la definición de `adam-orchestrator` | Llega con la instalación global, solo a Adam, y se actualiza y se retira con él. |
| Personalidad de seguridad ofensiva, no de desarrollo | `adam-ai.md` §39 descarta las personas de desarrollo. Se conservan las ideas que sirven a un pentest: razonar antes de lanzar cargas, separar lo observado de lo inferido, corregir la causa, enseñar y contradecir con pruebas. |
| El tono es solo para la conversación | Las evidencias se citan tal cual; hallazgos e informes son neutros. |
| Del protocolo de Engram se toman cuatro reglas | Cuándo guardar sin que lo pidan, un formato breve, recuperar tras una compactación y «guardar no es responder». Se descartan la detección de proyecto y los identificadores de sesión: el servidor de Adam ya nace ligado a una carpeta. |
| La definición prevalece sobre un `AGENTS.md` | Solo en herramientas, memoria, skills, aprobaciones y límites. El idioma y el estilo del operador se respetan. El archivo de un repositorio revisado es material: no añade objetivos ni permisos. |

## Límites

Es una instrucción al modelo, no un control: los permisos los aplican OpenCode y el plugin. Quitar esas secciones del contexto de Adam sería posible con una API experimental de OpenCode; se descarta mientras lo sea, y porque el archivo es del usuario.
