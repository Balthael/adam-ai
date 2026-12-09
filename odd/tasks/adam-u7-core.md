# U7 · Corrección de Core y del punto de entrada
Base Git `975a80994929f1cdcdb0637231e05435d6aaec67`; base funcional U7 `e58bfc81b67c8a5b4dd8fdaa3d1ca5c9865d87a2a5862a37032ec534ce21248e`. Rama existente `bootstrap/adam-ai`, sin operaciones Git de entrega.
Pruebas: Go offline, PTY Linux y OpenCode 2.4.3 aislado. Riesgo alto (2: permisos y acceso a Evidence; 4: serialización del canal privado compartido). Sin modelos reales. Estimación >400 líneas; solo entrega local.

## Specs
- S1 · «Implementa Adam-Orchestrator como único agente principal propio de Adam-AI.» «Conserva Analyst y Reviewer como subagentes internos.» «No modifiques el agente predeterminado de OpenCode ni sus recursos ajenos.» Corrección L6: descubrimiento de los dos internos solo en el entorno privado.
- S2 · «Excepción de fase → Modelo común de Adam → Predeterminado del host, cuando se haya elegido heredar.» «Mantén Reconnaissance y Enumeration separadas, permitiendo que ambas hereden el modelo común.» Las ocho preferencias exactas están en L1. «No hagas fallback silencioso ante una referencia explícita que deja de estar disponible.»
- S3 · «Sustituye el selector individual de componentes del flujo Start setup por una instalación lógica de Adam-AI Core.» Plan, aprobación, backup, apply, verify, propiedad, retirada y compensación. Ausencia de dependencia obligatoria impide declarar completo.
- S4 · «No habilites delegación libre si no puedes vincular el despacho a la tarea, engagement, Scope, permisos y aprobaciones aplicables.» L6: el proyecto compartido no publica Analyst ni Reviewer; solo la entrega aprobada puede cargar el destinatario en privado. Conservar evidencia primaria independiente y límites de U6/U7. Las fases reservadas no ejecutan operaciones.
- S5 · «Aplica el diff propuesto de adam-ai.md incorporando los ajustes de esta instrucción.» ADR sucesor; preservar candidato anterior, informar SHA y diff.
- S6 · «Ejecuta las pruebas relevantes, regresiones de U1–U7 y comprobaciones reales mediante PTY.» Doce comprobaciones y entregables de L1. «No invoques modelos reales ni utilices mis credenciales.» Revisión de riesgo alto; rechazos no equivalen a aprobación.
- S7 · Candidato 03, solo H1: «La cancelación, ausencia de autorización, autorización inválida o expirada deben producir cero mensajes por el canal de entrega al host.» «Revalidar la disponibilidad y correspondencia del destinatario, modelo, fase, Scope y autorización antes de transmitir la evidencia.» L9 contiene la instrucción completa.

## Tasks
- T1 S1,S3,S4 · Escritor aislado A, unidad independiente de propiedad, plan, roles y recuperación · integrado; `go test -count=1 ./core ./intake ./routing` pasó · sin commit.
- T2 S1,S2,S4,S6 · Escritor aislado B, unidad independiente del adaptador nativo y selector del host · ocho rutas integradas; pruebas del canal, catálogo y selector del Core instalado pasaron · sin commit.
- T3 S2,S3,S4,S5 · Inline: modelo por fase, UX Core, ensamblaje, maestro y ADR · integrado; prueba focalizada con `terminal_linux.go` y comparativa del diff del maestro pasaron · sin commit.
- T4 S1–S6 · Verificación funcional integrada comprobada; candidato preparado para verificación independiente por riesgo 2. El resultado de la revisión y su identidad se conservan fuera del candidato, en `.git/adam-ai-evidence/u7/core.UqXDgl56/` · sin commit.
- T5 S1,S3,S4 · Delegado: almacenamiento privado, migración y recuperación transaccional, separado de la política del canal · integrado; `go test -count=1 ./intake` pasó en el árbol principal · sin commit.
- T6 S1,S2,S4 · Delegado: exigir autorización en el canal privado y verificar ausencia de destinatarios internos en el catálogo compartido · integrado; las pruebas focalizadas de canal, resolución y aprobación pasaron con el almacenamiento de T5 · sin commit.
- T7 S1–S6 · Inline: recorrido PTY y selector sobre 02 completados; cinco criterios aceptados por el propietario, no aprobado para RDD por la consulta previa a la autorización.
- T8 S4,S6,S7 · Inline: revisión local y doble comprobación de la misma aprobación; RED observó `[catalog]`, GREEN midió cero bytes en los seis rechazos locales. Riesgo 2; verificación funcional, independiente y RDD se registran con la identidad inmutable bajo `candidatos/03/`, sin operaciones Git de entrega.

## Log
L1 · 2026-12-08 · Instrucción del propietario:

# ADAM-AI — APROBACIÓN DE ARQUITECTURA Y CORRECCIÓN DE U7

Apruebo la propuesta arquitectónica presentada, con los ajustes siguientes.

Autorizo explícitamente actualizar adam-ai.md e implementar la corrección local de U7. No autorizo staging, commit ni publicación.

## 1. Experiencia definitiva del producto

Adam-AI debe ofrecer una experiencia equivalente conceptualmente a Gentle-AI para pentesting autorizado.

El usuario configura:

- Host.
- Proyecto.
- Modelo predeterminado.
- Modelos por fase, opcionalmente.
- Variante o esfuerzo de razonamiento, cuando esté soportado.
- Aprobación del Installation Plan.

Los agentes internos, skills, workflows, memoria, MCPs y demás dependencias Core verificadas se gestionan automáticamente.

No deben requerir selección individual durante Start setup.

Los detalles técnicos pueden permanecer disponibles en Advanced, Manage installation y Diagnostics.

## 2. Adam-Orchestrator

Implementa Adam-Orchestrator como único agente principal propio de Adam-AI.

Conserva Analyst y Reviewer como subagentes internos.

Reutiliza el trabajo realizado en U7 y la infraestructura comprobada de Gentle-AI.

No modifiques el agente predeterminado de OpenCode ni sus recursos ajenos.

No dependas de hidden como mecanismo de seguridad.

Verifica mediante el host que Adam-Orchestrator aparece como agente principal seleccionable y que Analyst y Reviewer no aparecen como perfiles principales propios.

## 3. Routing por fases

Conserva las siguientes ocho preferencias iniciales:

- Orchestration.
- Reconnaissance.
- Enumeration.
- Vulnerability Analysis.
- Exploitation.
- Post-Exploitation.
- Validation & Review.
- Reporting.

Mantén Reconnaissance y Enumeration separadas, permitiendo que ambas hereden el modelo común.

Estas preferencias no implican crear ocho agentes ni ocho workflows.

Implementa la precedencia:

Excepción de fase → Modelo común de Adam → Predeterminado del host, cuando se haya elegido heredar.

Permite personalizar variante o esfuerzo únicamente cuando el host lo soporte y pueda verificarse.

No hardcodees proveedores, modelos ni variantes.

No hagas fallback silencioso ante una referencia explícita que deja de estar disponible.

Mantén completamente independiente la especialidad del pentesting respecto al routing de modelos.

Exploitation y Post-Exploitation permanecerán como preferencias reservadas, sin ejecución operativa.

## 4. Instalación automática

Sustituye el selector individual de componentes del flujo Start setup por una instalación lógica de Adam-AI Core.

Resuelve automáticamente las dependencias implementadas y verificadas.

Reutiliza el planner, pipeline, managed ownership y ciclo reversible existente.

Conserva:

- Installation Plan.
- Human Approval.
- Backup.
- Apply.
- Verify.
- Managed Ownership.
- Remove.
- Rollback.

No declares Core completo cuando falte una dependencia obligatoria.

No instales ni anuncies MCPs, herramientas o workflows que todavía no estén implementados o verificados.

La instalación automática no autoriza conexiones externas, transferencias de evidencia, gastos ni ejecución de herramientas.

## 5. Seguridad

Preserva Scope-first, Evidence-first, Human-controlled y Agent != Model.

El Orchestrator no debe adquirir permisos adicionales por ser el agente principal.

Mantén el acceso controlado a Evidence y la entrega independiente de evidencia primaria al Reviewer.

No habilites delegación libre si no puedes vincular el despacho a la tarea, engagement, Scope, permisos y aprobaciones aplicables.

Comprueba la configuración efectiva del host. No confíes exclusivamente en el contenido de los archivos instalados.

Si el host no permite demostrar routing efectivo por fase, conserva la preferencia configurada, declara su estado no operativo y bloquea cualquier despacho que incumpla esa configuración.

No construyas un runtime LLM propio, un Execution Broker ni infraestructura fuera del MVP.

## 6. Documento maestro

Aplica el diff propuesto de adam-ai.md incorporando los ajustes de esta instrucción.

Registra un ADR breve que suceda las decisiones afectadas de U7 sin alterar su evidencia histórica.

Conserva el documento anterior en Git.

Informa del nuevo SHA-256 del maestro y del diff definitivo.

La modificación del hash queda autorizada exclusivamente por esta actualización arquitectónica.

## 7. Preservación del candidato anterior

Antes de modificar la implementación, conserva el candidato anterior de U7, su manifiesto, evidencias, capturas y dictámenes.

No pierdas trabajo ni atribuyas automáticamente los resultados anteriores al nuevo candidato.

La corrección sigue formando parte de U7, no de U8.

## 8. Aceptación observable

Demuestra en el laboratorio:

1. Start setup ya no obliga a seleccionar agentes o skills individualmente.
2. Configuración del modelo común.
3. Personalización opcional por fase.
4. Plan de instalación automática de Core.
5. Instalación reversible de los componentes.
6. Descubrimiento nativo de Adam-Orchestrator.
7. Analyst y Reviewer como subagentes.
8. Conservación de agentes y recursos ajenos.
9. Routing comprobado con proveedores sintéticos aislados, cuando sea soportado.
10. Los mismos permisos del rol al cambiar de modelo o fase.
11. Recuperación ante instalación parcial.
12. Retirada de Core sin eliminar Evidence, Engagements ni Engram.

## 9. Revisión y entrega

Clasifica el candidato corregido como riesgo alto.

Ejecuta las pruebas relevantes, regresiones de U1–U7 y comprobaciones reales mediante PTY.

Realiza la revisión correspondiente al nuevo candidato. Si RDD vuelve a bloquearse, documenta el impedimento sin reducir el riesgo ni repetir indefinidamente las solicitudes.

Entrega:

- Arquitectura final.
- Diff del documento maestro.
- Capturas reales de Start setup, model configuration e Installation Plan.
- Captura del selector de agentes de OpenCode.
- Evidencia de descubrimiento y restricciones de subagentes.
- Routing soportado y limitaciones.
- Infraestructura reutilizada de Gentle-AI.
- Resultados de pruebas.
- Identidad exacta del candidato.
- Estado de revisión y Git.
- Comando único para probar la U7 corregida.

No entregues otra propuesta preliminar salvo que encuentres una decisión de producto imprescindible o un impedimento material.

Implementa la corrección ahora.

No hagas staging, commit, push, PR, merge ni publicaciones.

No implementes U8.

Responde siempre en español.

L2 · Confirmados HEAD/U6, hash histórico del maestro y coincidencia de archivos, modos, tar y pruebas de U7. El directorio original de evidencias no se reutiliza para escribir.
L3 · Copia histórica separada en `.git/adam-ai-evidence/u7/core.UqXDgl56/baseline/`; dos copias aisladas de implementación. RED: Start setup seguía ofreciendo componentes. Nueva preferencia y precedencia verificadas en `./routing`. Maestro actualizado con autorización específica, SHA `42dc6e2efe8f583784afb2d3290236a2594b2a068ecd1a73e3047d1f20ca497f`, diff en `maestro.diff`. No se utilizó Engram personal como espejo.
L4 · T1–T3 integrados. Antes de T2, el paquete principal no compilaba: `undefined: offlineRoutedHost`. Después pasó `go test -count=1 -run 'TestU7Host|TestCoreHost|TestU7StartOffersCore|TestU7CoreApproval' .` en el runner aislado. La captura previa de T2 usa definiciones sintéticas y no se acepta como evidencia del producto instalado. No se ha solicitado aún consentimiento RDD para el candidato corregido.
L5 · El PTY integrado comprobó 0 → 3 roles y 4 skills → 0 y preservación de datos. Con `umask 002`, la preparación inicial creó un directorio no seguro: se corrigió el fixture sin rebajar la guarda y se repitió el recorrido y el selector real sobre lo instalado. El PTY U6 pasó con VTE y `/engram` en el mismo namespace. Las once pruebas Go inicialmente omitidas pasaron en sus runners aislados correctos. Se conservaron los intentos fallidos. SHA-256 del ELF: `406f26dcec808dfdc497a81eab79646c326c7b381b2300e6b4cd0ac9f42f2485`.
L6 · 2026-12-08 · Ante H1, a «¿Dónde debe poder descubrir OpenCode a Analyst y Reviewer?» el propietario respondió «Solo entorno privado (Recommended)»: «Core gestiona los dos roles, pero solo los carga como subagentes nativos en el entorno privado de una entrega aprobada. El proyecto compartido conserva Adam-Orchestrator como único agente de Adam visible para el host. Cambia dónde se verifica el descubrimiento de Analyst y Reviewer.» El candidato 01 no se aprobó. Su manifiesto, pruebas, evaluación de permisos y dictamen permanecen en el directorio de evidencia; no se reutilizan como aceptación del sucesor.
L7 · T5 integrado desde siete rutas declaradas. El instalador migra los formatos públicos `primary` y `subagent` con aprobación y recibos válidos, conserva archivos ajenos y compensa fallos intermedios. La comprobación local de `./intake` pasó. Pendientes T6, recorrido del sucesor y revalidación de H1.
L8 · T6 integrado desde siete rutas disjuntas. El diagnóstico de un interno no lo proyecta; sin destinatario interno correcto, resolución y aprobación no se transmite el paquete. El ensayo del catálogo compartido usa un agente ajeno de control que el host devuelve tanto como primario como destino, sin invocarlo. Las pruebas del canal pasaron en el árbol combinado. Las pruebas, identidad y dictamen del sucesor se guardan aparte de los del candidato 01.

L9 · Instrucción del propietario:

ADAM-AI — U7: CORRECCIÓN FINAL DE H1

Acepto los cinco criterios comprobados del candidato 02.

Autorizo exclusivamente la corrección de H1 para generar el candidato 03.

Implementa la solución propuesta:

- Preparar la selección y la revisión utilizando datos locales.
- Comprobar la autorización antes de realizar cualquier comunicación asociada a la entrega.
- Consultar el catálogo privado únicamente después de superar esa comprobación.
- Revalidar la disponibilidad y correspondencia del destinatario, modelo, fase, Scope y autorización antes de transmitir la evidencia.
- Si existe una discrepancia, rechazar la entrega sin fallback silencioso.

La cancelación, ausencia de autorización, autorización inválida o expirada deben producir cero mensajes por el canal de entrega al host.

Distingue las consultas explícitas de diagnóstico o configuración de las comunicaciones asociadas al despacho de una tarea. No introduzcas restricciones innecesarias sobre las primeras.

No añadas otra capa arquitectónica, otro servicio, un runtime ni un Execution Broker.

Conserva los cinco criterios ya comprobados y la experiencia de usuario:

- Adam-Orchestrator como único agente principal propio.
- Analyst y Reviewer privados.
- Configuración de modelos por fase.
- Instalación automática de Core.
- Gestión transparente de componentes internos.

Preserva el candidato 02 y sus evidencias.

Ejecuta las pruebas focalizadas de H1, las regresiones relevantes, PTY y la verificación independiente del candidato 03.

Si los seis criterios quedan satisfechos y no aparecen bloqueantes, inicia la revisión nativa RDD manteniendo el riesgo alto.

Ante un bloqueo del proveedor, documenta el impedimento sin repetir indefinidamente las solicitudes.

Entrega:

1. Corrección implementada.
2. Evidencia de cero mensajes ante cancelación y rechazo.
3. Resultado de los seis criterios de aceptación.
4. Identidad SHA-256 y árbol Git exacto del candidato 03.
5. Manifiesto definitivo.
6. Resultados de pruebas.
7. Estado de RDD.
8. Riesgos residuales.
9. Estado de Git.

No modifiques nuevamente adam-ai.md salvo que identifiques una contradicción material y la presentes para aprobación.

No hagas staging, commits ni publicaciones.

No implementes U8.

Continúa con la corrección y responde en español.
