# Corrección incremental · configurador de proyecto
Base `bootstrap/adam-ai` en `3e67bf82e8da2692c9b49731f862184ee5a2d678`. Local, sin ramas, commits ni publicación; U9 abierta, sin U10. Estimación inicial: más de 400 líneas; entrega no solicitada.
Comprobaciones: Go offline en `cmd/adam-ai`, TUI/PTY y OpenCode aislado con datos sintéticos; no usar instalaciones, sesiones ni credenciales del operador para ensayar.

## Specs

- S1. «Simplifica el menú normal:» con los cinco rótulos exactos de L1 §1. «No obligues al usuario a seleccionar individualmente skills, roles internos ni componentes obligatorios.»
- S2. «Retira del menú normal las pantallas operativas de:» L1 §2. «Conserva sus pruebas y reutiliza los controles internos.»
- S3. «La configuración del ecosistema debe permitir elegir el cliente compatible, destino, modelo común y excepciones por fase.» «Instala y configura automáticamente los componentes compatibles de Core mediante un único plan aprobado.» Dependencias según L1 §1.
- S4. «Adam-Orchestrator debe ser el único agente principal propio visible para el usuario.» «Preserva el agente predeterminado y las configuraciones ajenas.» Instalación verificable en proyecto normal y propiedad de instrucciones según L1 §3.
- S5. «El agente debe gestionar las evidencias durante su flujo de trabajo en OpenCode.» Acceso a evidencias e informes, almacenamiento y política de memoria según L1 §4. Decisión L10: «Adam propone (recomendado)». La propuesta no autoriza lectura ni escritura; una persona selecciona documento y engagement y confirma una sola vez. Política de memoria según L19: «Por proyecto (recomendado)», desactivada por defecto.
- S6. «Después de completar la separación de interfaces, verifica un recorrido mínimo con datos sintéticos:» pasos y límites de L1 §5. «Presenta capturas de la interfaz simplificada y evidencia del recorrido implementado.» Restricciones de L1 §6.
- S7. «El usuario debe poder habilitar Engram una sola vez por proyecto. Las evidencias confirmadas e íntegras deben registrar automáticamente su referencia, sin intervención manual adicional.» «Verifica la recuperación entre sesiones, el aislamiento entre proyectos y la desactivación de la memoria.» «No introduzcas nuevas pantallas ni confirmaciones innecesarias.» Se aplica la política L19 y se conservan las pruebas locales sin Engram.
- S8. «Respecto a RDD, utiliza únicamente una continuación válida del linaje existente. Si permanece bloqueado, documenta el estado y solicita una revisión técnica independiente, sin fabricar una aprobación nativa.»
- S9. «Una vez completado T3c, prioriza la consolidación del AGENTS.md propio de Adam-AI y las cinco Core Skills.» Objetivo y restricciones en L25; no añadir ejecución ni iniciar U10.
- S10. «Adam-Orchestrator debe poder descubrir y cargar las Core Skills pertinentes según la tarea, sin introducir todos los SKILL.md en cada petición.» «Verifica si es posible habilitar selectivamente la herramienta nativa skill con los permisos adecuados.» «No habilites indiscriminadamente otras herramientas ni relajes los controles de Scope y autorización.» Pruebas con proveedor local y límites exactos en L33.

## Tasks

- T1 · S1/S2/S6 · inline · menú y diagnóstico públicos separados, RED→GREEN, PTY y dos capturas comprobados; regresión de integración al final · sin commit.
- T2 · S3/S4 · escritura delegada, un solo escritor · instalación y retirada verificadas; B1 y B2 resueltos. Revisión nativa aprobada y reconocimiento confirmado; véase L8 para límites · sin commit.
- T3 · S5/S6 · T3a/F1 y T3b verificados; T3c verificado por separado, sin habilitar la memoria en ningún proyecto real. Revisión nativa de 35 rutas consentida, sin revisores ni recibo: la transición posterior volvió a ofrecer un inicio. Véanse L22 y L29 para los límites · sin commit.
- T4 · S6 · recorrido sintético verificado por tramos: configurador y OpenCode real con proveedor fijo; lectura nativa de referencias en un proceso nuevo del auxiliar. Segunda comprobación del catálogo, contrato, asociación, reapertura y retirada en L32. No se verificó el éxito de Engram desde el diálogo real en una única ejecución. U9 abierta; sin commit.
- T3c · S5/S7/S8 · verificado con Engram nativo, revisión independiente sin bloqueos y cinco regresiones conservadas y repetidas. El éxito de la recuperación en el diálogo real con Engram no se ensayó. Sin recibo RDD ni commit.
- T5 · S9 · implementación inline y revisión técnica independiente sin bloqueos: un principal, cinco skills, contrato solo para Adam, actualización y retirada verificadas; colisión con una quinta skill ajena documentada y cubierta. Riesgo 2/3: propiedad de recursos y contrato del agente. Sin commit.
- T6 · S10 · inline, verificado: cinco permisos por ID, carga selectiva en 2.4.3, casos negativos sin contenido y configuración ajena intacta. Revisión técnica independiente sin bloqueos; el plan de aprobación refleja los permisos y U7 mantiene su contrato. Riesgo 2/3, sin recibo RDD nuevo ni commit.

## Log

L1 · Solicitud original:

ADAM-AI — APROBACIÓN DE LA CORRECCIÓN ARQUITECTÓNICA

Apruebo la propuesta presentada y la separación entre
Adam-AI Configurator, Host Adapter, Core y laboratorio.

Autoriza el comienzo de una corrección incremental
del producto, antes de continuar la aceptación de U9.

OBJETIVO PRIORITARIO

Conseguir que Adam-AI funcione como un configurador
real y que OpenCode sea el entorno de trabajo diario
del pentester.

1. CONFIGURADOR

Simplifica el menú normal:

- Configure ecosystem
- Manage installation
- Advanced diagnostics
- About
- Quit

La configuración del ecosistema debe permitir elegir
el cliente compatible, destino, modelo común y
excepciones por fase.

Instala y configura automáticamente los componentes
compatibles de Core mediante un único plan aprobado.

No obligues al usuario a seleccionar individualmente
skills, roles internos ni componentes obligatorios.

Si falta una dependencia, identifica el requisito y
ofrece únicamente alternativas soportadas y aprobables.
No uses sudo ni instales paquetes de sistema.

2. SEPARACIÓN PRODUCTO / LABORATORIO

Retira del menú normal las pantallas operativas de:

- Engagements.
- Evidence.
- Memory status.
- Permissions por solicitud.
- Entregas manuales a Analyst y Reviewer.

Conserva sus pruebas y reutiliza los controles internos.
No elimines funcionalidades de U3-U8 sin justificarlo.

3. INTEGRACIÓN OPENCODE

Adam-Orchestrator debe ser el único agente principal
propio visible para el usuario.

Preserva el agente predeterminado y las configuraciones
ajenas.

Instala las instrucciones y skills necesarias utilizando
los mecanismos realmente soportados por OpenCode.

No sobrescribas AGENTS.md ni configuraciones existentes
sin aplicar las reglas de propiedad, backup y aprobación.

Verifica que el producto pueda instalarse en un proyecto
normal, no exclusivamente desde el lanzador de laboratorio.

4. EVIDENCE Y ENGRAM

El agente debe gestionar las evidencias durante su
flujo de trabajo en OpenCode.

El pentester debe poder localizar y consultar fácilmente
las evidencias y los informes de su trabajo.

Los identificadores, hashes, metadatos y referencias
internas deben gestionarse de manera transparente.

Evita duplicar archivos innecesariamente y evita
incorporar información sensible a Git.

Engram debe integrarse según una política explícita
de memoria, sin exigir registrar referencias manualmente
desde la TUI.

5. PRIMER RECORRIDO VERTICAL

Después de completar la separación de interfaces,
verifica un recorrido mínimo con datos sintéticos:

- Instalar Core mediante el configurador.
- Abrir el proyecto en OpenCode.
- Descubrir Adam-Orchestrator y sus skills.
- Comprobar las preferencias de modelos.
- Asociar un documento sintético a un engagement.
- Verificar su integridad y recuperar su referencia.

Las operaciones deben utilizar controles reales,
no depender exclusivamente de instrucciones de texto.

No afirmes que existe routing efectivo, inferencia
real o ejecución autónoma si no se ha verificado.

No crear otro runtime LLM, cliente conversacional
ni Execution Broker.

6. DESARROLLO Y ACEPTACIÓN

Trabaja incrementalmente, priorizando primero la
experiencia real del configurador.

Conserva las pruebas obtenidas en Ubuntu y Kali.
No repitas pruebas costosas que no hayan sido afectadas.

Presenta capturas de la interfaz simplificada y evidencia
del recorrido implementado.

Mantén U9 abierta hasta verificar el producto corregido.

No inicies U10, no publiques cambios ni crees commits
sin autorización independiente.

Si es necesario modificar el documento maestro,
presenta primero el diff para mi aprobación.

FIN DE LAS INSTRUCCIONES.

L2 · Menú: la prueba falló contra los seis rótulos anteriores y pasó tras separar el producto del laboratorio. Se corrigió un desbordamiento de cabecera a 18 columnas. `go test -run '^TestPassiveExecutable$' ./e2e` pasó (incluye prueba con PTY); capturas reales `01-configurator.png` y `02-diagnostics.png` en `.git/adam-ai-evidence/configurador-proyecto.YnmNXDYA/capturas/`. Primera captura rechazada por mezcla Gdk/Gtk; se fijó Gdk 3 para la herramienta de captura y la repetición produjo ambos PNG. No se modificó el maestro ni la evidencia histórica de U9.

L3 · Instalación de proyecto: el padre repitió `TestProjectSetupPTY` sin caché. La comparación con la base de `preview`, `--version`, la invocación sin terminal y el argumento inválido `install` no mostró cambios de stdout, stderr ni código de salida. `--help` incorpora la descripción del configurador. Resultado: `cli-project-differential.txt` junto a las capturas.

L4 · El verificador independiente observó en OpenCode 2.4.3 aislado que el único principal de Adam era `adam-orchestrator`, que se descubrieron las cuatro skills y que `default_agent` permaneció en `build`. Comprobó herencia y lectura de `fixture/demo#high`, no disponibilidad, autenticación, inferencia ni routing. Pasaron controles de cancelación, aprobación caducada, preservación de archivos ajenos, retirada y separación entre dos proyectos. El catálogo real aislado devolvió `data:[]`: no prueba la importación de un catálogo real no vacío. El padre abrió ambos PNG de T1; la captura de diagnóstico es pasiva y no prueba descubrimiento en el host.

L5 · Corrección solicitada al escritor: B1 mantiene la denegación de un directorio escribible por el grupo y debe mostrar un camino soportado a un destino privado; no se relajará la guarda ni se cambiarán permisos automáticamente. B2 conserva el texto original del laboratorio cuando solo hay conflicto de recibo; se mantiene la descripción del conflicto. Pendientes la corrección y su recomprobación. T3/T4 y U9 siguen abiertos. Sin revisión nativa aprobada ni publicación.

L6 · El escritor entregó la corrección B1/B2 con RED→GREEN; el padre repitió sin caché `go test -mod=readonly -count=1 -run 'Test(Project|PassiveExecutable|ApprovedSetupPTY)' ./e2e` (pasó). Se inició la recomprobación independiente limitada a B1/B2. En otro proyecto privado, con `default_agent` y `AGENTS.md` sintéticos, el padre observó que no se instalaron archivos antes de aprobar, que aparecieron el principal y cuatro skills y que la retirada restauró el árbol original. Capturas reales y texto: `.git/adam-ai-evidence/configurador-proyecto.YnmNXDYA/instalacion.cEJ3GEc5/`, `03-plan`, `04-installed`, `05-verified`, `06-withdrawn`. La verificación de instalación en esas imágenes no es inferencia ni verificación del catálogo. Evaluación nativa del candidato corregido: 21 rutas, riesgo alto por el control de propiedad, pendiente de revisión; índice sin cambios.

L7 · Recomprobación independiente limitada a B1/B2: rechazo sin escrituras ni cambios de modo en los cuatro casos (proyecto, ancestro, HOME y padre XDG escribibles por grupo), a 80×24 y 96×50. Instalación y retirada en la copia privada con el mismo HOME sintético satisfactorias. El mensaje del laboratorio coincide byte a byte con la base; en el producto un recibo inválido muestra conflicto y no permite iniciar una retirada. Sin cambios en U9 ni en el maestro. El resultado no cubre T3/T4.

L8 · Revisión nativa de T1/T2 autorizada por el propietario, cuatro perspectivas sobre 21 rutas. Candidato `sha256:f48a3118fe8fcdf33d4ed65f6e20f0a652f5271c7784d2a3ecd2ade085e3c1da`, linaje `review-ba2d78f768ece26b`, `gentle-ai.review-acknowledged/v1`, `authority: burned`. No se abrió corrección nativa. Se mantiene la limitación de ancestros transitables pero no legibles (0711); la revisión no garantiza recuperación tras una interrupción ni reconstrucción de recibos al cambiar XDG. Evidencia: `.git/adam-ai-evidence/configurador-proyecto.YnmNXDYA/review-acknowledged.json`. No es un permiso de publicación. Se inicia T3, sin inferencia ni actividades de pentesting.

L9 · Sonda de T3 sin modificar el producto: OpenCode 2.4.3 `--standalone`, PTY y namespace privado sin interfaz externa; la acción sintética apareció en la paleta y abrió su diálogo tanto por `.opencode/plugins/receipt/tui.ts` en el proyecto como por configuración solo del proceso. Sin el plugin, no apareció. No se necesitó modificar `cli.json` global. La sonda no leyó documentos ni escribió referencias ni comprobó permisos de herramientas del agente. Capturas y controles: `.git/adam-ai-evidence/configurador-proyecto.YnmNXDYA/host-documental.bfmKrTCd/`. El descubrimiento de una acción humana no satisface por sí solo «El agente debe gestionar las evidencias». La decisión pendiente cambia la autoridad del agente, no la configuración del perfil.

L10 · 2026-12-15. Elección del propietario: «Adam propone (recomendado)». Opción presentada: «Permitir a Adam-Orchestrator solicitar una asociación pendiente. El adaptador local presenta la selección y pide confirmación humana de un solo uso. La solicitud del agente no lee ni escribe evidencia por sí sola.» Se mantiene el límite de la pregunta: «solo una persona selecciona el documento y el engagement y confirma la escritura; el agente no recibe el contenido, acceso general a archivos, shell ni acceso a la memoria personal.» No se autorizó habilitar el plugin en el perfil real.

L11 · T3a: `go test -mod=readonly -count=1 ./evidencestore ./engagementstore ./projectdocs ./projectpaths` pasó para el escritor y el padre; `go vet ./projectdocs` pasó para el escritor. El padre comprobó también `Test(IndependentU6|ManualEvidenceReview|PassiveExecutable)` en `.` y `./e2e`. Hay evidencia de RED por ausencia del paquete, no de RED conductual previo por regla. No se reconstruye ni se declara esa evidencia. El servicio registra explícitamente el engagement sintético `demo` en borrador, separa selección y confirmación, devuelve un comprobante sin bytes y verifica la copia tras reabrir. En verificación independiente. La evaluación de riesgo alto abarca el espacio de trabajo acumulado (34 rutas), no un recibo de T3a. El evaluador no admite `--workspace-overlay` con `assess`; se usó la evaluación normal. No hay revisión nativa aprobada de este delta.

L12 · Sonda aparte, sin archivos nuevos instalados en el producto: OpenCode 2.4.3 aislado con agente de prueba, un proveedor local de respuestas fijas y herramienta `adam_propose_document` sin argumentos. Con el plugin, la herramienta fue la única ofrecida y el host devolvió únicamente el texto fijo; sin el plugin, ninguna fue ofrecida. En ambas sesiones se comprobaron las denegaciones de `read`, `bash`, `task` y `webfetch` y la ausencia del directorio de datos de evidencia de Adam. Sin inferencia ni llamadas externas. No prueba todavía la selección humana o la escritura por el adaptador final. Registros: `host-documental.bfmKrTCd/proposal-{absent,enabled}.log`, junto a las capturas de T3.

L13 · El verificador de T3a observó 11 pruebas independientes con 27 subcasos y `go vet ./projectdocs` satisfactorios. Primer intento con ancestro 0775 rechazado; repetición con fixture privado. No detectó escrituras antes de confirmar, reutilización del plan ni cruce de proyectos. La identidad de sesión en Go aún no prueba la vinculación de una sesión del host. Cancelar con el plan original desde una sesión distinta consume el plan sin publicar; no constituye aprobación.

L14 · El padre reprodujo F1 en dos namespaces Linux sin red: mismo binario y misma prueba de ida y vuelta; `/home` en el montaje raíz pasó y `/home` en tmpfs separado falló en `Open` con `unsafe project, HOME or XDG directory`. No se probó ni modificó el HOME real. Se pidió una corrección acotada con control negativo para submontajes bajo las raíces protegidas. Por separado, se instaló Core, se registró y confirmó el documento, se retiró Core y se reabrió el servicio con el mismo proyecto y XDG: comprobante idéntico, integridad intacta y fuente preservada. Evidencia: `t3a-mount-{same,separate}.log` y `t3a-core-withdrawal.log` en la carpeta de capturas y pruebas del configurador. S5 parcial, S6 y U9 abiertas.

L15 · El recheck independiente de F1 pasó con `/home` en el montaje de `/` y en tmpfs separado. Cuatro disposiciones inseguras fueron rechazadas sin escrituras. No se ensayó un remontaje entre selección y confirmación. El control de submontajes descendientes se mantiene.

L16 · T3b: el escritor ejecutó el recorrido del producto en OpenCode 2.4.3 aislado con proveedor de respuestas fijas, incluidos cancelación, confirmación, reapertura, actualización y retirada. El padre repitió `go test -mod=readonly -count=1 ./intake . ./projectdocs`: rechazado bajo `/tmp/opencode` (ancestro 0775), satisfactorio con TMPDIR privado. El texto del terminal muestra el mismo ID con `Local integrity: intact` antes y después de reabrir introduciendo ese ID; no es una recuperación desde Engram. Evidencia en `.git/adam-ai-evidence/configurador-proyecto.YnmNXDYA/t3b/host.qx1msyzZ/`. Los seis PNG tienen el mismo SHA-256; la ventana reabierta está vacía. No se aceptan como prueba visual; repetir las capturas con un control que detecte fotogramas vacíos. Evaluación nativa del espacio de trabajo: 47 rutas, riesgo alto por el límite de autorización; no es revisión aprobada. En curso verificación independiente de T3b y análisis de T3c. Sin nueva aceptación de Ubuntu/Kali ni cambios al maestro.

L17 · El padre reprodujo el fallo visual con dos textos distintos en VTE: el búfer cambiaba pero ambas capturas de la ventana exterior tenían el mismo hash. El arnés ahora captura el widget VTE tras repintar y comprueba que la aprobación y el comprobante cambien en al menos tres filas. Se repitió el recorrido en OpenCode 2.4.3 aislado: cancelación con cero copias, confirmación con una, verificación local por ID al reabrir y retirada sin perder datos. Las nuevas imágenes de aprobación y reapertura se abrieron y son legibles, en `t3b/visual.xdDm65cB/`. El comprobante inicial y el recuperado son visualmente idénticos, como corresponde. `git diff --check` pasó.

L18 · T3c: el puente U6 comprueba pertenencia exacta de una tupla conocida; no descubre un ID ni demuestra recuperación en el producto. El registro debe excluir bytes, rutas, prompts y aprobaciones. Una política optativa permanente por proyecto y una selección para un único documento difieren en qué referencias futuras se podrán registrar. L1/L10 no fijan esa duración. No se ha activado ninguna política ni usado la memoria personal.

L19 · 2026-12-15. Elección del propietario: «Por proyecto (recomendado)». Opción presentada: «La persona lo habilita una vez para ese proyecto. Las futuras asociaciones confirmadas registran su referencia automáticamente hasta que se desactive; no hay que marcar cada documento.» Límite presentado: «En ambos diseños la memoria empieza desactivada. Solo se guardan los IDs de engagement y evidencia y el SHA-256 de una copia confirmada e íntegra; nunca el archivo, su ruta ni el chat. Esta elección define el producto, no activa la memoria en tu entorno.»

L20 · El verificador independiente de T3b observó caducidad del diálogo tras 125 s, rechazo al cambiar de sesión, cancelación sin artefacto y un único artefacto desde la interfaz al confirmar. No encontró ninguno de los 11 valores documentales o internos comprobados en 20 peticiones del proveedor sintético. La retirada preservó datos y archivos ajenos, y rechazó recursos propios modificados. El diálogo protege el canal del agente, no a otros procesos locales del mismo UID. La caducidad antes de abrir el diálogo se examinó por código, no por ejecución. Tras reabrir, todavía hay que introducir el ID a mano; no satisface por sí solo la localización fácil de S5. Sin inferencia ni cierre de U9.

L21 · Regresiones de T3b incorporadas sin modificar el producto. El padre repitió los tres paquetes Go; pasaron. El escritor verificó los recorridos corto y `--long` con respuestas fijas. El primer recorrido corto detectó un error de lectura de los hashes partidos en filas por VTE; el arnés se corrigió y ambos recorridos pasaron. El largo acredita que el diálogo abierto caducó sin escribir. Resultados y capturas en `t3b/regression.8Y0K4Kmv/`. La evaluación global fue alta (47 rutas); el candidato de revisión nativa relativo al árbol reconocido de T1/T2 contiene 35 rutas, sin bitácoras ni datos de los ensayos. No hay recibo de revisión de T3. U9 sigue abierta.

L22 · El propietario eligió «Revisar este cambio». START respondió `created`, estado `reviewing`, para el objetivo `sha256:c3b85d4316421282050aa17dabdd5e5fda48acf2618ebc1b3994aeb6f4906d12`, linaje `review-a9b702219daa9343`. Al ejecutar exactamente su STATUS, incluida la vinculación opaca del repositorio, el proveedor volvió a pedir la selección de no rastreados. La entrega de esa selección, utilizando su forma exacta y el mismo conjunto, devolvió el mismo objetivo pero un nuevo paso `fresh_target_ready` y ningún revisor. No se repitió START, ni se fabricó una continuación, ni se emitió recibo. No se tocó el índice, no se publicó nada y no se desactivó la revisión. Esto no invalida los resultados funcionales.

L23 · Disposición del propietario: «Continuar sin informar». No se realizó ninguna operación en GitHub. El consentimiento nativo ya fue utilizado para crear la autoridad; el menú sobre el informe no abrió un consentimiento nativo nuevo. No se reutilizó la opción de omisión ni se cambió el candidato congelado.

L24 · Avance independiente de T3c: en un namespace privado de Linux, el CLI suministrado de Engram 3.7.2 se montó de solo lectura; solo existía loopback y no se montó ningún perfil. Con dos almacenes temporales y el mismo engagement `demo`, el lector recuperó la referencia de cada proyecto sin recibir un ID de evidencia. Cada almacén contenía una observación y cero prompts. Una modificación del documento dejó intacta la referencia en memoria pero cambió el digest local. Primer intento rechazado por esperar `prompts: []`; el CLI representó cero prompts con `null`. La sonda corregida exigió explícitamente cero y pasó. Evidencia: `t3c-reference.FPnUfBta/result.json` y `probe.py`. No prueba política, persistencia ni búsqueda en el producto; el adaptador proyectado deberá verificar la copia local antes de presentar una referencia de memoria como válida.

L25 · Petición del propietario:

Continúa con T3c e integra la política de memoria
por proyecto que aprobamos.

El usuario debe poder habilitar Engram una sola vez
por proyecto. Las evidencias confirmadas e íntegras
deben registrar automáticamente su referencia,
sin intervención manual adicional.

Verifica la recuperación entre sesiones, el aislamiento
entre proyectos y la desactivación de la memoria.

No introduzcas nuevas pantallas ni confirmaciones
innecesarias.

Respecto a RDD, utiliza únicamente una continuación
válida del linaje existente. Si permanece bloqueado,
documenta el estado y solicita una revisión técnica
independiente, sin fabricar una aprobación nativa.

Una vez completado T3c, prioriza la consolidación
del AGENTS.md propio de Adam-AI y las cinco Core Skills.

Quiero empezar a validar el comportamiento de
Adam-Orchestrator como agente especializado, no
seguir ampliando la infraestructura de evidencias.

No hagas commits, no publiques cambios y no inicies U10.

L26 · En el worktree original se ejecutó una vez el STATUS exacto conservado en la respuesta START concedida de `review-a9b702219daa9343`. Volvió a `collect / intended_untracked_selection_required`, para otro objetivo, sin ofrecer revisores para el objetivo aprobado. No se ejecutó un START, no se reconstruyó otra continuación ni se cambió el modo. T3c continúa en el worktree `adam-ai-worktrees/t3c`, HEAD separado en la misma base, con las fuentes locales de T3b intactas como punto de partida. No hay aprobación nativa de T3c. Se conserva el original para comparación y el trabajo de infraestructura termina en la integración pedida.

L27 · Primera entrega T3c: opción OFF/ON en la pantalla y el plan existentes, binding privado por proyecto, confirmación documental y recuperación integradas. El padre repitió `go test -mod=readonly -count=1 ./intake . ./evidencememory ./projectdocs`: cuatro paquetes aprobados. El escritor observó el recorrido local en OpenCode 2.4.3 y el fallo seguro de Engram al no poder iniciar un namespace anidado. No se verificó un registro nativo desde el producto en ese intento. En el host no existe el montaje `/adam-engram`; por separado, el padre ejecutó el binario de distribución 3.7.2 en el aislamiento estricto de un solo nivel y obtuvo su versión. Se encargó corregir el suministro privado para proyectos normales y probar con el propio producto, sin perfiles, instalaciones, red ni relajación del aislamiento. Evidencia: `t3c-product.fwybcx27/{parent-packages.log,first-level-engram.log}`. No se ha llamado a otro linaje.

L28 · El producto admite la distribución nativa de Engram suministrada previamente en el HOME verificado; se abren y sellan sus bytes antes de pasarlos por descriptor a `bwrap`. El escritor observó la recuperación sin ID en procesos nuevos de dos proyectos con el mismo engagement, una tupla y cero prompts por base, rechazo de copia modificada, ausencia de registro retroactivo y desactivación sin alterar la base poblada. El padre repitió `ADAM_TEST_NATIVE_REFERENCES=1 go test -mod=readonly -count=1 -v -run '^TestProjectNativeReferences$' ./e2e`: PASS sin omisión. Evidencia `t3c-product.fwybcx27/parent-native.log`. Es el configurador y el auxiliar reales con Engram 3.7.2, no una ejecución de OpenCode más Engram en un único proceso. Se solicitó la revisión técnica independiente sin usar otra autoridad RDD.

L29 · La revisión técnica independiente repitió `TestProjectNativeReferences` sin omisión y verificó la política con cuatro pruebas adicionales: consentimiento y reconfiguración, límites de acceso, retirada y vista del sandbox. `go vet` no señaló problemas. No encontró bloqueos. El diálogo con fallo seguro y el auxiliar con Engram nativo se probaron por separado; no se observó una localización exitosa con ambos a la vez. Se encargó conservar las regresiones, sin añadir funcionalidad documental. Para T5, el §24 del maestro enumera cinco skills; el ADR 0007b describe cuatro en el laboratorio de U7. El registro de ese ensayo histórico no prueba lo que se instala hoy en un proyecto normal.

L30 · T3c: el padre repitió las cinco regresiones incorporadas, sin omitir las pruebas nativas. Una evaluación de riesgo de solo lectura no pudo emitir un nivel porque requería una declaración de archivos no rastreados. No se inició ni buscó otro linaje. T5: antes de modificar el producto falló la instalación verificada de la quinta skill y faltaba el procedimiento en el principal instalado. No se cambió `adam-ai.md` ni el conjunto histórico de U7.

L31 · T5: Core incluye el contrato propio en el principal y entrega las cinco skills en el plan aprobado del proyecto. Dos generaciones anteriores de la definición se reconocen solo con propiedad verificable. La prueba PTY con el binario anterior comprobó tanto actualización 4→5 como retirada directa sin actualizar; los tests ordinarios también cubren ambos formatos anteriores. OpenCode 2.4.3 aislado descubrió un solo principal de Adam y las cinco skills en sus rutas; en la solicitud al proveedor fijo apareció el contrato completo al seleccionar Adam, no con el agente ajeno. No hubo inferencia. Se corrigió una expectativa obsoleta de 13 archivos de estado: la quinta skill tiene un recibo adicional. Pasaron seis paquetes y el grupo e2e del configurador, incluida la prueba nativa de referencias. Cinco casos de evaluación manual en `cmd/adam-ai/README.md` distinguen obediencia semántica de entrega de instrucciones.

L32 · El verificador repitió el host y las pruebas de T5 en copia privada, sin bloqueos. El contrato llegó una sola vez al principal seleccionado, los archivos del operador conservaron identidad y contenido y el catálogo del host devolvió las cinco skills. Las sondas comprobaron las dos generaciones anteriores del principal, rechazo de archivos editados o reemplazados y preservación de skills ajenas. Si la quinta ruta ya contiene un archivo ajeno, el plan se detiene incluso para retirar la instalación antigua: se documentó la limitación sin aflojar la propiedad. Las regresiones incorporadas, el paquete `intake` completo, `go vet ./core ./intake` y `git diff --check` pasaron. La generación anterior a la propuesta se verificó con fixtures, no con otro binario histórico. Evidencia: `t5-contract.AVOjleXX/`, en particular `independent-host-result.json`, `independent-operator-result.json`, `prior-binary.log` y `04-receipt.png`. T3c: `t3c-product.fwybcx27/independent-native.log`. El maestro y ambos índices siguen intactos; sin recibo RDD nuevo, sin publicación ni U10. El paso siguiente es evaluar las respuestas a los cinco casos con un modelo y una sesión elegidos por el operador.

L33 · Petición del propietario:

Antes de autorizar la prueba con un modelo real,
resuelve la carga contextual de skills.

Esta capacidad es fundamental para Adam-AI.

Investiga cómo Gentle-AI implementa la carga contextual
de skills y reutiliza los mecanismos compatibles
de OpenCode 2.4.3.

Adam-Orchestrator debe poder descubrir y cargar
las Core Skills pertinentes según la tarea,
sin introducir todos los SKILL.md en cada petición.

Verifica si es posible habilitar selectivamente
la herramienta nativa skill con los permisos adecuados.

No habilites indiscriminadamente otras herramientas
ni relajes los controles de Scope y autorización.

Utiliza el proveedor local simulado para verificar:

- Disponibilidad de la herramienta skill.
- Solicitud explícita de una Core Skill.
- Entrega efectiva de su contenido al agente.
- Comportamiento ante una skill no permitida
  o inexistente.
- Ausencia de cambios en las configuraciones ajenas.

Distingue la capacidad técnica de cargar una skill
de la decisión inteligente del modelo de utilizarla.

No crees un motor propio de carga de skills si
OpenCode ya proporciona esta funcionalidad.

Una vez resuelto, presenta el resultado y retomamos
la autorización de la prueba con un modelo real.

No hagas commits ni inicies U10.

L34 · T6: el patrón de Gentle AI en `internal/assets/opencode/orchestrator.md:138–143` distingue la selección por tarea de la carga nativa por ID. En 2.4.3 no se necesita otro cargador ni abrir `read`. RED: el principal T5 no ofrecía `skill`; falló la prueba del nuevo contrato. GREEN: en siete sesiones nuevas del host con proveedor fijo, las cinco peticiones permitidas entregaron solo el cuerpo solicitado; la instalada ajena devolvió `permission.rejected` y la ausente, `tool.execution`, ambas sin contenido. El agente predeterminado, la configuración ajena y la skill del operador se conservaron. Evidencia: `t6-native-skills.jLuTchK2/{skill-result.json,host-result.json,withdrawal.txt}`. Se preservaron las pautas de T5, su actualización o retirada con recibo, y la separación de U7. Las llamadas fueron guionizadas: no evalúan decisiones del modelo. Revisión técnica independiente y cierre de la suite pendientes.

L35 · Cierre de T6. La verificación independiente reprodujo el límite T5, las cargas permitidas, las denegaciones y la actualización T5→T6. El permiso selecciona un ID del host, no una firma ni un hash. Se corrigió el plan que aún decía «No tools» y enumeraba cuatro skills: RED y GREEN para proyecto y laboratorio, incluidos instalación, retirada y confirmación. La suite final de los 13 paquetes pasó con `umask 077`; `go vet` y `git diff --check` pasaron. La primera suite y las pruebas Go del verificador fallaron con directorios escribibles por el grupo; no se relajó la guarda. El driver independiente no completó la retirada; la prueba del host del producto sí la completó, también tras el cambio de pantalla. No se activaron las pruebas opcionales de referencias nativas ni de caducidad prolongada en T6. RDD: `assess` no determinó una clasificación para el árbol mixto sin declaración de no rastreados; no se inició otro linaje. Sin staging, commit, U10, modelo real ni cambio de perfiles. La autorización para inferencia real sigue pendiente.
