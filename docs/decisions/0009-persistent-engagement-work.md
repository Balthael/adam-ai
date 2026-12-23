# ADR 0009 · El trabajo del engagement se redacta en OpenCode y se archiva en U4/U6

**Estado: candidato local de v0.1.6-preview, pendiente de aceptación.** Adam-Orchestrator redacta en `adam-work/` con los permisos nativos de OpenCode. El operador registra el engagement en U4 y archiva evidencias, hallazgos e informes Markdown en U6 desde la paleta. Una sesión nueva recupera el trabajo verificado sin depender de Engram.

## Decisiones

| Decisión | Qué resuelve y qué se descarta |
|---|---|
| Borradores en `adam-work/` con `read`/`edit` en `ask` | El agente trabaja con las herramientas de OpenCode y cada acceso requiere aprobación. Fuera de esa carpeta sigue el veto total. Se descarta pasar el contenido por la herramienta del plugin: obligaría a transportar hasta 4 MiB por el protocolo del helper y sería menos revisable. |
| Registro desde `adam-work/engagement.json` | Se reutilizan `core.Engagement.Validate` y el `Create` inmutable de U4. El operador decide si lo registra como borrador o aprobado; aprobar exige `Reference`. No se añade un formulario nuevo. |
| Solo engagements aprobados reciben trabajo | Mantiene el principio scope-first. Un borrador queda registrado, pero no admite archivos. `demo` sigue reservado al flujo sintético. |
| Archivos como registros U6 con `Kind` | `evidence`, `finding` y `report` reutilizan la copia privada, el SHA-256, el límite de 4 MiB, el plazo de dos minutos, el guard y la publicación sin reemplazo. No hay otro motor de almacenamiento ni tipo persistido nuevo. |
| Los hallazgos archivados son candidatos | Conforme a §29 de `adam-ai.md`, nada los promueve a `validated`. La validación sigue siendo una decisión humana posterior. |
| Recuperación por exportación al workspace | `Records` reverifica cada copia sin Engram. Tras confirmar, se escribe un directorio nuevo en `adam-work/resume/` con un índice y las copias Markdown íntegras. El agente las lee con el mismo permiso `ask` y no puede editarlas. Se descarta dar al agente acceso al almacén gestionado, porque debilitaría el aislamiento entre proyectos. |

Esta decisión supera, para el flujo de proyecto, la frase de ADR 0006 «no genera hallazgos»: el almacén guarda hallazgos candidatos que redacta el agente y aprueba el operador, sin generarlos ni validarlos. También supera el límite de ADR 0007 según el cual los roles no acceden al almacén: el agente principal recibe copias exportadas por decisión del operador, nunca acceso directo.

## Límites

La comprobación de integridad es local y no constituye una firma, una prueba de tiempo ni una cadena de custodia. Los archivos con permisos de escritura para grupo u otros, con enlaces duros o que superen 4 MiB se rechazan. No se borran ni se sustituyen registros: corregir un informe significa archivar una versión nueva. Las definiciones instaladas en v0.1.4 y v0.1.5 se reconocen y se actualizan; una definición editada a mano se conserva.
