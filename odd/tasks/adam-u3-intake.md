# U3 — Reversible project skill
Base `b433ed974ebc1ff04a80536d22bd80f530efd108`, existing `bootstrap/adam-ai`; local only, no staging/commit. Delivery: ask-on-risk if later authorized. Forecast ~850 authored lines.
Runner: Linux, offline Go 1.26, isolated HOME/workspace, umask 0022; test the real binary in a PTY.

## Specs
S1. “Comprueba si el árbol del commit coincide con el candidato previamente revisado.”
S2. “ID provisional: adam-engagement-intake.” “Nombre visible: Engagement Intake.” Passive Markdown, project discovery only; separate documented format, measured host behavior and unverified loading.
S3. “El plan aprobado debe corresponder exactamente a las operaciones aplicadas.” Plan without writes, report paths, roots, state, prior absence, conflicts, verification and reversal.
S4. “Mantén separadas la existencia de un recurso, su propiedad y su estado de verificación.” Isolate HOME/workspace, ownership, restrictive modes, preserve other resources, reject links and stale approvals.
S5. “Si falla la persistencia del estado después de crear un archivo, recupera de forma segura los cambios realizados o informa del estado parcial sin declarar éxito.” Install, verify, repeat and remove safely.
S6. “Extiende Start setup” and “Incorpora Manage installation”; “No presentes los demás componentes Core como instalables.”
S7. “Navegación interactiva y aprobación real en PTY.” Run all requested cases, static-path and shared regressions; capture actual terminal output, document isolated reproduction.
S8. “Registra un ADR breve para U3” and report evidence, limits, file inventory and a proposal only for U4. All constraints in L1 apply.
S9. “Aplica Progressive Disclosure.” Summary, material risks and actions first; technical detail from the same plan on demand. Six real terminal captures and approval/navigation regression checks; no change to installation semantics.
S10. “Genera un plan actualizado cuando el operador solicite retirar un componente.” Use that plan in details and confirmation; keep the final freshness check.
S11. “Si la información esencial no cabe, deshabilita efectivamente la confirmación y solicita ampliar el terminal.” Include the local installation record in the summary; test resizing, conflicts and advertised actions.
S12. “Utiliza una skill de control conocida y compatible para determinar si el mecanismo de descubrimiento funciona independientemente de Adam-AI.” Offline OpenCode 2.4.3; no inference or live configuration.

## Tasks
- T1 S1,S2 — inline, verified; reconstructed the exact U2 workspace digest; Markdown contract RED → GREEN. Documented discovery path, isolated OpenCode 2.4.3 version; host loading not asserted.
- T2 S3–S5 — inline, implemented; isolated lifecycle tests RED → GREEN, including partial write and state persistence failures.
- T3 S6–S8 — inline, functionally verified; PTY test RED → GREEN, four terminal captures and isolated offline launcher. Risk items 1,2,4,5 (ownership state, containment, stale plans and installation). No commit authorized; native review is separate.

- T4 S6,S7,S9 — inline, locally tested; component summaries and read-only detail views. All disk mutations remain in the existing U3 engine; no staging or commit.
- T5 S10–S12 — inline; regression tests and isolated native registration passed. Earlier lineage `review-77277d635baeb992` acknowledged the scoped size guard only. No commit.

## Log
L1 (operator, verbatim):

# ADAM-AI — U3: PRIMERA INSTALACIÓN REVERSIBLE

U2 queda aceptada y cerrada mediante el commit:

b433ed974ebc1ff04a80536d22bd80f530efd108

Autorizo la implementación local de U3 dentro del alcance establecido a continuación.

## 1. Verificación inicial

Antes de implementar:

- Lee adam-ai.md y AGENTS.md.
- Revisa los ADR aceptados.
- Verifica HEAD, rama y estado del repositorio.
- Comprueba la integridad del documento maestro.
- Revisa el significado de review_due: true indicado después del commit de U2.
- Comprueba si el árbol del commit coincide con el candidato previamente revisado.

No repitas toda la auditoría de U2. Si existe una diferencia material o un bloqueo de revisión pendiente, informa antes de continuar.

## 2. Objetivo de U3

Implementar el primer ciclo real de configuración de Adam-AI:

Selection → Installation Plan → Human Approval → Backup, cuando corresponda → Apply → Verify → Managed State → Remove / Rollback.

El resultado debe ser observable desde la TUI existente.

No quiero otra vista exclusivamente informativa.

## 3. Primer componente

Implementa una skill propia de Adam-AI:

- ID provisional: adam-engagement-intake.
- Nombre visible: Engagement Intake.
- Tipo: Skill.
- Primer host: OpenCode.
- Instalación: local, sin root.
- Contenido: Markdown.
- Sin dependencias externas.

La skill debe orientar al operador en la recopilación de:

- Identificación del engagement.
- Autorización.
- Objetivos.
- Targets autorizados.
- Exclusiones.
- Restricciones.
- Rules of Engagement.
- Ventanas de trabajo.
- Información pendiente de confirmación.

Si la autorización o el alcance son desconocidos, debe recomendar detener las acciones operativas.

No debe ejecutar herramientas, recopilar credenciales, conectarse a objetivos ni simular enforcement de Scope.

La skill es conocimiento reutilizable, no un agente ni un mecanismo efectivo de autorización.

Verifica el formato y las rutas de instalación contra la documentación oficial y las capacidades reales de la versión instalada de OpenCode.

Referencia:

https://opencode.ai/docs/skills/

Para U3 utiliza exclusivamente una instalación específica de proyecto dentro de un workspace de pruebas aislado.

## 4. Reutilización de Gentle-AI

Prioriza reutilizar y adaptar los siguientes paquetes cuando resulte técnicamente apropiado:

- internal/agents
- internal/agents/opencode
- internal/catalog
- internal/planner
- internal/pipeline
- internal/backup
- internal/managedownership
- internal/components/skills
- internal/components/mutationjournal
- internal/state
- internal/verify

No construyas otro configurador, otro planner o un segundo pipeline si las primitivas existentes permiten resolver el problema.

Tampoco reutilices indiscriminadamente escritores, instaladores o servicios heredados que puedan activar operaciones adicionales.

Explica qué reutilizas, qué adaptas y qué necesitas implementar específicamente para Adam-AI.

## 5. Installation Plan

El plan debe indicar, antes de aplicar cambios:

- Host.
- Componente.
- Workspace autorizado.
- Destino exacto.
- Archivos y directorios que serán creados.
- Modificaciones previstas.
- Recursos de estado y propiedad.
- Necesidad de backup.
- Conflictos.
- Método de verificación.
- Posibilidad de retirada o recuperación.

La vista previa no debe crear archivos ni directorios.

Para una instalación que únicamente crea un archivo nuevo, no generes un backup vacío innecesario: registra la ausencia previa del recurso.

El plan aprobado debe corresponder exactamente a las operaciones aplicadas.

Si el entorno cambia entre planificación y aplicación, invalida la aprobación y solicita revisar un nuevo plan.

## 6. Propiedad y estado

Establece un espacio de nombres propio de Adam-AI.

Utiliza estado separado de Gentle-AI, considerando las convenciones XDG para Linux.

El estado deberá registrar como mínimo:

- Host.
- Componente.
- Workspace.
- Ruta gestionada.
- Versión del componente.
- Hash del contenido instalado.
- Recursos creados por Adam-AI.
- Resultado de verificación.

Protege los archivos de estado y backup mediante permisos restrictivos.

No almacenes secretos.

No adoptes automáticamente archivos preexistentes, incluso si su contenido coincide.

No sobrescribas ni elimines recursos ajenos.

Rechaza rutas que escapen del workspace o de las raíces explícitamente autorizadas, incluyendo escapes mediante enlaces simbólicos.

Mantén separadas la existencia de un recurso, su propiedad y su estado de verificación.

## 7. Instalación y recuperación

Implementa:

- Instalación únicamente después de aprobación explícita.
- Verificación del contenido instalado.
- Registro de propiedad.
- Idempotencia.
- Manejo de fallos parciales.
- Rollback cuando proceda.
- Retirada explícitamente aprobada.

Si falla la persistencia del estado después de crear un archivo, recupera de forma segura los cambios realizados o informa del estado parcial sin declarar éxito.

Si el usuario modifica posteriormente un archivo gestionado, no lo elimines ni sobrescribas automáticamente.

La retirada debe preservar recursos ajenos, directorios compartidos y modificaciones del operador.

No elimines datos de Engram ni configuraciones existentes.

## 8. Experiencia TUI

Conserva Charm v2 y la identidad visual aprobada en U2.

Extiende Start setup para permitir:

1. Seleccionar el componente disponible.
2. Revisar sus detalles.
3. Visualizar el Installation Plan.
4. Confirmar o cancelar.
5. Aplicar la instalación.
6. Visualizar su resultado.
7. Verificar el componente.

Incorpora Manage installation para consultar el recurso gestionado y solicitar su retirada.

Utiliza la navegación y componentes gráficos existentes.

No presentes los demás componentes Core como instalables.

Las funcionalidades que todavía no existan deben mostrarse como no disponibles.

No implementes un nuevo framework visual.

## 9. Seguridad y límites

La implementación y las pruebas de U3 deben operar exclusivamente sobre un HOME y workspace aislados.

No configures mi instalación real de OpenCode.

No modifiques mis skills, agentes, MCP, permisos ni configuraciones personales.

No ejecutes acciones ofensivas.

No utilices sudo.

No descargues herramientas ni introduzcas dependencias nuevas.

No actives telemetría, actualizaciones, hooks o sincronizaciones heredadas.

No utilices credenciales del operador.

Puedes comprobar el descubrimiento nativo de la skill mediante OpenCode únicamente si existe un mecanismo local verificado que no requiera conexiones externas, credenciales ni cambios en mi configuración real.

Si no puedes verificarlo de forma segura, declara esa parte como NO VERIFICADA. La presencia correcta del archivo no demuestra por sí sola que el host lo haya cargado.

## 10. Pruebas obligatorias

Implementa pruebas para:

- Instalación exitosa.
- Cancelación sin efectos.
- Instalación repetida sin duplicaciones.
- Colisión con recursos preexistentes.
- Alteración del destino entre preview y apply.
- Rutas inseguras y enlaces simbólicos.
- Fallo durante la escritura.
- Fallo durante el registro de estado.
- Verificación del contenido.
- Retirada exitosa.
- Conservación de archivos modificados por el usuario.
- Preservación de configuraciones ajenas.
- Recuperación de fallos parciales.
- Navegación interactiva y aprobación real en PTY.
- Conservación de las garantías de las rutas estáticas de U1 y U2.

Ejecuta las pruebas propias de Adam-AI y las correspondientes a los paquetes compartidos afectados.

Actualiza la CI dedicada únicamente si necesita cubrir nuevos paquetes o pruebas de U3.

Utiliza umask 0022 durante las pruebas, pero establece explícitamente los permisos restrictivos que requieran los recursos gestionados.

## 11. Documentación y entregables

Registra un ADR breve para U3 que incluya:

- Reutilización de infraestructura.
- Instalación específica de proyecto.
- Espacio de nombres y propiedad.
- Política de coexistencia.
- Aprobación del plan.
- Recuperación y retirada.

Al finalizar presenta:

1. Resumen de implementación.
2. Arquitectura real.
3. Archivos creados y modificados.
4. Infraestructura reutilizada de Gentle-AI.
5. Contenido de la primera skill.
6. Capturas reales de la TUI.
7. Evidencia de instalación, verificación y retirada.
8. Resultados de las pruebas.
9. Comando único para probar el flujo en un entorno aislado.
10. Estado de Git.
11. Riesgos y limitaciones.
12. Propuesta breve de U4.

Distingue HECHO CONFIRMADO, HIPÓTESIS, PROPUESTA DE DISEÑO y NO VERIFICADO.

## 12. Restricciones

Esta autorización comprende exclusivamente la implementación y las pruebas locales de U3.

No autoriza:

- Git add.
- Commits.
- Push.
- PR.
- Merge.
- Creación de ramas.
- Releases.
- Publicaciones.
- Operaciones remotas.
- Instalación en mi entorno real.
- Modificación de adam-ai.md.
- Implementación de U4.

No introduzcas abstracciones prematuras ni amplíes innecesariamente la unidad.

Comunícate siempre en español.

Prioriza una implementación observable, incremental, segura y mantenible.

Comienza U3.

L2. Git objects reproduce the reviewed U2 workspace identity `eb63a0dd…` exactly. No new U2 receipt was requested. OpenCode v2 docs specify path-derived IDs and display names; the installed 2.4.3 CLI version was checked, native discovery was not.
L3. Local checks ran with isolated HOME/workspace, disabled network, Go 1.26.8 and umask 0022. Compared U2/U3 output, errors and exit codes for five static routes; all identical. Independent verification covered exact filesystem delta, rollback during a concurrent operator edit, stale approval and single-use confirmation. Carried probes into regression coverage; no approval offered for plans with nothing to change.
L4. Real terminal installation produced content SHA-256 `9745f9eb28ad4a2070f8faee9db0a66b4fe2fe5cf63f0739f1002afafc9d6c89`; verified removal of the file, receipt and empty owned project directories. Hosted CI and OpenCode skill loading were not run.

L5. UX follow-up, 2026-12-03:

# ADAM-AI — U3: SIMPLIFICACIÓN DE LA EXPERIENCIA DE USUARIO

He probado personalmente la instalación de Engagement Intake y he identificado un problema de experiencia de usuario.

La pantalla Installation Plan presenta demasiada información técnica:

- Rutas internas.
- Hashes SHA-256.
- Permisos Unix.
- Registros de propiedad.
- Directorios individuales.
- Detalles internos de rollback.
- Mecanismos de recuperación.

Esta información es importante para la seguridad y trazabilidad, pero no debe dominar la experiencia del usuario final.

Revisa la sección 33 de adam-ai.md sobre la UX del configurador.

Quiero que la experiencia sea similar a la de Gentle-AI: clara, sencilla, profesional y orientada a los componentes que se van a instalar.

## Principio de diseño

Aplica Progressive Disclosure.

Presenta inicialmente la información esencial y permite consultar los detalles técnicos bajo demanda.

No elimines información del modelo de instalación ni reduzcas los controles de seguridad.

## Installation Plan

La vista principal debe mostrar:

- Host seleccionado.
- Tipo de instalación.
- Workspace o destino general.
- Componentes que se instalarán.
- Categoría del componente: Skill, Agent, MCP, Workflow, etc.
- Descripción breve de cada componente.
- Resumen de los cambios.
- Conflictos relevantes.
- Impacto sobre configuraciones existentes.
- Posibilidad de retirada.

Utiliza como referencia la pantalla Install Plan de Gentle-AI.

Implementa opciones visuales claras:

- Install.
- View details.
- Cancel.

La confirmación debe seguir vinculada al plan exacto previamente generado.

Los cambios materiales, conflictos, sobrescrituras y riesgos deben permanecer visibles antes de aprobar la operación.

## Advanced details

Traslada a una vista secundaria accesible desde View details:

- Rutas exactas.
- SHA-256.
- Permisos de archivos y directorios.
- Registro de propiedad.
- Operaciones individuales.
- Backup.
- Rollback.
- Detalles de verificación.

La información avanzada debe provenir del mismo plan que se aplicará. No generes un segundo plan independiente.

## Installation result

Simplifica también el resultado de instalación.

Muestra:

- Componentes instalados.
- Componentes fallidos, si corresponde.
- Estado de verificación.
- Advertencias relevantes.
- Configuraciones existentes preservadas.
- Finish.
- View details.

Distingue la verificación del archivo de la verificación nativa en OpenCode. No presentes capacidades no verificadas como funcionales.

## Manage installation

Aplica el mismo principio a la consulta, verificación y retirada de componentes.

El usuario debe ver componentes gestionados, su estado y las acciones disponibles.

Los detalles internos deben estar disponibles bajo demanda.

## Diseño visual

- Conserva Charm v2.
- Conserva nuestra identidad Cyan.
- Reutiliza los componentes visuales y patrones de Gentle-AI cuando corresponda.
- Mantén navegación consistente.
- Evita pantallas saturadas de texto.
- Utiliza estados visuales, espacios, títulos y descripciones breves.
- Evita introducir nuevas dependencias o frameworks.

## Seguridad

No modifiques la lógica de instalación, aprobación, propiedad, verificación y rollback salvo que sea estrictamente necesario para separar presentación y datos.

Conserva todas las pruebas de seguridad de U3.

La simplificación visual no debe eliminar información necesaria para una aprobación informada.

## Validación

Ejecuta las pruebas afectadas y verifica mediante capturas reales:

1. Installation Plan.
2. Advanced details.
3. Installation complete.
4. Manage installation.
5. Removal confirmation.
6. Removal complete.

Comprueba la navegación y que las operaciones siguen requiriendo aprobación explícita.

## Restricciones

Esta autorización comprende únicamente la mejora de UX de U3 y sus pruebas locales.

No modifiques adam-ai.md.

No amplíes el catálogo.

No implementes U4.

No modifiques mi configuración real de OpenCode.

No hagas git add, commits, push ni operaciones remotas.

Responde en español y presenta las capturas reales de las pantallas mejoradas.

L6. Reproduced the technical first screen in a real terminal; observed RED on the summary regression before implementing. The full Adam suite (including PTY/stale approval and cancellation), vet, module verification, layout, ownership and pipeline packages passed offline. Five static commands retained stdout, stderr and exit status. Application/ownership sources, existing intake security tests, module files and `adam-ai.md` retained their prior hashes. New VTE/X11 captures: `docs/evidence/u3/ux/`.

L7. 2026-12-04:

# ADAM-AI — U3: CORRECCIÓN DE BLOQUEANTES

Acepto los hallazgos de la revisión independiente y de review-77277d635baeb992.

Autorizo exclusivamente las correcciones locales necesarias para cerrar los bloqueantes identificados.

## 1. Plan de retirada

Genera un plan actualizado cuando el operador solicite retirar un componente.

- Detecta modificaciones realizadas desde que se abrió Manage installation.
- Muestra los conflictos actuales.
- No permitas aprobar un plan que ya contiene conflictos bloqueantes.
- Utiliza el mismo plan para el resumen, los detalles y la confirmación.
- Conserva la comprobación de vigencia inmediatamente antes de aplicar los cambios.

No debilites las protecciones existentes del motor.

## 2. Confirmación en terminales pequeños

Garantiza que el operador pueda ver la información material antes de confirmar una instalación o retirada.

Mantén visible:

- Componente afectado.
- Host.
- Destino o workspace.
- Resumen de los cambios.
- Conflictos y riesgos materiales.
- Impacto sobre recursos existentes.

Utiliza una presentación compacta cuando sea posible.

Si la información esencial no cabe, deshabilita efectivamente la confirmación y solicita ampliar el terminal.

No basta con ocultar la indicación Y Confirm: la tecla tampoco debe ejecutar la operación.

Comprueba el comportamiento al redimensionar el terminal mientras se muestra una confirmación.

## 3. Correcciones menores de UX

- Indica que Adam-AI también crea un registro local de instalación.
- Mantén coherencia entre las acciones disponibles y los atajos anunciados.
- No muestres acciones de instalación o retirada como disponibles cuando exista un bloqueo.

Conserva el principio Progressive Disclosure y la simplicidad visual de Gentle-AI.

## 4. Investigar el descubrimiento nativo de la skill

Los resultados 0 → 0 → 0 no acreditan que OpenCode reconozca el componente instalado.

Realiza una investigación acotada en el laboratorio aislado.

Comprueba:

- Formato real del SKILL.md.
- Frontmatter.
- Convenciones de nombres.
- Rutas de descubrimiento de OpenCode v2.4.3.
- Contexto efectivo del workspace.
- Comportamiento de la consulta nativa utilizada.

Utiliza una skill de control conocida y compatible para determinar si el mecanismo de descubrimiento funciona independientemente de Adam-AI.

No utilices modelos de IA, credenciales reales, conexiones externas ni mi configuración personal.

Si encuentras un defecto en la instalación de Adam-AI, presenta su causa y la corrección mínima propuesta antes de modificar el motor o las rutas de

L8. Both confirmation regressions and the Manage edit and Cancelled shortcut regressions were observed RED before correction. The real PTY tests cover a resize during confirmation, stale-plan refusal and preservation of an intervening edit. The engine, original intake security tests, and Go module files retained their hashes. The isolated native `skill.list` control stayed positive through install and removal; Adam registered only while installed (`0 → 1 → 0`), with matching ID, display name, path and body. The one-shot `--standalone` query missed the control too. No host registration, runtime path or skill change was required.
