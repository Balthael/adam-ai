# U4 — Engagement, Scope y Rules of Engagement
Objetivo: evaluar declaraciones de alcance sin red ni ejecución. Rama existente: `bootstrap/adam-ai`; entrega local sin staging ni commit.
Runner: Go 1.26 en laboratorio aislado; pruebas de dominio, almacenamiento, Charm y PTY. No hay espejo en Engram por instrucción del propietario.

## Specs
- S1. «Lee adam-ai.md, AGENTS.md y los ADR aceptados.» «No modifiques adam-ai.md.»
- S2. «El Core debe ser independiente del Host, del modelo de IA y de la interfaz TUI.» Modelo según §3 de L1.
- S3. «Las exclusiones deben prevalecer sobre las inclusiones.» Formatos admitidos y rechazados según §4 de L1.
- S4. «Si una restricción no puede evaluarse, no presentes la operación como autorizada.» RoE y decisión completa según §§5–6 de L1.
- S5. «Mantén los engagements separados del registro de instalaciones de U3.» «Al modificar el alcance debe cambiar su versión.» Controles de §7.
- S6. «El usuario no debe editar JSON manualmente.» Creación, consulta, confirmación y evaluación según §8; preservar U3 según §9.
- S7. «Utiliza un reloj controlado en las pruebas temporales.» Matriz, PTY y regresiones según §10; aislamiento y prohibiciones de §11.
- S8. «Capturas reales de la experiencia de usuario.» Entrega y límites de §12.
- S9. «Muestra en la confirmación la ventana temporal completa, incluyendo fracciones de segundo cuando existan.»
- S10. «Aplica cualquier ajuste de permisos exclusivamente a recursos nuevos cuya propiedad esté demostrada.» «Comprueba nuevamente las máscaras 0002, 0022, 0077 y 0277.»
- S11. «El lanzador de U3 no debe habilitar U4 debido a variables heredadas.» «Comprueba que U3 no accede al estado de engagements.»
- S12. «No atribuyas automáticamente los resultados admitidos del candidato original al nuevo.»
- S13. «Rechaza expresamente el caso +00:60.» «Aplica una política coherente tanto al formulario como a la lectura de registros persistidos, evitando rutas alternativas que admitan fechas inválidas.»
- S14. «No ocultes advertencias de recuperación por truncamiento o por la presencia de múltiples líneas.»
- S15. «Cuando sea seguro, distingue los registros válidos de las entradas rechazadas y muestra una advertencia comprensible.» «Mantén Fail Closed para cualquier engagement cuya integridad no pueda comprobarse.»
- S16. «Si una prueba no puede demostrar el comportamiento esperado bajo un ejecutor privilegiado, informa explícitamente de esa limitación.»
- S17. «Contrasta el problema observado con la incidencia #6368.» «Distingue una revisión alternativa de una aprobación nativa de Gentle-AI.» «No implantes todavía esa política, no desactives RDD y no eludas controles existentes.»
- S18. «No utilices alcanzar la última fila como única evidencia de revisión completa.» Presentar los campos materiales de L13; «Si cambia el contenido del engagement, invalida la confirmación anterior.»
- S19. «Las pruebas PTY deben inspeccionar las filas realmente visibles de cada cuadro, no únicamente todas las filas generadas por el renderer.» Reproducir 35×9 → 96×9, edición, navegación, cancelación y confirmación legítima de L13.
- S20. «No atribuyas esa aprobación al candidato corregido.» Verificar compatibilidad, integridad y revisión de la identidad nueva según L13.

## Tasks
- T1 · S1–S4, S7 · inline · verificada · RED tipos ausentes; GREEN `go test ./core`
- T2 · S5, S7 · inline · verificada · RED Store inexistente; GREEN `go test ./engagementstore`
- T3 · S6–S8 · inline · verificada · PTY: RED sin entrada; GREEN crear, cancelar, confirmar, consultar y evaluar; lanzador compiló y salió con 0
- T4 · S1–S8 · inline + verificación independiente · verificación funcional completada · ADR 0004, seis capturas reales, suites aisladas y recheck; revisión nativa separada de la aceptación del propietario

- T5 · S9–S12 · inline + verificación independiente · correcciones verificadas; pendiente de revisión nativa por candidato · sin commit
- T6 · S13–S17 · inline; flujo, almacén y regresiones comparten superficies · correcciones verificadas; dictamen nativo y aceptación separados · sin commit
- T7 · S18–S20 · inline; una corrección del flujo de revisión con su PTY · verificación funcional e independiente completada; dictamen nativo separado y ligado a identidad · sin staging ni commit

## Log
L1 — Solicitud original:

# ADAM-AI — U4: ENGAGEMENT, SCOPE Y RULES OF ENGAGEMENT

U3 queda formalmente cerrada mediante el commit local:

659f8f4446ba62a696705ddc7fe61cb28110c5a6

Autorizo la implementación local de U4 dentro del alcance definido a continuación.

## 1. Contexto obligatorio

Lee adam-ai.md, AGENTS.md y los ADR aceptados.

Presta especial atención a las secciones:

- 15. Core Portable.
- 16. Engagement.
- 17. Scope.
- 18. Approval Gates.
- 33. UX del configurador.
- 37. Security Methodology.

Verifica el estado del repositorio y la integridad del documento maestro.

No repitas la auditoría general de Gentle-AI.

## 2. Objetivo

Construir el primer incremento funcional del Cybersecurity Core de Adam-AI.

Implementar:

- Engagement.
- Scope.
- Target.
- Rules of Engagement.
- Validación determinista de Scope.
- Persistencia local de engagements.
- Una experiencia sencilla para crear y consultar un engagement de prueba.

El Core debe ser independiente del Host, del modelo de IA y de la interfaz TUI.

## 3. Modelo de Engagement

Representa como mínimo:

- Identificador.
- Nombre.
- Cliente.
- Objetivos.
- Referencia de autorización.
- Estado de la autorización declarada.
- Scope.
- Rules of Engagement.
- Ventana temporal.
- Estado del engagement.
- Fechas de creación y actualización.

No almacenes credenciales reales.

Una referencia de autorización registrada no demuestra por sí sola la existencia de autorización legal.

Distingue borradores de engagements explícitamente aprobados por el operador.

## 4. Scope

Implementa una representación estructurada y versionada del alcance.

Como primera implementación, admite:

- Direcciones IPv4 e IPv6.
- Redes CIDR.
- Dominios exactos.
- Exclusiones explícitas.

Utiliza las primitivas de la biblioteca estándar de Go cuando sea viable.

No interpretes automáticamente un dominio como autorización para todas sus direcciones IP o subdominios.

No realices consultas DNS.

No implementes todavía comodines, rangos arbitrarios ni expresiones complejas de alcance.

Rechaza explícitamente los formatos no soportados.

Las exclusiones deben prevalecer sobre las inclusiones.

## 5. Rules of Engagement

Representa inicialmente:

- Métodos permitidos.
- Métodos prohibidos.
- Restricciones.
- Ventana de trabajo.
- Límites declarados.
- Requisitos de aprobación.

No implementes todavía ejecución de herramientas, rate limiting operativo ni Approval Gates de acciones concretas.

Si una restricción no puede evaluarse, no presentes la operación como autorizada.

## 6. Scope Validator

Implementa un evaluador determinista que reciba el engagement y una solicitud estructurada de evaluación.

Debe comprobar:

- Existencia del engagement.
- Estado de autorización.
- Vigencia temporal.
- Validez del objetivo.
- Inclusión en Scope.
- Exclusiones.
- Método solicitado.
- Prohibiciones.
- Restricciones aplicables.

Devuelve una decisión estructurada con:

- Resultado.
- Motivo.
- Target evaluado.
- Versión del Scope.
- Restricciones relevantes.
- Requisitos de aprobación pendientes.

Aplica Fail Closed ante información incompleta, inválida, ambigua o no soportada.

Distingue estar dentro de Scope de estar autorizado para ejecutar una acción concreta.

U4 no debe conceder autorización de ejecución ni pretender aplicar controles sobre las herramientas nativas de OpenCode.

No utilices un LLM para tomar estas decisiones.

## 7. Persistencia

Utiliza un espacio de estado propio de Adam-AI, compatible con XDG.

Mantén los engagements separados del registro de instalaciones de U3.

Protege los datos mediante permisos restrictivos.

Evita sobrescrituras accidentales, escrituras parciales y accesos a rutas ajenas.

Al modificar el alcance debe cambiar su versión.

No introduzcas una base de datos nueva, un servicio remoto ni un sistema de persistencia excesivamente complejo sin justificación.

No almacenes datos en Engram todavía.

## 8. Experiencia de usuario

Conserva la interfaz Charm v2 y nuestra identidad visual.

Implementa una entrada sencilla para:

- Crear un engagement.
- Consultar engagements existentes.
- Revisar Scope y Rules of Engagement.
- Confirmar explícitamente los datos introducidos.
- Evaluar un objetivo de prueba.
- Mostrar claramente el motivo de una denegación.

El usuario no debe editar JSON manualmente.

Aplica Progressive Disclosure.

Presenta información esencial y deja los detalles técnicos bajo demanda.

No conviertas el configurador en un cliente conversacional propio ni en una plataforma completa de gestión de pentests.

## 9. Relación con U3

Conserva Engagement Intake como skill independiente.

No modifiques la skill instalada ni introduzcas integraciones automáticas entre OpenCode y el Core en esta unidad.

Una skill puede orientar la recopilación de información, pero no sustituye el modelo estructurado de Engagement ni la validación determinista.

Preserva el ciclo de instalación y retirada de U3.

## 10. Pruebas obligatorias

Implementa pruebas deterministas para:

- Creación y consulta de engagements.
- Persistencia y lectura posterior.
- Autorización ausente.
- Engagement en borrador.
- Ventana temporal inválida, futura o expirada.
- IP dentro y fuera de Scope.
- CIDR.
- IPv6.
- Dominio exacto y subdominio no autorizado.
- Exclusiones y prioridades.
- Métodos prohibidos o desconocidos.
- Restricciones no evaluables.
- Solicitudes ambiguas.
- Cambios de versión de Scope.
- Estado corrupto o incompleto.
- Protección de archivos existentes.
- Cancelación de formularios.
- Navegación y confirmación mediante PTY.

Utiliza un reloj controlado en las pruebas temporales.

Comprueba también que U1, U2 y U3 conservan su comportamiento.

Actualiza la CI dedicada si requiere cubrir los nuevos paquetes.

## 11. Seguridad y restricciones

Trabaja únicamente con datos sintéticos, HOME y workspace aislados.

No ejecutes herramientas contra objetivos.

No realices escaneos, resolución DNS ni conexiones externas durante las pruebas del Core.

No implementes todavía:

- Ejecución de herramientas de pentesting.
- Approval Gates operativos.
- Agentes Analyst o Reviewer.
- Routing de modelos.
- MCP adicionales.
- Engram.
- Evidence.
- U5.

No modifiques mi configuración real de OpenCode.

No introduzcas dependencias innecesarias ni abstracciones prematuras.

No modifiques adam-ai.md.

No hagas staging, commits, push, PR, merge, ramas nuevas, releases ni publicaciones.

## 12. Entregables

Presenta:

1. Resumen de implementación.
2. Modelo real de Engagement, Scope y RoE.
3. Arquitectura del Core y separación respecto a la TUI.
4. Archivos creados y modificados.
5. Ejemplos de decisiones del Scope Validator.
6. Capturas reales de la experiencia de usuario.
7. Resultados de pruebas.
8. Evidencia de Fail Closed.
9. Comando único para probar U4 en laboratorio.
10. ADR breve de la unidad.
11. Estado de Git.
12. Riesgos residuales y limitaciones.

Distingue HECHO CONFIRMADO, HIPÓTESIS, PROPUESTA DE DISEÑO y NO VERIFICADO.

Si encuentras una decisión material no resuelta por adam-ai.md o esta autorización, informa antes de ampliar el alcance.

Responde siempre en español y explica pedagógicamente las decisiones técnicas.

Comienza U4.

L2 — Base limpia `659f8f4446ba62a696705ddc7fe61cb28110c5a6`, maestro `18da8fe71cc642c025c4e5faa633dd50f011b56397a2b32ec3d255f7ac64bf06`. Los entregables comparten el contrato del dominio; implementación secuencial sin escritores concurrentes. Estimación superior a 400 líneas. Sin publicación ni commits por disposición del propietario.

L3 — Pruebas focalizadas dentro de bwrap, sin red. El Core deniega restricciones pendientes, exclusiones, estados inválidos y versiones inconsistentes. El almacén conserva archivos ajenos y no sigue enlaces. VTE: seis capturas del binario. Comparación del ejecutable base frente al candidato: stdout, stderr y exit code idénticos para entrada redirigida sin argumentos, `preview`, `--help`, `--version` y argumento inválido. Riesgo: ítem 2 (validación de declaraciones y protección del estado local). Ningún método concede ejecución.

L4 — `go mod verify` pasó. Suite final: 6 paquetes de Adam y colorprofile; `go vet` sin diagnósticos. Compartidos: 7 pasaron y 1 no contiene pruebas. El primer intento de suite y vet terminó por SIGKILL, sin causa confirmada; ambos pasaron en serie con `GOFLAGS=-p=1 GOMAXPROCS=2`. CI alojada no ejecutada. Verificación independiente: 78 subpruebas y comparación de U3, con convivencia en ambos órdenes. Se incorporaron las matrices de política y de integridad como regresiones. Se reprodujeron y corrigieron el descarte de texto pegado, el diagnóstico genérico de comodines y la publicación de un archivo ilegible con umask restrictiva. Recheck del binario final: 11/11 en PTY y prueba de umask aprobada. Sin staging, ramas, commits ni publicación.

L5 — Evidencia del candidato original: `review-97674bf585d833fe`, identidad `sha256:81ce38a8503f72408e9b32bd79b36743c3782fa2fc526165b3e52918efc4c971`, árbol `1e1ba27eec264d18af89552f7f3a54b4575db442`. Tres resultados admitidos (resiliencia, legibilidad, fiabilidad); riesgo pendiente: `reviewer_result_not_admissible`, después `lens_already_in_progress`. No aprobado. Reproducciones aisladas: `.123456789Z` y `.987654321Z` se mostraron idénticos aunque el evaluador respetó ambos límites; `0277` dejó `state` en `0500` y falló el reintento con máscara normal; U3 mostró Engagements con `ADAM_AI_U4_LAB=1` heredada y preservó el centinela externo. El original no se modifica ni se vuelve a enviar.

L6 — Solicitud del propietario:

# ADAM-AI — U4: DESBLOQUEO Y CORRECCIÓN DEL CANDIDATO

Acepto los resultados de tu investigación y las tres reproducciones confirmadas.

Modifico expresamente mi instrucción anterior: ya no es obligatorio completar la recopilación de review-97674bf585d833fe antes de comenzar las correcciones locales, siempre que se preserve la evidencia original y se respeten los mecanismos de revisión.

No quiero que un bloqueo administrativo del proveedor de revisión paralice indefinidamente el desarrollo de Adam-AI.

## 1. Preservación de la revisión original

Conserva:

- Review: review-97674bf585d833fe.
- Identidad: sha256:81ce38a8503f72408e9b32bd79b36743c3782fa2fc526165b3e52918efc4c971.
- Árbol: 1e1ba27eec264d18af89552f7f3a54b4575db442.
- Los tres resultados admitidos.
- Las reproducciones de los defectos.
- Los diagnósticos reviewer_result_not_admissible y lens_already_in_progress.

No modifiques manualmente los registros de revisión.

No sigas reenviando indefinidamente la misma solicitud de riesgo sin evidencia de que el estado haya cambiado.

Si existe un procedimiento nativo documentado para sustituir o cerrar una revisión incompleta, puedes utilizarlo dentro de las restricciones autorizadas.

No declares aprobada la revisión original.

## 2. Autorización de correcciones

Autorizo corregir los tres defectos confirmados y construir un nuevo candidato local de U4, siempre que ello no implique eludir un bloqueo técnico impuesto por el mecanismo nativo.

### A. Precisión temporal

- Conserva la precisión temporal aceptada por el modelo.
- Muestra en la confirmación la ventana temporal completa, incluyendo fracciones de segundo cuando existan.
- Utiliza una representación canónica y una zona horaria explícita.
- Garantiza que los datos mostrados coincidan exactamente con los persistidos.
- Conserva el comportamiento correcto del evaluador.
- Añade pruebas de regresión para presentación, persistencia y límites temporales.

### B. Persistencia y UMASK

- Corrige el comportamiento reproducido con umask 0277.
- Mantén permisos 0700 para directorios gestionados y 0600 para archivos sensibles.
- Aplica cualquier ajuste de permisos exclusivamente a recursos nuevos cuya propiedad esté demostrada.
- No modifiques permisos de directorios preexistentes ajenos.
- Evita dejar recursos parciales que impidan reintentar una operación.
- Si no es posible recuperar un fallo de forma segura, informa claramente del estado parcial.

Comprueba nuevamente las máscaras 0002, 0022, 0077 y 0277.

### C. Aislamiento de laboratorios

- El lanzador de U3 no debe habilitar U4 debido a variables heredadas.
- Cada lanzador debe establecer explícitamente las funcionalidades permitidas.
- No confíes en valores heredados para activar funcionalidades adicionales.
- Conserva el aislamiento de HOME, XDG y workspace.
- Añade pruebas con variables contaminadas deliberadamente.
- Comprueba que U3 no accede al estado de engagements.

No conviertas las variables de entorno en mecanismos de autorización de operaciones de seguridad.

## 3. Validación

Ejecuta:

- Pruebas de regresión de los tres defectos.
- Suite completa propia de Adam-AI.
- Pruebas PTY.
- Pruebas de persistencia.
- Pruebas de Scope Validator.
- Pruebas de aislamiento.
- Compatibilidad con U1, U2 y U3.
- go vet.
- go mod verify.
- git diff --check.

Conserva las pruebas anteriores y el documento maestro.

## 4. Revisión del candidato corregido

Cuando las correcciones estén verificadas, identifica el nuevo candidato y solicita una revisión completa mediante el procedimiento nativo soportado.

No atribuyas automáticamente los resultados admitidos del candidato original al nuevo.

Si el proveedor impide iniciar una nueva revisión debido al estado pendiente de la anterior, informa del bloqueo exacto, de los procedimientos consultados y de las alternativas oficialmente soportadas.

No falsees resultados, no fuerces aprobaciones y no desactives controles.

El bloqueo de revisión no autoriza un commit ni una aceptación formal.

## 5. Entregables

Presenta:

- Correcciones realizadas.
- Archivos afectados.
- Resultados reales de pruebas.
- Evidencia de cierre de los tres defectos.
- Estado de la revisión original.
- Identidad del nuevo candidato.
- Estado de la nueva revisión.
- Riesgos residuales.
- Recomendación de aceptación.

## Restricciones

No hagas staging, commits, push, PR, merge ni publicaciones.

No modifiques adam-ai.md.

No modifiques mi configuración real de OpenCode.

No introduzcas nuevas dependencias.

No implementes U5.

No repitas innecesariamente las investigaciones concluidas.

Comunícate siempre en español.

Procede con las correcciones autorizadas.

L7 — Verificación del candidato corregido en Linux, sin red y con datos sintéticos. La confirmación, el JSON persistido y los detalles al reabrir coinciden en UTC hasta el nanosegundo; probados inicio−1 ns, inicio, fin−1 ns y fin. El primer guardado produjo directorios `0700` y archivo `0600` con `0002`, `0022`, `0077` y `0277`. Los directorios preexistentes conservaron sus modos; se probó la limpieza y el reintento tras fallos. Los lanzadores reales se probaron en PTY con el entorno contaminado: U3 no accedió a `engagements`; U4 sí lo hizo al guardar el control positivo, sin tocar el estado externo sintético. Las capturas 07 y 08 corresponden a estas correcciones; 01–06 conservan la evidencia original.

L8 — Suite propia completa (cinco paquetes) y `colorprofile`, PTY, `go vet`, `go mod verify` y `git diff --check`: aprobados. Compartidos: siete paquetes aprobados y uno sin pruebas; cinco invocaciones del binario conservaron salida, errores y código frente a U3. Verificación independiente: sin bloqueantes en S1–S11; S12 no anticipa el veredicto nativo. Las pruebas adicionales independientes se incorporaron y la suite propia y `vet` volvieron a pasar. CI alojada y recursos de otro UID no probados. Riesgo: ítem 2, permisos privados y aislamiento de laboratorios. No hay aceptación, staging ni commit.

L9 — Solicitud del propietario:

# ADAM-AI — U4: CORRECCIONES FINALES Y BLOQUEO DEL PROVEEDOR

He revisado los resultados y acepto la evidencia de cierre de los tres defectos originales.

He identificado una incidencia oficial de Gentle-AI que describe la misma secuencia de errores del proveedor de revisión:

https://github.com/Gentleman-Programming/gentle-ai/issues/6368

También existe un antecedente oficial de Go relacionado con la validación permisiva de RFC 3339:

https://github.com/golang/go/issues/54580

## 1. Proveedor de revisión

No sigas reenviando solicitudes a los puestos bloqueados sin evidencia de un cambio de estado.

Preserva las revisiones:

- review-97674bf585d833fe
- review-c4ebe2af264248ca

Conserva sus identidades, árboles, resultados admitidos y diagnósticos.

No manipules registros internos ni declares aprobaciones inexistentes.

Contrasta el problema observado con la incidencia #6368.

No actualices Gentle-AI, OpenCode ni el proveedor de revisión sin autorización independiente.

## 2. Correcciones autorizadas

Autorizo corregir localmente los siguientes defectos sin esperar a recuperar los puestos bloqueados.

### A. Validación estricta de fechas

Implementa una validación estricta del formato temporal admitido por Adam-AI antes de normalizarlo.

Comprueba:

- Horas, minutos y segundos válidos.
- Fechas reales.
- Zona horaria explícita.
- Rangos válidos de los desplazamientos horarios.
- Precisión temporal soportada.
- Ausencia de normalizaciones silenciosas de entradas inválidas.

Rechaza expresamente el caso +00:60.

No dependas exclusivamente de time.Parse para validar la sintaxis estricta.

Aplica una política coherente tanto al formulario como a la lectura de registros persistidos, evitando rutas alternativas que admitan fechas inválidas.

Conserva las pruebas de precisión de nanosegundos y límites temporales.

### B. Avisos de estado parcial

Corrige la presentación de errores de persistencia.

El operador debe poder identificar claramente:

- Que el guardado no terminó correctamente.
- Si quedaron recursos pendientes de limpieza.
- Si necesita realizar alguna acción adicional.

Mantén los avisos materiales visibles incluso en terminales pequeños.

Los detalles técnicos pueden mostrarse bajo demanda.

No ocultes advertencias de recuperación por truncamiento o por la presencia de múltiples líneas.

Añade pruebas de regresión.

### C. Listado de engagements

Investiga el caso de una entrada ajena que impide consultar los registros válidos.

Propón y aplica una corrección acotada si el problema se confirma.

No adoptes, modifiques ni elimines recursos ajenos.

No ocultes silenciosamente entradas corruptas o inseguras.

Cuando sea seguro, distingue los registros válidos de las entradas rechazadas y muestra una advertencia comprensible.

Mantén Fail Closed para cualquier engagement cuya integridad no pueda comprobarse.

### D. Pruebas de permisos

Comprueba las precondiciones de las pruebas que requieren un usuario sin privilegios.

Si una prueba no puede demostrar el comportamiento esperado bajo un ejecutor privilegiado, informa explícitamente de esa limitación.

No utilices sudo ni debilites las pruebas.

## 3. Validación

Ejecuta la suite propia de Adam-AI, las regresiones nuevas, PTY, persistencia, Scope Validator, go vet, go mod verify y las pruebas compartidas afectadas.

Conserva todas las regresiones anteriores.

Verifica la integridad del maestro, el aislamiento y la compatibilidad con U1, U2 y U3.

## 4. Alternativa al proveedor de revisión

Evalúa una propuesta de gobierno específica para Adam-AI que permita realizar revisiones independientes cuando el mecanismo RDD nativo esté bloqueado por un defecto del proveedor.

La propuesta debe conservar:

- Identidad exacta del candidato.
- Revisión independiente con contexto fresco.
- Seguridad.
- Fiabilidad.
- Resiliencia.
- Calidad arquitectónica.
- Evidencia verificable.
- Aprobación humana.

Distingue una revisión alternativa de una aprobación nativa de Gentle-AI.

No implantes todavía esa política, no desactives RDD y no eludas controles existentes.

Presenta la propuesta para aprobación del propietario.

## 5. Entregables

Presenta:

1. Correcciones realizadas.
2. Resultados reales de las pruebas.
3. Hallazgos restantes.
4. Identidad del candidato corregido.
5. Estado de las revisiones anteriores.
6. Correlación con la incidencia oficial #6368.
7. Propuesta de revisión independiente alternativa.
8. Estado de Git.
9. Riesgos residuales.

No hagas staging, commits, push, PR, merge ni publicaciones.

No publiques comentarios ni incidencias en GitHub.

No modifiques adam-ai.md.

No modifiques mi configuración real de OpenCode.

No introduzcas nuevas dependencias ni implementes U5.

No repitas investigaciones ya concluidas.

Procede con las correcciones autorizadas y responde en español.

L10 — S13–S16: fechas inválidas, lista mixta y pérdida de la segunda línea del error reprodujeron RED antes de corregir el flujo. El almacén también rechazó en GREEN un desfase subminuto que habría perdido información durante la serialización. Se conservan el esquema 1, la comparación canónica y el dialecto de fracción representable. La verificación independiente comprobó 39 entradas inválidas, 11 válidas, 60 variantes de fechas en disco y 8 entradas rechazadas junto a 2 válidas. No se elevaron privilegios. El runner sin capacidades ejercitó la denegación efectiva, sin saltar las pruebas.

L11 — Se reprodujo el recorte de tres avisos en 12×3 y se conservó ese tamaño en las regresiones. Se corrigieron los límites visibles y el error de lectura. En la suite final pasaron 84 pruebas principales, 467 contando subpruebas, en los cinco paquetes propios y `colorprofile`, sin omisiones. Pasaron `vet`, `go mod verify`, PTY, trazas con ambos perfiles contaminados y 6 comparaciones CLI con la base. Siete paquetes compartidos pasaron y uno no tenía pruebas. Un `go mod verify` anterior terminó por SIGKILL sin causa confirmada; el reintento y la verificación final pasaron. No se ejecutó CI alojada.

L12 — La incidencia [#6368](https://github.com/Gentleman-Programming/gentle-ai/issues/6368) describe los mismos diagnósticos y la reoferta en `collect` en 5.1.0; difieren las lentes y la proyección y no se atribuye una causa interna. No se reenviaron puestos de `review-97674bf585d833fe` ni de `review-c4ebe2af264248ca`. [Go #54580](https://github.com/golang/go/issues/54580) ilustra por qué se valida la sintaxis antes de interpretar fechas. Propuesta de gobierno solo en la conversación: un dictamen técnico independiente por identidad no equivale a recibo nativo, aceptación ni permiso de entrega. Riesgo: ítem 2 (controles de integridad). Sin publicación, staging, commit, cambio de configuración ni actualización de herramientas.
L13 — Solicitud del propietario:

# ADAM-AI — U4: CORRECCIÓN DEFINITIVA DE LA APROBACIÓN INFORMADA

Acepto el hallazgo reproducido mediante PTY.

La autorización anterior de commit queda suspendida.

Autorizo exclusivamente la corrección local de este defecto y sus pruebas de regresión.

## Objetivo

Garantizar que un cambio de dimensiones del terminal no permita aprobar un engagement cuya información material no haya sido mostrada al operador.

## 1. Corrección

Investiga la condición de cmd/adam-ai/engagement_flow.go:185 y las interacciones entre desplazamiento, renderizado, redimensionamiento y confirmación.

No utilices alcanzar la última fila como única evidencia de revisión completa.

La confirmación debe considerar la información material efectivamente presentada, incluyendo:

- Identificación del engagement.
- Autorización declarada.
- Inicio y fin del engagement.
- Inicio y fin de la ventana de trabajo.
- Targets incluidos.
- Exclusiones.
- Métodos permitidos y prohibidos.
- Restricciones y requisitos de aprobación.

Ante un cambio de dimensiones, invalida conservadoramente la revisión visual cuando no puedas demostrar que sigue siendo válida.

Si cambia el contenido del engagement, invalida la confirmación anterior.

No permitas aprobar mediante una tecla aunque la opción visual esté oculta o deshabilitada.

Utiliza la solución más pequeña y mantenible que cumpla estos requisitos.

No construyas un framework general de aprobaciones ni introduzcas nuevas dependencias.

## 2. Experiencia de usuario

Conserva Progressive Disclosure y nuestra identidad visual.

Cuando todavía falte información por revisar, muestra una instrucción breve y clara, por ejemplo:

Review remaining details before approving.

Si el terminal es demasiado pequeño para presentar información material, solicita redimensionarlo.

Evita saturar la interfaz con detalles internos.

## 3. Pruebas de regresión

Reproduce exactamente el defecto observado:

- Terminal inicial de 35×9.
- Desplazamiento hasta mostrar Work, pero sin sus fechas.
- Redimensionamiento a 96×9.
- Intento de aprobación.
- Comprobación de que no se guarda un engagement aprobado.

Añade también pruebas para:

- Redimensionamiento de ancho y alto.
- Redimensionamientos sucesivos.
- Terminales pequeños y normales.
- Desplazamientos hacia adelante y atrás.
- Fechas con nanosegundos.
- Targets y exclusiones que ocupen varias filas.
- Modificación de datos después de haberlos revisado.
- Aprobación legítima después de completar la revisión.
- Cancelación sin efectos.

Las pruebas PTY deben inspeccionar las filas realmente visibles de cada cuadro, no únicamente todas las filas generadas por el renderer.

Demuestra que un intento de aprobación prematura no crea ni actualiza un registro aprobado.

## 4. Validación

Ejecuta la suite propia de Adam-AI, las pruebas PTY, Scope Validator, persistencia y compatibilidad con U1, U2 y U3.

Ejecuta también go vet, go mod verify y git diff --check.

Conserva la evidencia de review-01aa3f263298ee04 y del árbol anteriormente aprobado.

No atribuyas esa aprobación al candidato corregido.

Identifica y revisa el nuevo candidato mediante el mecanismo nativo soportado.

## 5. Entregables

Presenta:

- Causa raíz.
- Corrección realizada.
- Archivos afectados.
- Evidencia real de la regresión mediante PTY.
- Resultados de pruebas.
- Identidad y árbol del nuevo candidato.
- Resultado de revisión.
- Riesgos residuales.
- Estado de Git.

## Restricciones

No hagas staging, commits, push, PR, merge ni publicaciones.

No modifiques adam-ai.md.

No modifiques la skill U3.

No amplíes el modelo de Engagement ni Scope.

No implementes U5.

No repitas la auditoría general de U4.

Comunícate en español y procede con la corrección autorizada.

L14 — T7. El caso de VTE falló contra el árbol anterior: al ensanchar de 35×9 a 96×9, `A` guardó sin presentar ambos límites de trabajo. La regresión observa los cuadros del terminal sin scrollback y compara los archivos privados antes y después. El candidato corregido pasó esa prueba y el recorrido de edición, redimensionados sucesivos, lectura completa y cancelación. La UI solo acredita un prefijo continuo de filas del mismo contenido y tamaño tras escribir su cuadro completo al TTY; no interpreta una llamada a `View` ni un desplazamiento como prueba de presentación. No intenta medir la atención humana.

L15 — Suite: cinco paquetes Adam-AI y `colorprofile`, 85 pruebas principales, 468 con subpruebas, ninguna omitida. `vet`, `go mod verify`, controles de perfiles en PTY, seis comparaciones CLI frente a U3 y `git diff --check` satisfactorios. El test adicional con `-race` se quedó sin cuota en el primer intento; pasó con caché y directorio temporal privados en memoria. El acuse de `review-01aa3f263298ee04` sigue ligado exclusivamente a `ce4e28f154d66ad87512c85224e7ecbf02ac07e4`. Riesgo: ítems 2 y 4 (confirmación y orden entre fotogramas y teclado). Sin staging, commit ni autorización de entrega.

L16 — Sin bloqueantes en la verificación independiente de T7. El verificador confirmó en VTE la denegación y el guardado legítimo; su copia auxiliar para un probe adicional agotó la cuota. Se incorporó y ejecutó ese probe a 120 columnas y se eliminó la suposición temporal de la ráfaga de teclas. Tras retirar solo los temporales del verificador, pasaron la suite final (86 pruebas principales, 469 con subpruebas, sin omisiones), `vet`, verificación de módulos y PTY. Con el mismo script final: RED en el binario anterior, GREEN en el corregido. El binario recompilado coincidió byte a byte con el usado en el diferencial CLI y los perfiles. La revisión nativa de la diferencia respecto al árbol anterior tiene identidad independiente.
