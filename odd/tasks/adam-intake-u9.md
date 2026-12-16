# U9 · Corrección focalizada de la admisión de engagements
Candidato local sobre `3e67bf82`, sin rama, commit ni publicación. Una entrega local; comprobación estructural/de instalación y un caso nuevo en la VM de evaluación, sin volver a ejecutar Cedar.

## Specs

- S1. «Corrige de manera focalizada la skill engagement-intake.» «Distinguir requisitos solicitados de propuestas.» «No inventar entregables ni restricciones.» «Identificar las condiciones de parada pendientes.» «Mantener como no confirmadas las fechas y autorizaciones que el usuario todavía no ha proporcionado.» «Solicitar únicamente las aclaraciones necesarias.»
- S2. «Revisa su descripción y los criterios de carga contextual para mejorar su selección autónoma cuando corresponda.» «Verifica únicamente esta corrección con un caso nuevo y conserva la traza de selección de la skill.» «No fuerces artificialmente la llamada a la skill para obtener un resultado favorable.» «No repitas los otros siete casos si no están afectados.»
- S3. «Después, presenta:» «1. Estado definitivo de las cinco Core Skills.» «2. Instrucciones finales de Adam-Orchestrator.» «3. Estado del configurador para el usuario final.» «4. Criterios de U9 cumplidos y pendientes.» «5. Propuesta mínima para cerrar U9.» «No amplíes la infraestructura, no hagas commits y no inicies U10.»

## Tasks

- T1 · S1/S2 · inline · implementado y comprobado localmente: solo cambió el Markdown de Intake; perfil nuevo, sin migración de recibos ni cambios de permisos. Sin commit.
- T2 · S2/S3 · inline · verificado con la transcripción de Bruma del operador en Kali: selección identificada por nombre visible, cinco criterios de contenido cumplidos, informe actualizado. Sin commit.

## Log

L1 · Solicitud del propietario:

Acepto los resultados de la evaluación Cedar como
evidencia funcional del comportamiento de Adam-Orchestrator,
con las limitaciones documentadas.

Corrige de manera focalizada la skill engagement-intake.

Debe:

- Distinguir requisitos solicitados de propuestas.
- No inventar entregables ni restricciones.
- Identificar las condiciones de parada pendientes.
- Mantener como no confirmadas las fechas y autorizaciones
  que el usuario todavía no ha proporcionado.
- Solicitar únicamente las aclaraciones necesarias.

Revisa su descripción y los criterios de carga contextual
para mejorar su selección autónoma cuando corresponda.

Verifica únicamente esta corrección con un caso nuevo
y conserva la traza de selección de la skill.

No fuerces artificialmente la llamada a la skill
para obtener un resultado favorable.

No repitas los otros siete casos si no están afectados.

Después, presenta:

1. Estado definitivo de las cinco Core Skills.
2. Instrucciones finales de Adam-Orchestrator.
3. Estado del configurador para el usuario final.
4. Criterios de U9 cumplidos y pendientes.
5. Propuesta mínima para cerrar U9.

No amplíes la infraestructura, no hagas commits
y no inicies U10.

L2 · Cedar queda aceptada como evidencia funcional limitada (7 criterios mínimos, cuatro IDs identificados). La repetición del primer caso presentó entregables sin confirmar. No se atribuye una causa interna a la falta de traza.

L3 · `TestProjectSkillContract` pasó; ELF recompilado offline. La instalación desde el paquete y su comprobación posterior pasaron sin red. El catálogo del host publicó la descripción corregida; 1/116 entradas locales de compilación y 1/10 definiciones de Core difieren frente a Cedar: solo Intake. No hay RED/GREEN determinista para la selección de un modelo; no se invocó `skill` ni se solicitó inferencia para estas comprobaciones. El principal conserva su SHA-256 `506585b6b52adceafe84660a7cac112863c07abff82b6b36e5072b598dafc945`.

L4 · Entrega privada: `/home/balthael/adam-intake-u9.GOjYabfQ/`, archivo `candidato.tar.gz` SHA-256 `e8a285bb80677a43ba095ef2dc44dee3a6d4e2cc931fafd707646aed534a43eb`. `Estado-U9.md`, `evidencia/` y `BRUMA.md` conservan los cinco puntos solicitados y el caso. No se transfirió desde el asistente. Riesgo: ítem 3, procedimiento instalado compartido; no se modificaron comprobantes, no se ensayó actualización en sitio. El assess nativo del árbol acumulado abarcó 29 rutas y 1123 líneas; no es una revisión de este único archivo y no se inició un linaje para cambios ajenos. U9 abierta, sin U10.

L5 · Corrección acotada tras la verificación independiente: se restituyó la regla de preservar los identificadores, no ampliar rangos ni inferir activos relacionados. Se conservan también la fuente de cada confirmación y las salvaguardas sobre autorización. `TestProjectSkillContract` falló por la cláusula ausente y pasó después de la corrección. El recheck limitado al hallazgo confirmó la igualdad de la fuente, la instalación y los manifiestos (`04e3ea5d…`). Revisión 2: `c223b1e2c4ee08625dd4e855afadb2d156779271e5e5205d8e9e1a6fa28c5e84`, sustituye al archivo de L4; mismo lanzador y mismo enunciado de Bruma. No hay traza conductual aportada. Si el caso ya se envió con L4, conservar esa única traza y su versión; no repetir.

L6 · Bruma recibida del operador tras la apertura del entorno persistente en Kali. Traza literal `→Skill "Engagement Intake"`; identificación por nombre visible, no por argumentos o retorno. Borrador conforme a S1, sin repetir Cedar; evidencia privada `evidencia/Bruma-resultado.md` junto al informe de cinco puntos `Estado-U9.md`. U9 sigue abierta.
