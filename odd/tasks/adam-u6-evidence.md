# U6 · Evidence y Engram
Importación manual y consulta por engagement en laboratorio aislado. Base `d4bfaaadccd05b95a58b22c6906a5133bda51417`, rama existente `bootstrap/adam-ai`, entrega local sin Git mutante.
Runner: Go offline, PTY/VTE en Linux y Engram nativo aislado. Riesgo alto. Previsión: más de 400 líneas; no hay autorización de publicación.

## Specs
- S1. «Lee adam-ai.md, AGENTS.md y los ADR aceptados.» «No modifiques adam-ai.md.» Verificar base e integridad y respetar las restricciones de L1.
- S2. «Implementa una representación estructurada» según L1 §3. «Diferencia los metadatos declarados de aquellos comprobados automáticamente.»
- S3. «Conserva una copia independiente del original.» «Evita declarar éxito ante publicaciones parciales.» Almacén manual local, según L1 §§4–5,8, con verificación fresca, aislamiento y sin borrado.
- S4. «Registrar y recuperar mediante Engram una referencia de contexto asociada a esa evidencia.» «No modifiques ni utilices mi base de memoria real.» L1 §6, sin transmitir contenidos ni conceder acceso.
- S5. «Integra Evidence dentro de la experiencia de Engagements.» «La incorporación de un artefacto debe mostrar qué archivo se copiará, a qué engagement pertenece y qué datos se registrarán antes de confirmar.» L1 §7.
- S6. «Utiliza pruebas deterministas y fallos inyectados cuando corresponda.» «No presentes simulaciones o mocks como evidencia de integración nativa.» Comprobar toda la lista de L1 §9.
- S7. «Clasifica U6 como riesgo alto por introducir almacenamiento de artefactos y comunicación con el componente de memoria.» Revisión, manifiesto, capturas, informes y 14 entregables según L1 §§10–11.

## Tasks
- T1 · S1–S3,S6 · escritura delegada, almacén y pruebas · integrado y comprobado · sin commit
- T2 · S1,S4,S6 · escritura delegada, adaptador y pruebas · integrado y comprobado · sin commit
- T3 · S5,S6 · inline, interfaz manual, confirmación, perfil y pruebas · comprobado en VTE · sin commit
- T4 · S1,S6,S7 · inline, ADR, compatibilidad y pruebas nativas/visuales · comprobado · sin commit
- T5 · S7 · verificación independiente y revisión nativa · candidato para revisión; dictámenes fuera del árbol · sin commit

## Log
L1 · Solicitud del propietario:

# ADAM-AI — U6: EVIDENCE Y ENGRAM

U5 queda formalmente cerrada mediante el commit local:

d4bfaaadccd05b95a58b22c6906a5133bda51417

Autorizo la implementación local de U6 dentro del alcance definido a continuación.

## 1. Contexto obligatorio

Lee adam-ai.md, AGENTS.md y los ADR aceptados.

Presta especial atención a las secciones:

- Core Portable.
- Engram.
- Tool Execution.
- Evidence-first.
- Review.
- UX del configurador.
- Backups / Ownership.
- Security Methodology.

Verifica el estado real del repositorio y la integridad del documento maestro.

Reutiliza el Core existente y la infraestructura genérica de Gentle-AI cuando corresponda.

No repitas la auditoría general del upstream.

## 2. Objetivo

Implementar el primer incremento funcional de gestión de evidencias de Adam-AI y su integración mínima con Engram.

El resultado observable deberá permitir:

- Seleccionar un engagement existente.
- Incorporar manualmente un artefacto sintético.
- Registrar sus metadatos.
- Conservar el contenido original.
- Verificar su integridad.
- Consultar la evidencia.
- Registrar y recuperar mediante Engram una referencia de contexto asociada a esa evidencia.

No ejecutes herramientas de pentesting ni modelos desde el producto.

## 3. Evidence Model

Implementa una representación estructurada que contemple:

- Identificador de Evidence.
- Engagement asociado.
- Nombre y tipo de artefacto.
- Ruta gestionada.
- SHA-256.
- Tamaño.
- Fecha de incorporación.
- Procedencia declarada.
- Target, cuando corresponda.
- Referencia a Task, cuando corresponda.
- Herramienta o proveedor declarado, cuando corresponda.
- Estado de integridad.

No inventes Tasks ejecutadas ni herramientas utilizadas.

Diferencia los metadatos declarados de aquellos comprobados automáticamente.

Una evidencia incorporada manualmente no debe presentarse como resultado de una ejecución efectuada por Adam-AI.

El modelo debe ser independiente de OpenCode, Engram y la TUI.

## 4. Artifact Store

Implementa almacenamiento local de evidencias separado de:

- Configuración de Adam-AI.
- Registros de instalación.
- Engagements.
- Engram.

Considera las convenciones XDG y conserva permisos restrictivos.

Reutiliza primitivas existentes de hashing, identidad de rutas, persistencia y propiedad cuando sean adecuadas.

Para esta primera implementación:

- Admite archivos regulares locales.
- Utiliza un límite de tamaño explícito y comprobable.
- Conserva una copia independiente del original.
- Calcula la integridad sobre los bytes efectivamente incorporados.
- Evita sobrescrituras accidentales.
- Rechaza enlaces simbólicos y rutas inseguras.
- No aceptes dispositivos, sockets ni FIFOs.
- No abras archivos comprimidos ni interpretes contenido activo.
- No modifiques el artefacto original del operador.
- Evita declarar éxito ante publicaciones parciales.

No implementes almacenamiento distribuido, servicios remotos ni una base de datos nueva sin justificación.

No declares el almacenamiento como inmutable, forense o a prueba de manipulaciones si esas garantías no están demostradas.

## 5. Integridad y procedencia

La verificación debe distinguir:

- Artefacto presente e íntegro.
- Artefacto modificado.
- Artefacto ausente.
- Metadatos inválidos.
- Evidencia no verificable.

Comprueba nuevamente el contenido al acceder a una evidencia para su verificación.

Un hash coincidente no acredita la veracidad de la procedencia declarada.

No conviertas automáticamente Evidence en Observation, Hypothesis o Finding.

No generes hallazgos de seguridad en esta unidad.

La incorporación de evidencia debe ser una acción explícita del operador. No equivale a una autorización para ejecutar herramientas ni debe generar aprobaciones de U5.

## 6. Integración con Engram

Engram será la memoria persistente inicial.

No construyas otro motor de memoria.

Inspecciona la integración existente de Gentle-AI, la versión local de Engram y su documentación oficial correspondiente.

Verifica los mecanismos de integración realmente disponibles antes de utilizar comandos, APIs o MCP.

Prioriza reutilizar la infraestructura compatible de Gentle-AI.

Implementa una integración mínima que permita registrar y recuperar una referencia de contexto vinculada a:

- Engagement.
- Evidence ID.
- Descripción sintética del contexto.
- Referencia verificable al artefacto.

No almacenes en Engram:

- Artefactos completos.
- Credenciales.
- Secretos.
- Tokens.
- Contenido sensible de archivos.
- Aprobaciones operativas reutilizables.

Utiliza exclusivamente datos sintéticos en las pruebas.

Mantén el almacenamiento de Evidence independiente de la disponibilidad de Engram.

Si Engram no está disponible, Adam-AI debe informar claramente del estado y conservar la evidencia. No declares sincronización exitosa cuando no haya sido comprobada.

Verifica la separación entre engagements y evita que una referencia de memoria permita acceder automáticamente a evidencias ajenas.

No modifiques ni utilices mi base de memoria real.

La comprobación nativa de Engram deberá utilizar una instancia o almacenamiento aislado, sin conexiones externas ni credenciales reales.

Si no puedes garantizar ese aislamiento con mecanismos soportados, detén esa prueba e informa del impedimento. No simules una integración nativa exitosa.

## 7. Experiencia TUI

Conserva Charm v2 y nuestra identidad visual.

Integra Evidence dentro de la experiencia de Engagements.

Permite:

- Import artifact.
- List evidence.
- Evidence details.
- Verify integrity.
- Memory status.

Aplica Progressive Disclosure.

Muestra nombres, tipos de evidencia, estados y advertencias comprensibles.

Deja hashes, rutas exactas, identificadores y metadatos técnicos en View details.

La incorporación de un artefacto debe mostrar qué archivo se copiará, a qué engagement pertenece y qué datos se registrarán antes de confirmar.

Reutiliza el mecanismo de presentación informada de U4 y U5 cuando sea adecuado.

No conviertas la interfaz en un gestor forense complejo.

## 8. Seguridad y propiedad

Trabaja exclusivamente sobre HOME, XDG y workspaces aislados.

No utilices datos reales de clientes.

No accedas a configuraciones, credenciales o memoria personal de OpenCode y Engram.

No ejecutes herramientas contra objetivos.

No realices resolución DNS, escaneos ni conexiones externas durante las pruebas del producto.

Preserva los datos de otros engagements.

Retirar componentes de Adam-AI mediante U3 no debe eliminar Evidence, Engagements ni Engram.

No implementes borrado de evidencias en esta unidad. Cualquier futura política de retención y borrado requerirá una decisión explícita.

## 9. Pruebas obligatorias

Comprueba:

- Importación correcta.
- Cancelación sin efectos.
- Conservación del archivo original.
- Integridad del artefacto incorporado.
- Detección de modificaciones posteriores.
- Artefacto ausente.
- Metadatos corruptos.
- Rechazo de rutas inseguras y enlaces.
- Rechazo de archivos no regulares.
- Límites de tamaño.
- Colisiones y sobrescrituras.
- Permisos restrictivos.
- Fallos parciales de persistencia.
- Separación entre engagements.
- Preservación de Evidence al retirar la skill U3.
- Navegación y confirmación real mediante PTY.
- Compatibilidad con U1 a U5.
- Engram disponible y no disponible.
- Registro y recuperación real de una referencia sintética.
- Ausencia de contenido sensible en memoria.

Utiliza pruebas deterministas y fallos inyectados cuando corresponda.

No presentes simulaciones o mocks como evidencia de integración nativa.

## 10. Revisión

Clasifica U6 como riesgo alto por introducir almacenamiento de artefactos y comunicación con el componente de memoria.

Realiza una revisión independiente de seguridad, arquitectura, fiabilidad y resiliencia.

Prioriza el procedimiento nativo cuando funcione.

Si vuelve a bloquearse por un defecto del proveedor, documenta el impedimento sin repetir indefinidamente las solicitudes ni reducir el nivel de riesgo.

Conserva la identidad exacta del candidato, su manifiesto, las pruebas y los informes fuera del árbol de trabajo, utilizando almacenamiento local no efímero.

No desarrolles nuevos mecanismos administrativos de revisión.

## 11. Entregables

Presenta:

1. Arquitectura implementada.
2. Modelo de Evidence.
3. Infraestructura reutilizada de Gentle-AI.
4. Política de almacenamiento y propiedad.
5. Integración real de Engram y versión comprobada.
6. Archivos afectados.
7. Capturas reales de la TUI.
8. Evidencia de importación, verificación y detección de alteraciones.
9. Evidencia de registro y recuperación en Engram.
10. Resultados de pruebas.
11. Comando único para probar U6 en laboratorio.
12. ADR breve.
13. Estado de revisión y Git.
14. Riesgos residuales y limitaciones.

Distingue HECHO CONFIRMADO, HIPÓTESIS, PROPUESTA DE DISEÑO y NO VERIFICADO.

## Restricciones

No modifiques adam-ai.md.

No construyas otro motor de memoria.

No modifiques las versiones aprobadas de Charm y colorprofile.

No introduzcas nuevas dependencias sin justificación y autorización.

No implementes agentes operativos, Findings, ejecución de herramientas, routing de modelos ni U7.

No hagas staging, commits, push, PR, merge, ramas nuevas, releases ni publicaciones.

Evita abstracciones prematuras, mega archivos, refactors masivos y documentación excesiva.

Comunícate siempre en español.

Comienza U6.

L2 · U5 y maestro verificados. Dos unidades independientes y de varios minutos (almacén y transporte de referencias) se desarrollan en copias separadas de la misma base, sin compartir escrituras. La TUI consume sus contratos. Riesgo: elementos 1, 2 y 5. Espejo de seguimiento en memoria personal prohibido; solo se usa el fichero local.
L3 · Engram 3.7.2: el primer sondeo aislado de capacidades reveló un intento de consulta de versiones, bloqueado por el namespace. El manual oficial de esa versión documenta `ENGRAM_NO_UPDATE_CHECK=1`. Con esa opción, `save`, `search` y `export` devolvieron la única referencia sintética prevista, cero prompts y cero llamadas AF_INET en tres trazas. No es aún una prueba del adaptador del producto.
L4 · El contrato de pantalla y el nuevo lanzador dieron RED antes de su implementación. Pasó la prueba del límite entre lanzadores U3/U4/U5/U6. La compilación independiente de la base reprodujo el SHA-256 del binario U5 acreditado. El adaptador y la pantalla se verificarán juntos, sin confundir el sondeo de CLI con esa prueba.
L5 · Las copias de trabajo de T1 y T2 solo difirieron de la base en las superficies acordadas. En el checkout integrado pasaron `go test -count=1 ./core ./evidencestore`, las ocho pruebas de `./evidencememory` (incluido Engram real), y `TestManualEvidenceReview`. La sesión VTE confirmó cancelación, bloqueo de filas no presentadas, importación, estado íntegro/modificado y recuperación nativa después de retirar U3 y reiniciar. Cinco capturas de ventana en Xvfb privado. Los registros de ejecución e identidad se mantienen fuera del árbol.
L6 · La primera suite integral descubrió que faltaban los dos paquetes locales en el inventario del ejecutable, y cinco pruebas nativas se omitieron por el nombre del TMPDIR. Se enumeraron únicamente esos paquetes, se mantuvieron las prohibiciones dinámicas de `strace` y se comprobó la ruta estática con las variables de U6 presentes. Se admitió el tmpfs privado del runner nativo. Suite final: 8 paquetes, 113 pruebas y 451 subpruebas, sin fallos ni omisiones; vet, módulos y race focal pasaron. Los seis casos CLI equivalen a U5. Los tres lanzadores anteriores y el de U6 sin binario precompilado funcionaron en PTY. Traza de U6: sin llamadas de red IP. La verificación independiente y el recibo no se presuponen.
L7 · Verificador independiente: arquitectura sólida, sin bloqueantes reproducibles en el árbol `6db183791312adcba52785741013aebcb43909b8`. Se conservaron 17 sondas y la salida PTY fuera del árbol y se incorporaron las regresiones a la suite. Único cambio de producto posterior: la pantalla y el ADR aclaran que Engram registra su directorio privado, pero no la ruta del artefacto. Las cinco capturas se regeneraron con el nuevo binario. La identidad definitiva, los resultados y cualquier recibo se conservan fuera del árbol para no alterar al revisado.
