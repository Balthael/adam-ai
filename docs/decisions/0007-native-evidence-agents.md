# ADR 0007 · Dos roles nativos, sin acceso al almacén

**Estado: candidato local de U7.** Adam instala definiciones de Analyst y Reviewer; OpenCode las descubre. El operador selecciona un artefacto sintético y un rol cada vez. El Reviewer recibe los bytes primarios sin necesitar una sesión ni un resumen del Analyst. No se habilita ejecución de modelos en el configurador.

## Probar en Linux

```sh
sh scripts/adam-u7-lab.sh
```

Se necesita TTY, `bwrap`, Python 3 y Go con los módulos en caché, o un binario de Adam como argumento. Para la comprobación nativa se usa únicamente el ejecutable OpenCode v2.4.3 (`$HOME/.opencode/bin/opencode` o `ADAM_AI_U7_HOST`); no se monta su directorio. Sin ese ejecutable, la instalación sigue disponible y no se ofrece prueba de entrega. Para la memoria opcional se aplican los requisitos de [U6](0006-manual-evidence.md).

1. **Start setup** → selecciona un agente o skill. En un agente, **M** permite introducir un `proveedor/modelo` conocido, con `#variante` opcional. Vacío conserva el predeterminado del host. Adam no consulta disponibilidad, selecciona proveedor ni amplía permisos. Revisa el plan; confirma con **Y**. Las skills se instalan individualmente.
2. **H Check isolated host** distingue descubrimiento y configuración de instalación. Comprueba una proyección de los bytes gestionados; no carga configuraciones, plugins ni instrucciones ajenas del workspace. **Manage installation** permite inspeccionar o retirar únicamente recursos propios. Un cambio de modelo requiere retirada y nuevo plan.
3. En **Engagements**, crea y aprueba el ejemplo sintético. En **V Evidence**, importa `sample.txt`. Desde **Evidence status**, **R** elige Reviewer y **A** Analyst. Revisa rol, engagement, evidencia, digest y política antes de **Y**. El comprobador relee el mensaje en el buzón nativo y destruye el host temporal. **M Memory status** es otra operación; ni el contenido ni el resultado de Engram entran en el buzón.

## Frontera que se comprueba

| Término | Prueba y límite |
|---|---|
| Instalado | Plan/aprobación/lectura de vuelta y recibo de identidad de U3. Un archivo ajeno idéntico no se adopta. |
| Descubierto | Inventarios `GET /api/agent` y `/api/skill` con controles positivos de disco. Una primera lista vacía **no** es prueba de ausencia. La prueba PTY consulta también el directorio `.opencode` real del laboratorio de prueba montado en solo lectura. |
| Configurado | Texto del rol, modo `primary`, modelo explícito o ausente, y reglas efectivas. El evaluador nativo debe devolver `deny` para los controles de herramientas. U5 y Markdown no demuestran enforcement. |
| Función comprobada | Selección fresca de U6 y lectura de vuelta en el buzón mediante `resume: false`. No es una respuesta del agente. La prueba de intercambio usa respuestas escritas de antemano en loopback, no calidad de análisis ni inferencia. |

El Core separa objetivo, skills, capacidades y permisos de la asignación de modelo. Las definiciones del proyecto se instalan en `.opencode/agents/`; las skills en `.opencode/skills/`. Se conserva Engagement Intake y se añaden únicamente Evidence Handling, Hypothesis Handling y Finding Review. El procedimiento indispensable está en cada rol: no hace falta abrir una herramienta para leer una skill. Del upstream se reutilizan el pipeline compensatorio y el cálculo de hash a través de U3, no la selección por lotes, los prompts, defaults permisivos ni el MCP global.

El paquete contiene identificadores, el contexto limitado a `app.example / review`, la versión de Scope y los bytes seleccionados en Base64. Solo se admiten las dos secuencias sintéticas exactas de `evidencestore.ReadAgentFixture`, no cualquier archivo que se declare sintético. Se comprueban RoE, ventana, identidad y hash de nuevo al confirmar. El hash no demuestra procedencia. No hay campos de texto libre del engagement, ejecución de artefactos ni ruta al almacén. La referencia opcional de Engram se consulta solo por la tupla local verificada.

El canal privado entre la TUI y la sonda es un par de sockets heredado, sin listener ni API pública. Es necesario porque el laboratorio no puede crear namespaces anidados. El lanzador crea un namespace hermano sin interfaces externas, con HOME vacío, sin Evidence, Engram, credenciales ni plugins personales. La sonda de producto nunca reanuda la sesión. No es un control contra un operador hostil con el mismo UID que sustituya el ejecutable o modifique el propio lanzador.

**Fuentes de contrato:** documentación distribuida en `skill://opencode/SKILL.md`, [configuración oficial](https://opencode.ai/docs/config), [API oficial](https://opencode.ai/docs/api) y OpenAPI servido por el ELF 2.4.3. No se consultaron servicios externos; las formas concretas se verifican contra el esquema y el comportamiento del binario local.

**No verificado:** calidad de observaciones o recomendaciones, disponibilidad de un modelo concreto, seguridad de otra versión o de un workspace con configuración arbitraria. Para medir inferencia harían falta autorización independiente para un proveedor, modelo, credencial, material exacto, destino y coste, además de una política explícita de envío y retención. No es requisito para retirar los recursos.
